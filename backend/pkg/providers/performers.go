package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"crawlagi/pkg/cast"
	"crawlagi/pkg/csum"
	"crawlagi/pkg/database"
	obs "crawlagi/pkg/observability"
	"crawlagi/pkg/providers/pconfig"
	"crawlagi/pkg/templates"
	"crawlagi/pkg/tools"

	"github.com/sirupsen/logrus"
	"github.com/vxcontrol/langchaingo/llms"
	"github.com/vxcontrol/langchaingo/llms/reasoning"
)

func (fp *flowProvider) performTaskResultReporter(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemReporterTmpl, userReporterTmpl, input string,
) (*tools.TaskResult, error) {
	var (
		taskResult      tools.TaskResult
		computedSection string
		msgChainType    = database.MsgchainTypeReporter
		optAgentType    = agentByChain[msgChainType]
	)

	// The coverage numbers must come from the collected payloads, not the
	// reporter's memory: hand it the computed block as input and append the
	// authoritative table to whatever narrative it returns.
	if taskID != nil {
		aggregate, err := tools.ComputeCoverage(ctx, fp.db, fp.flowID, *taskID)
		if err != nil {
			logrus.WithContext(ctx).WithError(err).Warn("failed to compute report coverage; publishing without ground truth")
			userReporterTmpl = tools.CoverageUnavailableBlock() + "\n\n" + userReporterTmpl
		} else {
			userReporterTmpl = aggregate.GroundTruthBlock() + "\n\n" + userReporterTmpl
			computedSection = aggregate.ComputedSection()
		}
	}

	chain := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemReporterTmpl),
		llms.TextParts(llms.ChatMessageTypeHuman, userReporterTmpl),
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.ReporterExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		ReportResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &taskResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal task result: %w", err)
			}
			if err := taskResult.Validate(); err != nil {
				return "", fmt.Errorf("failed to unmarshal task result: %w", err)
			}
			return "report result successfully processed", nil
		},
	}
	executor, err := fp.executor.GetReporterExecutor(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get reporter executor: %w", err)
	}

	chainBlob, err := json.Marshal(chain)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal msg chain: %w", err)
	}

	msgChain, err := fp.db.CreateMsgChain(ctx, database.CreateMsgChainParams{
		Type:          msgChainType,
		Model:         fp.Model(optAgentType),
		ModelProvider: string(fp.Type()),
		Chain:         chainBlob,
		FlowID:        fp.flowID,
		TaskID:        database.Int64ToNullInt64(taskID),
		SubtaskID:     database.Int64ToNullInt64(subtaskID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create msg chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChain.ID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return nil, fmt.Errorf("failed to get task reporter result: %w", err)
	}

	if computedSection != "" {
		taskResult.Result = tools.AppendComputedSection(taskResult.Result, computedSection)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			input,
			taskResult.Result,
			taskID,
			subtaskID,
		)
	}

	return &taskResult, nil
}

const datasetCuratorRecordsLimit = 256 << 10

