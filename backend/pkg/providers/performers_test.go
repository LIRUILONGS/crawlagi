package providers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"crawlagi/pkg/database"
	"crawlagi/pkg/providers/provider"
	"crawlagi/pkg/providers/tester/mock"
	"crawlagi/pkg/schema"
	"crawlagi/pkg/templates"
	"crawlagi/pkg/tools"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vxcontrol/langchaingo/llms"
)

type performerDatasetCuratorQuerier struct {
	performerChainQuerier

	toolcalls        []database.Toolcall
	tasks            []database.Task
	chains           []database.CreateMsgChainParams
	createdToolcalls []database.CreateToolcallParams
	finishedCalls    []database.UpdateToolcallFinishedResultParams
}

func (q *performerDatasetCuratorQuerier) GetFlowToolcalls(ctx context.Context, _ int64) ([]database.Toolcall, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return q.toolcalls, nil
}

func (q *performerDatasetCuratorQuerier) GetFlowTasks(ctx context.Context, _ int64) ([]database.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return q.tasks, nil
}

func (q *performerDatasetCuratorQuerier) GetFlowSubtasks(ctx context.Context, _ int64) ([]database.Subtask, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return nil, nil
}

func (q *performerDatasetCuratorQuerier) CreateMsgChain(ctx context.Context, arg database.CreateMsgChainParams) (database.Msgchain, error) {
	if err := ctx.Err(); err != nil {
		return database.Msgchain{}, err
	}

	q.chains = append(q.chains, arg)

	return database.Msgchain{ID: int64(len(q.chains))}, nil
}

func (q *performerDatasetCuratorQuerier) CreateToolcall(ctx context.Context, arg database.CreateToolcallParams) (database.Toolcall, error) {
	if err := ctx.Err(); err != nil {
		return database.Toolcall{}, err
	}

	q.createdToolcalls = append(q.createdToolcalls, arg)
	toolcall := database.Toolcall{
		ID:        int64(len(q.toolcalls)) + 1000,
		CallID:    arg.CallID,
		Status:    arg.Status,
		Name:      arg.Name,
		Args:      arg.Args,
		FlowID:    arg.FlowID,
		TaskID:    arg.TaskID,
		SubtaskID: arg.SubtaskID,
	}
	q.toolcalls = append(q.toolcalls, toolcall)

	return toolcall, nil
}

func (q *performerDatasetCuratorQuerier) UpdateToolcallFinishedResult(
	ctx context.Context, arg database.UpdateToolcallFinishedResultParams,
) (database.Toolcall, error) {
	if err := ctx.Err(); err != nil {
		return database.Toolcall{}, err
	}

	q.finishedCalls = append(q.finishedCalls, arg)
	for i := range q.toolcalls {
		if q.toolcalls[i].ID != arg.ID {
			continue
		}
		q.toolcalls[i].Status = database.ToolcallStatusFinished
		q.toolcalls[i].Result = arg.Result
		q.toolcalls[i].DurationSeconds = arg.DurationSeconds
		return q.toolcalls[i], nil
	}

	return database.Toolcall{}, errors.New("the fallback tool call was not created before it was finished")
}

type performerDatasetCuratorFlowExecutor struct {
	tools.FlowToolsExecutor
	executor *performerDatasetCuratorExecutor
}

func (f performerDatasetCuratorFlowExecutor) GetDatasetCuratorExecutor(cfg tools.DatasetCuratorExecutorConfig) (tools.ContextToolsExecutor, error) {
	f.executor.cfg = cfg
	return f.executor, nil
}

type performerDatasetCuratorCall struct {
	name string
	args string
}

type performerDatasetCuratorExecutor struct {
	tools.ContextToolsExecutor
	cfg   tools.DatasetCuratorExecutorConfig
	calls []performerDatasetCuratorCall
}

func (e *performerDatasetCuratorExecutor) Tools() []llms.Tool {
	return []llms.Tool{{
		Type:     "function",
		Function: &llms.FunctionDefinition{Name: tools.DatasetResultToolName},
	}}
}

