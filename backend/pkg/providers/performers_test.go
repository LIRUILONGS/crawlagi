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
	"crawlagi/pkg/templates"
	"crawlagi/pkg/tools"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vxcontrol/langchaingo/llms"
)

type performerDatasetCuratorQuerier struct {
	performerChainQuerier

	toolcalls []database.Toolcall
	tasks     []database.Task
	chains    []database.CreateMsgChainParams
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

type performerDatasetCuratorFlowExecutor struct {
	tools.FlowToolsExecutor
	executor tools.ContextToolsExecutor
}

func (f performerDatasetCuratorFlowExecutor) GetDatasetCuratorExecutor(tools.DatasetCuratorExecutorConfig) (tools.ContextToolsExecutor, error) {
	return f.executor, nil
}

type performerDatasetCuratorCall struct {
	name string
	args string
}

type performerDatasetCuratorExecutor struct {
	tools.ContextToolsExecutor
	calls []performerDatasetCuratorCall
}

func (e *performerDatasetCuratorExecutor) Tools() []llms.Tool {
	return []llms.Tool{{
		Type:     "function",
		Function: &llms.FunctionDefinition{Name: tools.DatasetResultToolName},
	}}
}

func (e *performerDatasetCuratorExecutor) Execute(
	_ context.Context, _ int64, _, name, _, _ string, args json.RawMessage,
) (string, error) {
	e.calls = append(e.calls, performerDatasetCuratorCall{name: name, args: string(args)})

	return "ok", nil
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

	db := &performerDatasetCuratorQuerier{toolcalls: []database.Toolcall{
		{ID: 1, Name: tools.CollectResultToolName, Args: withoutRecords, TaskID: sql.NullInt64{Int64: taskID, Valid: true}},
		{ID: 2, Name: tools.CollectResultToolName, Args: otherTaskRecords, TaskID: sql.NullInt64{Int64: taskID + 1, Valid: true}},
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
			{ID: 1, Name: tools.CollectResultToolName, Args: recordsArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}},
			{ID: 2, Name: tools.CollectResultToolName, Args: otherTaskRecords, TaskID: sql.NullInt64{Int64: taskID + 1, Valid: true}},
			{ID: 3, Name: tools.ReportResultToolName, Args: reportArgs, TaskID: sql.NullInt64{Int64: taskID, Valid: true}},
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
			FunctionCall: &llms.FunctionCall{Name: tools.DatasetResultToolName, Arguments: `{"message":"Curated the two rows."}`},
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
	assert.Equal(t, `{"message":"Curated the two rows."}`, executor.calls[0].args)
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
		"The task report text.", encoded, included, 2,
	)
	assert.Contains(t, message, "Prompt budget note")
	assert.Contains(t, message, "trimmed")
	assert.Contains(t, message, "1 of 2 records are included")
}