// performTaskDatasetCurator turns the task's collected records into one dataset.
// It is enrichment: the caller logs a failure and still publishes the report.
func (fp *flowProvider) performTaskDatasetCurator(ctx context.Context, taskID int64) error {
	calls, err := fp.db.GetFlowToolcalls(ctx, fp.flowID)
	if err != nil {
		return fmt.Errorf("failed to load flow tool calls: %w", err)
	}

	var (
		records    []map[string]any
		taskReport string
	)
	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Status != database.ToolcallStatusFinished {
			continue
		}
		switch call.Name {
		case tools.CollectResultToolName:
			var payload tools.CollectResult
			if err := json.Unmarshal(call.Args, &payload); err != nil {
				logrus.WithContext(ctx).WithError(err).WithField("toolcall_id", call.ID).Warn("skipping an unreadable collect_result while curating the task dataset")
				continue
			}
			for _, record := range payload.Records {
				tools.CanonicalizeRecordSourceURL(record)
			}
			records = append(records, payload.Records...)
		case tools.ReportResultToolName:
			var result tools.TaskResult
			if err := json.Unmarshal(call.Args, &result); err == nil {
				taskReport = result.Result
			}
		}
	}
	if len(records) == 0 {
		return nil
	}
	removedHashes := tools.StripUnverifiedContentHashes(records, tools.CrawlPageContentHashes(calls, taskID))

	tasks, err := fp.db.GetFlowTasks(ctx, fp.flowID)
	if err != nil {
		return fmt.Errorf("failed to load flow tasks: %w", err)
	}
	var task database.Task
	found := false
	for _, candidate := range tasks {
		if candidate.ID == taskID {
			task = candidate
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("task %d was not found in flow %d", taskID, fp.flowID)
	}

	msgChainType := database.MsgchainTypeDatasetCurator
	optAgentType := agentByChain[msgChainType]

	systemTmpl, err := fp.prompter.RenderTemplate(templates.PromptTypeDatasetCurator, map[string]any{
		"DatasetResultToolName":   tools.DatasetResultToolName,
		"SummarizationToolName":   cast.SummarizationToolName,
		"SummarizedContentPrefix": strings.ReplaceAll(csum.SummarizedContentPrefix, "\n", "\\n"),
		"Lang":                    fp.language,
		"ToolPlaceholder":         ToolPlaceholder,
	})
	if err != nil {
		return fmt.Errorf("failed to render dataset curator prompt: %w", err)
	}

	recordsJSON, included, err := jsonRecordsForPrompt(records, datasetCuratorRecordsLimit)
	if err != nil {
		return fmt.Errorf("failed to serialize collected records: %w", err)
	}
	userTmpl := buildDatasetCuratorUserMessage(task, taskReport, recordsJSON, included, len(records), removedHashes)

	delivered := false
	run := func(userTmpl string) error {
		delivered = false
		runCtx := tools.PutAgentContext(ctx, msgChainType)
		cfg := tools.DatasetCuratorExecutorConfig{
			TaskID: &taskID,
			DatasetResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
				var result tools.DatasetResult
				if err := json.Unmarshal(args, &result); err != nil {
					return "", fmt.Errorf("failed to unmarshal dataset result: %w", err)
				}
				if err := result.Validate(); err != nil {
					if errors.Is(err, tools.ErrEmptyDatasetItems) {
						return "", fmt.Errorf("invalid dataset result: %w (accepted records: %d)", err, len(records))
					}
					return "", fmt.Errorf("invalid dataset result: %w", err)
				}
				if removedHashes > 0 && !datasetNotesMentionContentHash(result.Notes) {
					return "", fmt.Errorf("invalid dataset result: notes must state that %d unverified content_hash value(s) were removed because no crawl page produced them", removedHashes)
				}
				delivered = true
				return "dataset result successfully processed", nil
			},
		}
		executor, err := fp.executor.GetDatasetCuratorExecutor(cfg)
		if err != nil {
			return fmt.Errorf("failed to get dataset curator executor: %w", err)
		}

		chain := []llms.MessageContent{
			llms.TextParts(llms.ChatMessageTypeSystem, systemTmpl),
			llms.TextParts(llms.ChatMessageTypeHuman, userTmpl),
		}
		chainBlob, err := json.Marshal(chain)
		if err != nil {
			return fmt.Errorf("failed to marshal dataset curator chain: %w", err)
		}

		msgChain, err := fp.db.CreateMsgChain(runCtx, database.CreateMsgChainParams{
			Type:          msgChainType,
			Model:         fp.Model(optAgentType),
			ModelProvider: string(fp.Type()),
			Chain:         chainBlob,
			FlowID:        fp.flowID,
			TaskID:        database.Int64ToNullInt64(&taskID),
		})
		if err != nil {
			return fmt.Errorf("failed to create dataset curator msg chain: %w", err)
		}

		if err := fp.performAgentChain(runCtx, optAgentType, msgChain.ID, &taskID, nil, chain, executor, fp.summarizer); err != nil {
			return fmt.Errorf("failed to get dataset curator result: %w", err)
		}
		if !delivered {
			return fmt.Errorf("%w: the curator chain ended without an accepted dataset_result", tools.ErrEmptyDatasetItems)
		}
		return nil
	}

	err = run(userTmpl)
	if err != nil {
		logrus.WithContext(ctx).WithError(err).Warn("dataset curator failed for a task with accepted records; retrying the chain once with a correction")
		correction := fmt.Sprintf("\n\nThe previous dataset curation run failed: %v\nThis task has %d accepted records. Retry and return a valid non-empty dataset_result: items must be non-empty and cover the accepted records, stats.total equal to len(items), stats.per_type and stats.per_source each adding up to stats.total, and no item may be metadata-only.", err, len(records))
		err = run(userTmpl + correction)
	}
	if err != nil {
		logrus.WithContext(ctx).WithError(err).Warn("dataset curator failed twice for a task with accepted records; auto-building a fallback dataset")
		fallback := buildFallbackDataset(records, removedHashes, err)
		if persistErr := fp.persistDatasetResult(ctx, taskID, fallback); persistErr != nil {
			logrus.WithContext(ctx).WithError(persistErr).Error("failed to store the auto-built fallback dataset")
			if fp.msgLog != nil {
				_, _ = fp.msgLog.PutMsg(ctx, database.MsglogTypeThoughts, &taskID, nil, 0, "", fmt.Sprintf("Dataset curation failed for task %d and the fallback dataset could not be stored: %v", taskID, persistErr))
			}
			return fmt.Errorf("dataset curator failed for task %d with %d accepted records and the fallback dataset could not be stored: %w (curation: %v)", taskID, len(records), persistErr, err)
		}
		if fp.msgLog != nil {
			_, _ = fp.msgLog.PutMsg(ctx, database.MsglogTypeThoughts, &taskID, nil, 0, "", fmt.Sprintf("Dataset curation failed for task %d twice; a fallback dataset was auto-built from %d accepted records: %v", taskID, len(records), err))
		}
		return nil
	}

	return nil
}

// persistDatasetResult stores the fallback through the same toolcall rows the
// curator's executor writes, so the flow query and Data tab show it as a finished
// dataset_result even though no model produced it.
func (fp *flowProvider) persistDatasetResult(ctx context.Context, taskID int64, dataset tools.DatasetResult) error {
	args, err := json.Marshal(dataset)
	if err != nil {
		return fmt.Errorf("failed to serialize fallback dataset: %w", err)
	}
	callID := fmt.Sprintf("dataset_fallback_%d", taskID)
	if fp.tcIDTemplate != "" {
		callID = templates.GenerateFromPattern(fp.tcIDTemplate, tools.DatasetResultToolName)
	}
	persistCtx := context.WithoutCancel(ctx)
	toolcall, err := fp.db.CreateToolcall(persistCtx, database.CreateToolcallParams{
		CallID: callID,
		Status: database.ToolcallStatusRunning,
		Name:   tools.DatasetResultToolName,
		Args:   args,
		FlowID: fp.flowID,
		TaskID: database.Int64ToNullInt64(&taskID),
	})
	if err != nil {
		return fmt.Errorf("failed to create fallback dataset tool call: %w", err)
	}
	if _, err := fp.db.UpdateToolcallFinishedResult(persistCtx, database.UpdateToolcallFinishedResultParams{
		Result:          "dataset result successfully processed",
		DurationSeconds: 0,
		ID:              toolcall.ID,
	}); err != nil {
		return fmt.Errorf("failed to finish fallback dataset tool call: %w", err)
	}
	return nil
}