func (e *performerDatasetCuratorExecutor) Execute(
	ctx context.Context, _ int64, _, name, _, _ string, args json.RawMessage,
) (string, error) {
	e.calls = append(e.calls, performerDatasetCuratorCall{name: name, args: string(args)})
	if name == tools.DatasetResultToolName && e.cfg.DatasetResult != nil {
		return e.cfg.DatasetResult(ctx, name, args)
	}

	return "ok", nil
}

func (e *performerDatasetCuratorExecutor) GetToolSchema(string) (*schema.Schema, error) {
	return &schema.Schema{}, nil
}

func (e *performerDatasetCuratorExecutor) IsBarrierFunction(name string) bool {
	return name == tools.DatasetResultToolName
}

func (e *performerDatasetCuratorExecutor) IsFunctionExists(name string) bool {
	return name == tools.DatasetResultToolName
}

func (e *performerDatasetCuratorExecutor) GetBarrierToolNames() []string {
	return []string{tools.DatasetResultToolName}
}

func (e *performerDatasetCuratorExecutor) GetBarrierTools() []tools.FunctionInfo {
	return nil
}

func performerDatasetCuratorHumanText(t *testing.T, chain []llms.MessageContent) string {
	t.Helper()

	for _, msg := range chain {
		if msg.Role != llms.ChatMessageTypeHuman {
			continue
		}
		var b strings.Builder
		for _, part := range msg.Parts {
			if text, ok := part.(llms.TextContent); ok {
				b.WriteString(text.Text)
			}
		}

		return b.String()
	}
	t.Fatal("the dataset curator chain has no human message")

	return ""
}