func buildFallbackDataset(records []map[string]any, removedHashes int, failure error) tools.DatasetResult {
	items := make([]map[string]any, 0, len(records))
	seen := make(map[string]struct{}, len(records))
	for _, record := range records {
		if record == nil {
			continue
		}
		item := make(map[string]any, len(record)+1)
		for key, value := range record {
			item[key] = value
		}
		tools.CanonicalizeRecordSourceURL(item)
		recordType, ok := item["record_type"].(string)
		if !ok || strings.TrimSpace(recordType) == "" {
			item["record_type"] = "untyped"
		}
		canonical, err := json.Marshal(item)
		if err != nil {
			continue
		}
		if _, exists := seen[string(canonical)]; exists {
			continue
		}
		seen[string(canonical)] = struct{}{}
		items = append(items, item)
	}

	fields := fallbackDatasetFields(items)
	typeCounts := map[string]int{}
	hostCounts := map[string]int{}
	sourceCounts := map[string]int{}
	for _, item := range items {
		recordType, _ := item["record_type"].(string)
		typeCounts[recordType]++
		source := fallbackSourceURL(item)
		if source == "" {
			source = "unknown"
		}
		sourceCounts[source]++
		host := fallbackSourceHost(source)
		if host == "" {
			host = "unknown"
		}
		hostCounts[host]++
	}

	groups := make([]tools.DatasetGroup, 0, len(typeCounts)+len(hostCounts))
	for _, entry := range sortedFallbackCounts(typeCounts) {
		groups = append(groups, tools.DatasetGroup{Field: "record_type", Value: entry.name, Count: entry.count})
	}
	for _, entry := range sortedFallbackCounts(hostCounts) {
		groups = append(groups, tools.DatasetGroup{Field: "source_host", Value: entry.name, Count: entry.count})
	}

	reason := fallbackFailureText(failure)
	notes := []string{fmt.Sprintf("The dataset curator failed after two attempts (%s); this dataset was auto-built from the task's %d accepted records without curator normalization.", reason, len(records))}
	if removedHashes > 0 {
		notes = append(notes, fmt.Sprintf("Removed %d unverified content_hash value(s) because no crawl page of this task produced them.", removedHashes))
	}

	return tools.DatasetResult{
		Message: fmt.Sprintf("Auto-built a fallback dataset from %d accepted records after dataset curation failed after two attempts: %s", len(records), reason),
		Summary: "Auto-built fallback dataset from the accepted collect_result records; its fields, items and counts were derived mechanically and were not normalized by the curator.",
		Fields:  fields,
		Items:   items,
		Groups:  groups,
		Stats: map[string]any{
			"total":      len(items),
			"per_type":   typeCounts,
			"per_source": sourceCounts,
		},
		Notes: notes,
	}
}

func fallbackDatasetFields(items []map[string]any) []tools.DatasetField {
	types := map[string]string{}
	for _, item := range items {
		for key, value := range item {
			types[key] = mergeFallbackType(types[key], fallbackValueType(value))
		}
	}
	names := make([]string, 0, len(types))
	for name := range types {
		names = append(names, name)
	}
	sort.Strings(names)
	fields := make([]tools.DatasetField, 0, len(names))
	for _, name := range names {
		fields = append(fields, tools.DatasetField{
			Name:        name,
			Type:        types[name],
			Description: "Type inferred from the accepted records; the fallback dataset was not normalized by the curator.",
		})
	}
	return fields
}

func fallbackValueType(value any) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64:
		if math.Trunc(typed) == typed {
			return "integer"
		}
		return "number"
	case float32:
		if math.Trunc(float64(typed)) == float64(typed) {
			return "integer"
		}
		return "number"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return "integer"
	case json.Number:
		if _, err := typed.Int64(); err == nil {
			return "integer"
		}
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return "string"
	}
}

func mergeFallbackType(current, next string) string {
	if current == "" {
		return next
	}
	if next == "" || current == next {
		return current
	}
	if current == "null" {
		return next
	}
	if next == "null" {
		return current
	}
	if (current == "integer" && next == "number") || (current == "number" && next == "integer") {
		return "number"
	}
	return "string"
}

func fallbackSourceURL(item map[string]any) string {
	source, _ := item["source_url"].(string)
	return strings.TrimSpace(source)
}

func fallbackSourceHost(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}

type fallbackCount struct {
	name  string
	count int
}

func sortedFallbackCounts(counts map[string]int) []fallbackCount {
	entries := make([]fallbackCount, 0, len(counts))
	for name, count := range counts {
		entries = append(entries, fallbackCount{name: name, count: count})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].name < entries[j].name
	})
	return entries
}

func fallbackFailureText(err error) string {
	if err == nil {
		return "unknown error"
	}
	text := strings.Join(strings.Fields(err.Error()), " ")
	const limit = 300
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "..."
	}
	return text
}

func datasetNotesMentionContentHash(notes []string) bool {
	for _, note := range notes {
		if strings.Contains(strings.ToLower(note), "content_hash") {
			return true
		}
	}
	return false
}

func jsonRecordsForPrompt(records []map[string]any, limit int) (string, int, error) {
	encoded, err := json.Marshal(records)
	if err != nil {
		return "", 0, err
	}
	if len(encoded) <= limit {
		return string(encoded), len(records), nil
	}

	included, size := 0, 2
	for _, record := range records {
		part, err := json.Marshal(record)
		if err != nil {
			return "", 0, err
		}
		next := size + len(part)
		if included > 0 {
			next++
		}
		if next > limit {
			break
		}
		size = next
		included++
	}

	trimmed, err := json.Marshal(records[:included])
	if err != nil {
		return "", 0, err
	}
	return string(trimmed), included, nil
}

func buildDatasetCuratorUserMessage(task database.Task, report, recordsJSON string, included, total, removedHashes int) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Task title: %s\n\n", strings.TrimSpace(task.Title))
	b.WriteString("Task input:\n")
	b.WriteString(strings.TrimSpace(task.Input))
	b.WriteString("\n\nTask report:\n")
	if strings.TrimSpace(report) == "" {
		b.WriteString("(no task report was recorded)")
	} else {
		b.WriteString(report)
	}
	fmt.Fprintf(&b, "\n\nAccepted records: %d (finished collect_result payloads only).\n", total)
	b.WriteString("\nCollected records (JSON array):\n")
	b.WriteString(recordsJSON)
	b.WriteString("\n")
	if included < total {
		fmt.Fprintf(&b, "\nPrompt budget note: the records payload was trimmed to fit %d KiB; %d of %d records are included and %d are omitted.\n", datasetCuratorRecordsLimit>>10, included, total, total-included)
	}
	if removedHashes > 0 {
		fmt.Fprintf(&b, "\nContent-hash provenance note: %d record content_hash value(s) were removed because no crawl page of this task produced them. Your notes must state that those unverified content_hash values were removed (mention content_hash and the count); do not invent or restore them.\n", removedHashes)
	}

	return b.String()
}

func (fp *flowProvider) performSubtasksGenerator(
	ctx context.Context,
	taskID int64,
	systemGeneratorTmpl, userGeneratorTmpl, input string,
) ([]tools.SubtaskInfo, error) {
	var (
		subtaskList  tools.SubtaskList
		msgChainType = database.MsgchainTypeGenerator
		optAgentType = agentByChain[msgChainType]
	)

	chain := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemGeneratorTmpl),
		llms.TextParts(llms.ChatMessageTypeHuman, userGeneratorTmpl),
	}

	memorist, err := fp.GetMemoristHandler(ctx, &taskID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get memorist handler: %w", err)
	}

	searcher, err := fp.GetTaskSearcherHandler(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get searcher handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.GeneratorExecutorConfig{
		TaskID:   taskID,
		Memorist: memorist,
		Searcher: searcher,
		SubtaskList: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			decoded, err := decodeGeneratorSubtaskList(args)
			if err != nil {
				return "", err
			}
			subtaskList = decoded
			return "subtask list successfully processed", nil
		},
	}
	executor, err := fp.executor.GetGeneratorExecutor(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get generator executor: %w", err)
	}

	chainBlob, err := json.Marshal(chain)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal msg chain: %w", err)
	}

	msgChain, err := fp.db.CreateMsgChain(ctx, database.CreateMsgChainParams{
		Type:          msgChainType,
		Model:         fp.Model(optAgentType),
		ModelProvider: string(fp.Type()),
		Chain:         chainBlob,
		FlowID:        fp.flowID,
		TaskID:        database.Int64ToNullInt64(&taskID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create msg chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChain.ID, &taskID, nil, chain, executor, fp.summarizer)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtasks generator result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			input,
			fp.subtasksToMarkdown(subtaskList.Subtasks),
			&taskID,
			nil,
		)
	}

	return subtaskList.Subtasks, nil
}

func decodeGeneratorSubtaskList(args json.RawMessage) (tools.SubtaskList, error) {
	var list tools.SubtaskList
	if err := json.Unmarshal(args, &list); err != nil {
		return list, fmt.Errorf("failed to unmarshal subtask list: %w", err)
	}
	if err := list.Validate(); err != nil {
		return list, fmt.Errorf("invalid subtask list: %w", err)
	}
	return list, nil
}