func TestPerformer_PerformTaskDatasetCurator_SkipsATaskWithoutRecords(t *testing.T) {
	const taskID = int64(7)

	withoutRecords, err := json.Marshal(map[string]any{"url": "https://a.example/page"})
	require.NoError(t, err)
	otherTaskRecords, err := json.Marshal(map[string]any{
		"records": []map[string]any{{"id": "other", "source_url": "https://a.example/other"}},
	})
	require.NoError(t, err)
	rejectedTaskRecords, err := json.Marshal(map[string]any{
		"records": []map[string]any{{"id": "rejected", "source_url": "https://a.example/rejected"}},
	})
	require.NoError(t, err)

	db := &performerDatasetCuratorQuerier{toolcalls: []database.Toolcall{
		{ID: 1, Name: tools.CollectResultToolName, Args: withoutRecords, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
		{ID: 2, Name: tools.CollectResultToolName, Args: otherTaskRecords, TaskID: sql.NullInt64{Int64: taskID + 1, Valid: true}, Status: database.ToolcallStatusFinished},
		{ID: 3, Name: tools.CollectResultToolName, Args: rejectedTaskRecords, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFailed},
	}}
	prv := &performerFailingProvider{err: errors.New("the curator must not call a model without records")}

	fp := newFlowProvider()
	fp.flowID = 42
	fp.db = db
	fp.Provider = prv
	fp.prompter = templates.NewDefaultPrompter()

	err = fp.performTaskDatasetCurator(context.Background(), taskID)
	require.NoError(t, err)

	assert.Empty(t, db.chains, "no dataset curator chain is created without records")
	assert.Zero(t, prv.calls, "no model call is made without records")
}

func TestPerformer_PerformTaskDatasetCurator_CuratesTheTasksRecordsIntoADatasetChain(t *testing.T) {
	const taskID = int64(7)

	records := []map[string]any{
		{"id": "sku-1", "name": "Widget", "source_url": "https://a.example/products", "license": "MIT"},
		{"id": "sku-2", "name": "Gadget", "source_url": "https://a.example/products?page=2"},
	}
	recordsArgs, err := json.Marshal(map[string]any{"records": records})
	require.NoError(t, err)
	otherTaskRecords, err := json.Marshal(map[string]any{
		"records": []map[string]any{{"id": "other-task-record", "source_url": "https://a.example/other"}},
	})
	require.NoError(t, err)
	reportArgs, err := json.Marshal(tools.TaskResult{Result: "The task report text.", Message: "Reported."})
	require.NoError(t, err)

	db := &performerDatasetCuratorQuerier{
		toolcalls: []database.Toolcall{
			{ID: 1, Name: tools.CollectResultToolName, Args: recordsArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
			{ID: 2, Name: tools.CollectResultToolName, Args: otherTaskRecords, TaskID: sql.NullInt64{Int64: taskID + 1, Valid: true}, Status: database.ToolcallStatusFinished},
			{ID: 3, Name: tools.ReportResultToolName, Args: reportArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
		},
		tasks: []database.Task{{
			ID:    taskID,
			Title: "Collect products",
			Input: "List the widgets and their prices.",
		}},
	}

	executor := &performerDatasetCuratorExecutor{}
	prv := mock.NewProvider(provider.ProviderOpenAI, "openai", "curator-model")
	prv.SetSequentialResponses(&llms.ContentResponse{Choices: []*llms.ContentChoice{{
		ToolCalls: []llms.ToolCall{{
			ID:           "call_1",
			Type:         "function",
			FunctionCall: &llms.FunctionCall{Name: tools.DatasetResultToolName, Arguments: `{"message":"Curated the two rows.","items":[{"id":"sku-1","name":"Widget","source_url":"https://a.example/products"},{"id":"sku-2","name":"Gadget","source_url":"https://a.example/products?page=2"}],"stats":{"total":2}}`},
		}},
	}}})

	fp := newFlowProvider()
	fp.flowID = 42
	fp.db = db
	fp.Provider = prv
	fp.prompter = templates.NewDefaultPrompter()
	fp.executor = performerDatasetCuratorFlowExecutor{executor: executor}
	fp.language = "English"
	fp.tcIDTemplate = "toolu_{r:24:b}"

	err = fp.performTaskDatasetCurator(context.Background(), taskID)
	require.NoError(t, err)

	require.Len(t, db.chains, 1)
	chain := db.chains[0]
	assert.Equal(t, database.MsgchainTypeDatasetCurator, chain.Type)
	assert.Equal(t, "curator-model", chain.Model)
	assert.True(t, chain.TaskID.Valid)
	assert.Equal(t, taskID, chain.TaskID.Int64)

	var messages []llms.MessageContent
	require.NoError(t, json.Unmarshal(chain.Chain, &messages))
	human := performerDatasetCuratorHumanText(t, messages)
	assert.Contains(t, human, "Collect products")
	assert.Contains(t, human, "List the widgets and their prices.")
	assert.Contains(t, human, "The task report text.")
	recordsJSON, err := json.Marshal(records)
	require.NoError(t, err)
	assert.Contains(t, human, string(recordsJSON))
	assert.NotContains(t, human, "other-task-record")
	assert.NotContains(t, human, "Prompt budget note")

	require.Len(t, executor.calls, 1)
	assert.Equal(t, tools.DatasetResultToolName, executor.calls[0].name)
	assert.Contains(t, executor.calls[0].args, `"stats":{"total":2}`)
	assert.Empty(t, db.createdToolcalls, "a successful curator run must not also write a fallback dataset")
	assert.Empty(t, db.finishedCalls, "a successful curator run must not also finish a fallback dataset")
}

// A record's content_hash survives only when a crawl page of the task produced
// it; the curator sees the removal note and is required to repeat it in notes.
func TestPerformer_PerformTaskDatasetCurator_StripsUnverifiedContentHashesAndNotesThem(t *testing.T) {
	const taskID = int64(7)
	const realHash = "sha256:6573a05c142a5f27db3de8208a90b3e51436cde7626fd18dbac2595574cff4a1"
	const fabricatedHash = "sha256:2f1b6ad4ee4a2f0f2b0d9e6c5d8f3e0c1a9b7d6c5e4f3a2b1c0d9e8f7a6b5c4d"

	recordsArgs, err := json.Marshal(map[string]any{
		"records": []map[string]any{
			{"id": "real", "name": "Real", "source_url": "https://a.example/page", "content_hash": realHash},
			{"id": "fake", "name": "Fake", "source_url": "https://a.example/page", "content_hash": fabricatedHash},
		},
	})
	require.NoError(t, err)
	crawlResult, err := json.Marshal(map[string]any{
		"pages": []map[string]any{{"url": "https://a.example/page", "content": "hello page"}},
	})
	require.NoError(t, err)

	db := &performerDatasetCuratorQuerier{
		toolcalls: []database.Toolcall{
			{ID: 1, Name: tools.CollectResultToolName, Args: recordsArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
			{ID: 2, Name: tools.CrawlToolName, Result: string(crawlResult), TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
		},
		tasks: []database.Task{{ID: taskID, Title: "Collect pages", Input: "List the pages."}},
	}
	executor := &performerDatasetCuratorExecutor{}
	prv := mock.NewProvider(provider.ProviderOpenAI, "openai", "curator-model")
	prv.SetSequentialResponses(performerDatasetToolCall("call_1", `{"message":"Curated two rows.","items":[{"id":"real","name":"Real","source_url":"https://a.example/page"},{"id":"fake","name":"Fake","source_url":"https://a.example/page"}],"stats":{"total":2},"notes":["Removed unverified content_hash values."]}`))

	fp := newFlowProvider()
	fp.flowID = 42
	fp.db = db
	fp.Provider = prv
	fp.prompter = templates.NewDefaultPrompter()
	fp.executor = performerDatasetCuratorFlowExecutor{executor: executor}
	fp.language = "English"
	fp.tcIDTemplate = "toolu_{r:24:b}"

	require.NoError(t, fp.performTaskDatasetCurator(context.Background(), taskID))
	require.Len(t, db.chains, 1)

	var messages []llms.MessageContent
	require.NoError(t, json.Unmarshal(db.chains[0].Chain, &messages))
	human := performerDatasetCuratorHumanText(t, messages)
	assert.Contains(t, human, "Accepted records: 2")
	assert.Contains(t, human, "Content-hash provenance note: 1 record content_hash value(s) were removed")
	assert.Contains(t, human, realHash)
	assert.NotContains(t, human, fabricatedHash)
}

// An empty dataset is never accepted for a task with accepted records; the
// chain is retried once with an explicit correction, and a second empty run
// would surface as an error rather than an empty recap.
func TestPerformer_PerformTaskDatasetCurator_RetriesOnceAfterAnEmptyDataset(t *testing.T) {
	const taskID = int64(7)

	recordsArgs, err := json.Marshal(map[string]any{
		"records": []map[string]any{{"id": "1", "name": "Widget", "source_url": "https://a.example/products"}},
	})
	require.NoError(t, err)
	const emptyArgs = `{"message":"No items.","items":[],"stats":{"total":0}}`
	const validArgs = `{"message":"Curated one row.","items":[{"id":"1","name":"Widget","source_url":"https://a.example/products"}],"stats":{"total":1}}`

	db := &performerDatasetCuratorQuerier{
		toolcalls: []database.Toolcall{
			{ID: 1, Name: tools.CollectResultToolName, Args: recordsArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
		},
		tasks: []database.Task{{ID: taskID, Title: "Collect products", Input: "List the widgets."}},
	}
	executor := &performerDatasetCuratorExecutor{}
	prv := mock.NewProvider(provider.ProviderOpenAI, "openai", "curator-model")
	prv.SetSequentialResponses(
		performerDatasetToolCall("call_1", emptyArgs),
		emptyArgs,
		emptyArgs,
		emptyArgs,
		performerDatasetToolCall("call_2", validArgs),
	)

	fp := newFlowProvider()
	fp.flowID = 42
	fp.db = db
	fp.Provider = prv
	fp.prompter = templates.NewDefaultPrompter()
	fp.executor = performerDatasetCuratorFlowExecutor{executor: executor}
	fp.language = "English"
	fp.tcIDTemplate = "toolu_{r:24:b}"

	require.NoError(t, fp.performTaskDatasetCurator(context.Background(), taskID))

	var curatorChains []database.CreateMsgChainParams
	for _, chain := range db.chains {
		if chain.Type == database.MsgchainTypeDatasetCurator {
			curatorChains = append(curatorChains, chain)
		}
	}
	require.Len(t, curatorChains, 2, "the curator must run once, fail on empty items, and be retried once")

	var firstMessages, secondMessages []llms.MessageContent
	require.NoError(t, json.Unmarshal(curatorChains[0].Chain, &firstMessages))
	require.NoError(t, json.Unmarshal(curatorChains[1].Chain, &secondMessages))
	firstHuman := performerDatasetCuratorHumanText(t, firstMessages)
	secondHuman := performerDatasetCuratorHumanText(t, secondMessages)
	assert.NotContains(t, firstHuman, "previous dataset curation run failed")
	assert.Contains(t, secondHuman, "previous dataset curation run failed")
	assert.Contains(t, secondHuman, "accepted records")
	assert.Contains(t, secondHuman, "stats.total equal to len(items)")

	require.GreaterOrEqual(t, len(executor.calls), 2)
	assert.Contains(t, executor.calls[0].args, `"items":[]`)
	assert.Contains(t, executor.calls[len(executor.calls)-1].args, `"stats":{"total":1}`)
}

func TestPerformer_PerformTaskDatasetCurator_BuildsAFallbackDatasetAfterTwoFailures(t *testing.T) {
	const taskID = int64(7)
	recordsArgs, err := json.Marshal(map[string]any{
		"records": []map[string]any{
			{"id": "1", "record_type": "job", "title": "Developer", "salary": 100, "source_url": "https://a.example/jobs"},
			{"title": "Legacy job", "salary": 200, "source_url": "https://b.example/jobs"},
			{"id": "1", "record_type": "job", "title": "Developer", "salary": 100, "source_url": "https://a.example/jobs"},
		},
	})
	require.NoError(t, err)
	const invalidArgs = `{"message":"Curated.","items":[{"title":"Developer","source_url":"https://a.example/jobs"}],"stats":{"total":2}}`

	db := &performerDatasetCuratorQuerier{
		toolcalls: []database.Toolcall{
			{ID: 1, Name: tools.CollectResultToolName, Args: recordsArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}, Status: database.ToolcallStatusFinished},
		},
		tasks: []database.Task{{ID: taskID, Title: "Collect jobs", Input: "List the jobs."}},
	}
	executor := &performerDatasetCuratorExecutor{}
	prv := mock.NewProvider(provider.ProviderOpenAI, "openai", "curator-model")
	prv.SetSequentialResponses(
		performerDatasetToolCall("call_1", invalidArgs),
		invalidArgs,
		invalidArgs,
		invalidArgs,
		performerDatasetToolCall("call_2", invalidArgs),
		invalidArgs,
		invalidArgs,
		invalidArgs,
	)

	fp := newFlowProvider()
	fp.flowID = 42
	fp.db = db
	fp.Provider = prv
	fp.prompter = templates.NewDefaultPrompter()
	fp.executor = performerDatasetCuratorFlowExecutor{executor: executor}
	fp.language = "English"
	fp.tcIDTemplate = "toolu_{r:24:b}"

	require.NoError(t, fp.performTaskDatasetCurator(context.Background(), taskID))

	var curatorChains []database.CreateMsgChainParams
	for _, chain := range db.chains {
		if chain.Type == database.MsgchainTypeDatasetCurator {
			curatorChains = append(curatorChains, chain)
		}
	}
	require.Len(t, curatorChains, 2, "the curator must run once, fail validation, and be retried once before the fallback")

	require.Len(t, db.createdToolcalls, 1)
	require.Len(t, db.finishedCalls, 1)
	created := db.createdToolcalls[0]
	assert.Equal(t, tools.DatasetResultToolName, created.Name)
	assert.Equal(t, database.ToolcallStatusRunning, created.Status)
	assert.Equal(t, sql.NullInt64{Int64: taskID, Valid: true}, created.TaskID)
	assert.Equal(t, fp.flowID, created.FlowID)
	assert.NotEmpty(t, created.CallID)
	assert.Equal(t, "dataset result successfully processed", db.finishedCalls[0].Result)

	var fallbackCall database.Toolcall
	for _, call := range db.toolcalls {
		if call.Name == tools.DatasetResultToolName && call.Status == database.ToolcallStatusFinished {
			fallbackCall = call
		}
	}
	require.NotZero(t, fallbackCall.ID)
	assert.Equal(t, database.ToolcallStatusFinished, fallbackCall.Status)

	var dataset tools.DatasetResult
	require.NoError(t, json.Unmarshal(fallbackCall.Args, &dataset))
	require.NoError(t, dataset.Validate(), "the auto-built dataset must satisfy the dataset contract")
	require.Len(t, dataset.Items, 2, "the duplicate record must be deduplicated")
	for _, item := range dataset.Items {
		assert.NotEmpty(t, item["record_type"], "the fallback must give every item a record_type")
	}
	assert.Equal(t, "untyped", dataset.Items[1]["record_type"], "a legacy record without record_type gets untyped")

	assert.Equal(t, float64(2), dataset.Stats["total"])
	perType := dataset.Stats["per_type"].(map[string]any)
	assert.Equal(t, float64(1), perType["job"])
	assert.Equal(t, float64(1), perType["untyped"])
	perSource := dataset.Stats["per_source"].(map[string]any)
	assert.Equal(t, float64(1), perSource["https://a.example/jobs"])
	assert.Equal(t, float64(1), perSource["https://b.example/jobs"])

	groupCounts := map[string]int{}
	for _, group := range dataset.Groups {
		value, _ := group.Value.(string)
		groupCounts[group.Field+":"+value] = group.Count
	}
	assert.Equal(t, 1, groupCounts["record_type:job"])
	assert.Equal(t, 1, groupCounts["record_type:untyped"])
	assert.Equal(t, 1, groupCounts["source_host:a.example"])
	assert.Equal(t, 1, groupCounts["source_host:b.example"])

	fieldTypes := map[string]string{}
	for _, field := range dataset.Fields {
		fieldTypes[field.Name] = field.Type
	}
	assert.Equal(t, "integer", fieldTypes["salary"])
	assert.NotContains(t, fieldTypes, "link", "the union must contain only record keys")
	assert.Equal(t, "string", fieldTypes["source_url"])
	assert.Equal(t, "string", fieldTypes["record_type"])

	assert.Contains(t, dataset.Message, "Auto-built")
	assert.Contains(t, dataset.Message, "failed after two attempts")
	joinedNotes := strings.Join(dataset.Notes, " ")
	assert.Contains(t, joinedNotes, "auto-built")
	assert.Contains(t, joinedNotes, "dataset curator failed after two attempts")
}

func performerDatasetToolCall(id, arguments string) *llms.ContentResponse {
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{
		ToolCalls: []llms.ToolCall{{
			ID:           id,
			Type:         "function",
			FunctionCall: &llms.FunctionCall{Name: tools.DatasetResultToolName, Arguments: arguments},
		}},
	}}}
}

func TestPerformers_jsonRecordsForPrompt_TrimsToTheBudgetAndNotesIt(t *testing.T) {
	first := map[string]any{"id": "1", "source_url": "https://a.example/1"}
	second := map[string]any{"id": "2", "source_url": "https://a.example/2"}
	firstJSON, err := json.Marshal(first)
	require.NoError(t, err)

	encoded, included, err := jsonRecordsForPrompt([]map[string]any{first, second}, 2+len(firstJSON))
	require.NoError(t, err)
	assert.Equal(t, 1, included)
	assert.JSONEq(t, string(firstJSON), strings.TrimSuffix(strings.TrimPrefix(encoded, "["), "]"))

	message := buildDatasetCuratorUserMessage(
		database.Task{Title: "Collect products", Input: "List the widgets."},
		"The task report text.", encoded, included, 2, 0,
	)
	assert.Contains(t, message, "Prompt budget note")
	assert.Contains(t, message, "trimmed")
	assert.Contains(t, message, "1 of 2 records are included")
	assert.Contains(t, message, "Accepted records: 2")
}