func (fp *flowProvider) performSubtasksRefiner(
	ctx context.Context,
	taskID int64,
	plannedSubtasks []database.Subtask,
	systemRefinerTmpl, userRefinerTmpl, input string,
) ([]tools.SubtaskInfo, error) {
	var (
		subtaskPatch tools.SubtaskPatch
		chain        []llms.MessageContent
		msgChainType = database.MsgchainTypeRefiner
		optAgentType = agentByChain[msgChainType]
	)

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"task_id":        taskID,
		"planned_count":  len(plannedSubtasks),
		"msg_chain_type": msgChainType,
		"opt_agent_type": optAgentType,
	})

	logger.Debug("starting subtasks refiner")

	startTime := time.Now()

	restoreChain := func(msgChain json.RawMessage) ([]llms.MessageContent, error) {
		var msgList []llms.MessageContent
		err := json.Unmarshal(msgChain, &msgList)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal msg chain: %w", err)
		}

		ast, err := cast.NewChainAST(msgList, true)
		if err != nil {
			return nil, fmt.Errorf("failed to create refiner chain ast: %w", err)
		}

		if len(ast.Sections) == 0 {
			return nil, fmt.Errorf("failed to get sections from refiner chain ast")
		}

		systemSection := ast.Sections[0] // there may be multiple sections due to reflector agent
		systemMessage := llms.TextParts(llms.ChatMessageTypeSystem, systemRefinerTmpl)
		systemSection.Header.SystemMessage = &systemMessage

		// remove the last report with subtasks list/patch
		for idx := len(systemSection.Body) - 1; idx >= 0; idx-- {
			if systemSection.Body[idx].Type == cast.RequestResponse {
				systemSection.Body = systemSection.Body[:idx]
				break
			}
		}

		// build human message with tool calls history
		// we combine the history into single part for better LLMs compatibility
		toolCalls := extractToolCallsFromChain(systemSection.Messages())
		toolCallsHistory := extractHistoryFromHumanMessage(systemSection.Header.HumanMessage)
		combinedToolCallsHistory := appendNewToolCallsToHistory(toolCallsHistory, toolCalls)
		combinedUserRefinerTmpl := combineHistoryToolCallsToHumanMessage(combinedToolCallsHistory, userRefinerTmpl)
		humanMessage := llms.TextParts(llms.ChatMessageTypeHuman, combinedUserRefinerTmpl)
		systemSection.Header.HumanMessage = &humanMessage

		// reset messages in the chain, it's already saved in the header
		systemSection.Body = []*cast.BodyPair{}

		// restore the chain
		return systemSection.Messages(), nil
	}

	msgChain, err := fp.db.GetFlowTaskTypeLastMsgChain(ctx, database.GetFlowTaskTypeLastMsgChainParams{
		FlowID: fp.flowID,
		TaskID: database.Int64ToNullInt64(&taskID),
		Type:   msgChainType,
	})
	if err != nil || isEmptyChain(msgChain.Chain) {
		// fallback to generator chain if refiner chain is not found or empty
		msgChain, err = fp.db.GetFlowTaskTypeLastMsgChain(ctx, database.GetFlowTaskTypeLastMsgChainParams{
			FlowID: fp.flowID,
			TaskID: database.Int64ToNullInt64(&taskID),
			Type:   database.MsgchainTypeGenerator,
		})
		if err != nil || isEmptyChain(msgChain.Chain) {
			// is unexpected, but we should fallback to empty chain
			chain = []llms.MessageContent{
				llms.TextParts(llms.ChatMessageTypeSystem, systemRefinerTmpl),
				llms.TextParts(llms.ChatMessageTypeHuman, userRefinerTmpl),
			}
		} else {
			if chain, err = restoreChain(msgChain.Chain); err != nil {
				return nil, fmt.Errorf("failed to restore chain from generator state: %w", err)
			}
		}
	} else {
		if chain, err = restoreChain(msgChain.Chain); err != nil {
			return nil, fmt.Errorf("failed to restore chain from refiner state: %w", err)
		}
	}

	memorist, err := fp.GetMemoristHandler(ctx, &taskID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get memorist handler: %w", err)
	}

	searcher, err := fp.GetTaskSearcherHandler(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get searcher handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.RefinerExecutorConfig{
		TaskID:   taskID,
		Memorist: memorist,
		Searcher: searcher,
		SubtaskPatch: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			logger.WithField("args_len", len(args)).Debug("received subtask patch")
			if err := json.Unmarshal(args, &subtaskPatch); err != nil {
				logger.WithError(err).Error("failed to unmarshal subtask patch")
				return "", fmt.Errorf("failed to unmarshal subtask patch: %w", err)
			}
			if err := subtaskPatch.Validate(); err != nil {
				logger.WithError(err).Error("invalid subtask patch")
				return "", fmt.Errorf("invalid subtask patch: %w", err)
			}
			logger.WithField("operations_count", len(subtaskPatch.Operations)).Debug("subtask patch validated")
			return "subtask patch successfully processed", nil
		},
	}
	executor, err := fp.executor.GetRefinerExecutor(cfg)
	if err != nil {
		logger.WithError(err).Error("failed to get refiner executor")
		return nil, fmt.Errorf("failed to get refiner executor: %w", err)
	}

	chainBlob, err := json.Marshal(chain)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal msg chain: %w", err)
	}

	msgChain, err = fp.db.CreateMsgChain(ctx, database.CreateMsgChainParams{
		Type:            msgChainType,
		Model:           fp.Model(optAgentType),
		ModelProvider:   string(fp.Type()),
		Chain:           chainBlob,
		FlowID:          fp.flowID,
		TaskID:          database.Int64ToNullInt64(&taskID),
		DurationSeconds: time.Since(startTime).Seconds(),
	})
	if err != nil {
		obs.LogErrorOrCancel(logger, err, "failed to create msg chain")
		return nil, fmt.Errorf("failed to create msg chain: %w", err)
	}

	logger.WithField("msg_chain_id", msgChain.ID).Debug("created msg chain for refiner")

	err = fp.performAgentChain(ctx, optAgentType, msgChain.ID, &taskID, nil, chain, executor, fp.summarizer)
	if err != nil {
		obs.LogErrorOrCancel(logger, err, "failed to perform subtasks refiner agent chain")
		return nil, fmt.Errorf("failed to get subtasks refiner result: %w", err)
	}

	// Apply the patch operations to the planned subtasks
	result, err := applySubtaskOperations(plannedSubtasks, subtaskPatch, logger)
	if err != nil {
		logger.WithError(err).Error("failed to apply subtask operations")
		return nil, fmt.Errorf("failed to apply subtask operations: %w", err)
	}

	logger.WithFields(logrus.Fields{
		"input_count":  len(plannedSubtasks),
		"output_count": len(result),
		"operations":   len(subtaskPatch.Operations),
	}).Debug("successfully applied subtask patch")

	subtasks := convertSubtaskInfoPatch(result)
	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			input,
			fp.subtasksToMarkdown(subtasks),
			&taskID,
			nil,
		)
	}

	return subtasks, nil
}

func (fp *flowProvider) performCoder(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemCoderTmpl, userCoderTmpl, question string,
) (string, error) {
	var (
		codeResult   tools.CodeResult
		msgChainType = database.MsgchainTypeCoder
		optAgentType = agentByChain[msgChainType]
	)

	adviser, err := fp.GetAskAdviceHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get adviser handler: %w", err)
	}

	installer, err := fp.GetInstallerHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get installer handler: %w", err)
	}

	memorist, err := fp.GetMemoristHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get memorist handler: %w", err)
	}

	searcher, err := fp.GetSubtaskSearcherHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get searcher handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.CoderExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		Adviser:   adviser,
		Installer: installer,
		Memorist:  memorist,
		Searcher:  searcher,
		CodeResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &codeResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal result: %w", err)
			}
			return "code result successfully processed", nil
		},
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetCoderExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get coder executor: %w", err)
	}

	if fp.planning {
		userCoderTmplWithPlan, err := fp.performPlanner(
			ctx, taskID, subtaskID, optAgentType, executor, userCoderTmpl, question,
		)
		if err != nil {
			logrus.WithContext(ctx).WithError(err).Warn("failed to get task plan from planner, proceeding without plan")
		} else {
			userCoderTmpl = userCoderTmplWithPlan
		}
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemCoderTmpl, userCoderTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task coder result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			codeResult.Result,
			taskID,
			subtaskID,
		)
	}

	return codeResult.Result, nil
}

func (fp *flowProvider) performInstaller(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemInstallerTmpl, userInstallerTmpl, question string,
) (string, error) {
	var (
		maintenanceResult tools.MaintenanceResult
		msgChainType      = database.MsgchainTypeInstaller
		optAgentType      = agentByChain[msgChainType]
	)

	adviser, err := fp.GetAskAdviceHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get adviser handler: %w", err)
	}

	memorist, err := fp.GetMemoristHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get memorist handler: %w", err)
	}

	searcher, err := fp.GetSubtaskSearcherHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get searcher handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.InstallerExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		Adviser:   adviser,
		Memorist:  memorist,
		Searcher:  searcher,
		MaintenanceResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &maintenanceResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal result: %w", err)
			}
			return "maintenance result successfully processed", nil
		},
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetInstallerExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get installer executor: %w", err)
	}

	if fp.planning {
		userInstallerTmplWithPlan, err := fp.performPlanner(
			ctx, taskID, subtaskID, optAgentType, executor, userInstallerTmpl, question,
		)
		if err != nil {
			logrus.WithContext(ctx).WithError(err).Warn("failed to get task plan from planner, proceeding without plan")
		} else {
			userInstallerTmpl = userInstallerTmplWithPlan
		}
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemInstallerTmpl, userInstallerTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task installer result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			maintenanceResult.Result,
			taskID,
			subtaskID,
		)
	}

	return maintenanceResult.Result, nil
}

func (fp *flowProvider) performMemorist(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemMemoristTmpl, userMemoristTmpl, question string,
) (string, error) {
	var (
		memoristResult tools.MemoristResult
		msgChainType   = database.MsgchainTypeMemorist
		optAgentType   = agentByChain[msgChainType]
	)

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.MemoristExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		SearchResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &memoristResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal result: %w", err)
			}
			return "memorist result successfully processed", nil
		},
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetMemoristExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get memorist executor: %w", err)
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemMemoristTmpl, userMemoristTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task memorist result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			memoristResult.Result,
			taskID,
			subtaskID,
		)
	}

	return memoristResult.Result, nil
}

func (fp *flowProvider) performCrawler(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemCrawlerTmpl, userCrawlerTmpl, question string,
) (string, error) {
	var (
		collectResult tools.CollectResult
		msgChainType  = database.MsgchainTypeCrawler
		optAgentType  = agentByChain[msgChainType]
	)

	adviser, err := fp.GetAskAdviceHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get adviser handler: %w", err)
	}

	coder, err := fp.GetCoderHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get coder handler: %w", err)
	}

	installer, err := fp.GetInstallerHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get installer handler: %w", err)
	}

	memorist, err := fp.GetMemoristHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get memorist handler: %w", err)
	}

	searcher, err := fp.GetSubtaskSearcherHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get searcher handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	dataDir := ""
	if fp.cfg != nil {
		dataDir = fp.cfg.DataDir
	}
	cfg := tools.CrawlerExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		Adviser:   adviser,
		Coder:     coder,
		Installer: installer,
		Memorist:  memorist,
		Searcher:  searcher,
		CollectResult: tools.CollectResultHandler(
			dataDir,
			uint64(fp.flowID),
			&collectResult,
		),
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetCrawlerExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get crawler executor: %w", err)
	}

	if fp.planning {
		userCrawlerTmplWithPlan, err := fp.performPlanner(
			ctx, taskID, subtaskID, optAgentType, executor, userCrawlerTmpl, question,
		)
		if err != nil {
			logrus.WithContext(ctx).WithError(err).Warn("failed to get task plan from planner, proceeding without plan")
		} else {
			userCrawlerTmpl = userCrawlerTmplWithPlan
		}
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemCrawlerTmpl, userCrawlerTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task crawler result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			collectResult.Result,
			taskID,
			subtaskID,
		)
	}

	return collectResult.Result, nil
}

func (fp *flowProvider) performSearcher(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemSearcherTmpl, userSearcherTmpl, question string,
) (string, error) {
	var (
		searchResult tools.SearchResult
		msgChainType = database.MsgchainTypeSearcher
		optAgentType = agentByChain[msgChainType]
	)

	memorist, err := fp.GetMemoristHandler(ctx, taskID, subtaskID)
	if err != nil {
		return "", fmt.Errorf("failed to get memorist handler: %w", err)
	}

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.SearcherExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		Memorist:  memorist,
		SearchResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &searchResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal result: %w", err)
			}
			return "search result successfully processed", nil
		},
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetSearcherExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get searcher executor: %w", err)
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemSearcherTmpl, userSearcherTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task searcher result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			searchResult.Result,
			taskID,
			subtaskID,
		)
	}

	return searchResult.Result, nil
}

func (fp *flowProvider) performEnricher(
	ctx context.Context,
	taskID, subtaskID *int64,
	systemEnricherTmpl, userEnricherTmpl, question string,
) (string, error) {
	var (
		enricherResult tools.EnricherResult
		msgChainType   = database.MsgchainTypeEnricher
		optAgentType   = agentByChain[msgChainType]
	)

	ctx = tools.PutAgentContext(ctx, msgChainType)
	cfg := tools.EnricherExecutorConfig{
		TaskID:    taskID,
		SubtaskID: subtaskID,
		EnricherResult: func(ctx context.Context, name string, args json.RawMessage) (string, error) {
			err := json.Unmarshal(args, &enricherResult)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal result: %w", err)
			}
			return "enrich result successfully processed", nil
		},
		Summarizer: fp.GetSummarizeResultHandler(taskID, subtaskID),
	}
	executor, err := fp.executor.GetEnricherExecutor(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to get enricher executor: %w", err)
	}

	msgChainID, chain, err := fp.restoreChain(
		ctx, taskID, subtaskID, optAgentType, msgChainType, systemEnricherTmpl, userEnricherTmpl,
	)
	if err != nil {
		return "", fmt.Errorf("failed to restore chain: %w", err)
	}

	err = fp.performAgentChain(ctx, optAgentType, msgChainID, taskID, subtaskID, chain, executor, fp.summarizer)
	if err != nil {
		return "", fmt.Errorf("failed to get task enricher result: %w", err)
	}

	if agentCtx, ok := tools.GetAgentContext(ctx); ok {
		_, _ = fp.putAgentLog(
			ctx,
			agentCtx.ParentAgentType,
			agentCtx.CurrentAgentType,
			question,
			enricherResult.Result,
			taskID,
			subtaskID,
		)
	}

	return enricherResult.Result, nil
}

// performPlanner invokes adviser to create an execution plan for agent tasks
func (fp *flowProvider) performPlanner(
	ctx context.Context,
	taskID, subtaskID *int64,
	opt pconfig.ProviderOptionsType,
	executor tools.ContextToolsExecutor,
	userTmpl, question string,
) (string, error) {
	ctx, span := obs.Observer.NewSpan(ctx, obs.SpanKindInternal, "providers.flowProvider.performPlanner")
	defer span.End()

	toolCallID := templates.GenerateFromPattern(fp.tcIDTemplate, tools.AdviceToolName)
	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"task_id":      taskID,
		"subtask_id":   subtaskID,
		"agent_type":   string(opt),
		"tool_call_id": toolCallID,
	})

	logger.Debug("requesting task plan from adviser (planner)")

	// 1. Format Question for task planning
	planQuestionData := map[string]any{
		"AgentType":    string(opt),
		"TaskQuestion": question,
	}

	planQuestion, err := fp.prompter.RenderTemplate(templates.PromptTypeQuestionTaskPlanner, planQuestionData)
	if err != nil {
		return "", fmt.Errorf("failed to render task planner question: %w", err)
	}

	// 2. Call adviser handler with custom observation name "planner"
	askAdvice := tools.AskAdvice{
		Question: planQuestion,
	}

	askAdviceJSON, err := json.Marshal(askAdvice)
	if err != nil {
		return "", fmt.Errorf("failed to marshal ask advice: %w", err)
	}

	logger.Debug("executing adviser handler for task planning")
	plan, err := executor.Execute(ctx, 0, toolCallID, tools.AdviceToolName, "planner", "", askAdviceJSON)
	if err != nil {
		return "", fmt.Errorf("failed to execute adviser handler: %w", err)
	}

	logger.WithField("plan_length", len(plan)).Debug("task plan created successfully")

	// Wrap original request with execution plan using template
	taskAssignment, err := fp.prompter.RenderTemplate(templates.PromptTypeTaskAssignmentWrapper, map[string]any{
		"OriginalRequest": userTmpl,
		"ExecutionPlan":   plan,
	})
	if err != nil {
		return "", fmt.Errorf("failed to render task assignment wrapper: %w", err)
	}

	return taskAssignment, nil
}

// performMentor invokes adviser to monitor agent execution progress
func (fp *flowProvider) performMentor(
	ctx context.Context,
	opt pconfig.ProviderOptionsType,
	chainID int64,
	taskID, subtaskID *int64,
	chain []llms.MessageContent,
	executor tools.ContextToolsExecutor,
	lastToolCall llms.ToolCall,
	lastToolResult string,
) (string, error) {
	ctx, span := obs.Observer.NewSpan(ctx, obs.SpanKindInternal, "providers.flowProvider.performMentor")
	defer span.End()

	if lastToolCall.FunctionCall == nil {
		return "", fmt.Errorf("last tool call function call is nil")
	}

	toolCallID := templates.GenerateFromPattern(fp.tcIDTemplate, tools.AdviceToolName)
	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"chain_id":       chainID,
		"task_id":        taskID,
		"subtask_id":     subtaskID,
		"last_tool_name": lastToolCall.FunctionCall.Name,
		"agent_type":     string(opt),
		"tool_call_id":   toolCallID,
	})

	logger.Debug("invoking execution adviser for progress monitoring (mentor)")

	// 1. Collect recent messages from chain
	recentMessages := getRecentMessages(chain)

	// 2. Extract all executed tool calls from chain
	executedToolCalls := extractToolCallsFromChain(chain)

	// 3. Get subtask description
	subtaskDesc := ""
	if subtaskID != nil {
		if subtask, err := fp.db.GetSubtask(ctx, *subtaskID); err == nil {
			subtaskDesc = subtask.Description
		}
	}

	// 4. Extract original agent prompt from chain
	agentPrompt := extractAgentPromptFromChain(chain)

	// 5. Format Question through new template
	questionData := map[string]any{
		"SubtaskDescription": subtaskDesc,
		"AgentType":          string(opt),
		"AgentPrompt":        agentPrompt,
		"RecentMessages":     recentMessages,
		"ExecutedToolCalls":  executedToolCalls,
		"LastToolName":       lastToolCall.FunctionCall.Name,
		"LastToolArgs":       formatToolCallArguments(lastToolCall.FunctionCall.Arguments),
		"LastToolResult":     cutString(lastToolResult, 4096),
	}

	question, err := fp.prompter.RenderTemplate(templates.PromptTypeQuestionExecutionMonitor, questionData)
	if err != nil {
		return "", fmt.Errorf("failed to render execution monitor question: %w", err)
	}

	// 6. Call adviser handler with custom observation name "mentor"
	askAdvice := tools.AskAdvice{
		Question: question,
	}

	askAdviceJSON, err := json.Marshal(askAdvice)
	if err != nil {
		return "", fmt.Errorf("failed to marshal ask advice: %w", err)
	}

	logger.Debug("executing adviser handler for execution monitoring")
	result, err := executor.Execute(ctx, 0, toolCallID, tools.AdviceToolName, "mentor", "", askAdviceJSON)
	if err != nil {
		return "", fmt.Errorf("failed to execute adviser handler: %w", err)
	}

	logger.WithField("result_length", len(result)).Debug("execution mentor completed successfully")
	return result, nil
}

func (fp *flowProvider) performSimpleChain(
	ctx context.Context,
	taskID, subtaskID *int64,
	opt pconfig.ProviderOptionsType,
	msgChainType database.MsgchainType,
	systemTmpl, userTmpl string,
) (string, error) {
	startTime := time.Now()

	chain := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemTmpl),
		llms.TextParts(llms.ChatMessageTypeHuman, userTmpl),
	}

	resp, err := retryTransient(ctx, delayBetweenRetries, func() (*llms.ContentResponse, error) {
		return fp.CallEx(ctx, opt, chain, nil)
	})
	if err != nil {
		return "", fmt.Errorf("failed to call simple chain: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	var parts []string
	var usage pconfig.CallUsage
	var reasoning *reasoning.ContentReasoning
	for _, choice := range resp.Choices {
		parts = append(parts, choice.Content)
		usage.Merge(fp.GetUsage(choice.GenerationInfo))
		// Preserve reasoning from first choice for simple chains (safe for all providers)
		if reasoning == nil && !choice.Reasoning.IsEmpty() {
			reasoning = choice.Reasoning
		}
	}

	// Update cost based on price info
	usage.UpdateCost(fp.GetPriceInfo(opt))

	// Universal pattern for simple chains - preserve reasoning if present
	msg := llms.MessageContent{Role: llms.ChatMessageTypeAI}
	content := strings.Join(parts, "\n")
	if part, ok := aiResponsePart(content, reasoning); ok {
		msg.Parts = append(msg.Parts, part)
	}
	chain = append(chain, msg)

	chainBlob, err := json.Marshal(chain)
	if err != nil {
		return "", fmt.Errorf("failed to marshal summarizer msg chain: %w", err)
	}

	if _, err = fp.db.CreateMsgChain(ctx, database.CreateMsgChainParams{
		Type:            msgChainType,
		Model:           fp.Model(opt),
		ModelProvider:   string(fp.Type()),
		UsageIn:         usage.Input,
		UsageOut:        usage.Output,
		UsageCacheIn:    usage.CacheRead,
		UsageCacheOut:   usage.CacheWrite,
		UsageCostIn:     usage.CostInput,
		UsageCostOut:    usage.CostOutput,
		DurationSeconds: time.Since(startTime).Seconds(),
		Chain:           chainBlob,
		FlowID:          fp.flowID,
		TaskID:          database.Int64ToNullInt64(taskID),
		SubtaskID:       database.Int64ToNullInt64(subtaskID),
	}); err != nil {
		return "", fmt.Errorf("failed to create simple msg chain: %w", err)
	}

	return strings.Join(parts, "\n\n"), nil
}
