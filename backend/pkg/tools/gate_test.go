package tools

import (
	"context"
	"encoding/json"
	"testing"

	"crawlagi/pkg/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vxcontrol/langchaingo/llms"
)

func executorToolNames(tools []llms.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Function.Name)
	}

	return names
}

func executorDefinitionNames(ce *customExecutor) []string {
	names := make([]string, 0, len(ce.definitions))
	for _, definition := range ce.definitions {
		names = append(names, definition.Name)
	}

	return names
}

func TestTools_CrawlerGate_OffersOnlyCrawlUntilItSucceeds(t *testing.T) {
	const crawlResult = `{"fetched":1}`

	crawled := 0
	crawlHandler := func(context.Context, string, json.RawMessage) (string, error) {
		crawled++
		return crawlResult, nil
	}

	fte := toolsAgentFlow(t, true)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return crawlHandler, nil
	}

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCrawlerExecutor(CrawlerExecutorConfig{
		CollectResult: handler, Adviser: handler, Coder: handler,
		Installer: handler, Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)
	ce := executor.(*customExecutor)

	assert.Equal(t, []string{CrawlToolName}, executorToolNames(ce.Tools()),
		"the crawler is offered nothing but crawl until it has fetched a page")
	assert.False(t, ce.IsBarrierFunction(CollectResultToolName), "a run cannot end before the first page")
	assert.Empty(t, ce.GetBarrierToolNames())

	args, err := json.Marshal(CrawlAction{SeedURLs: []string{"http://example.test/"}})
	require.NoError(t, err)
	ce.mlp, ce.tclp = &executorMsgLog{}, &executorToolCallLog{}

	result, err := ce.Execute(t.Context(), 1, "call-1", CrawlToolName, CrawlToolName, "", args)
	require.NoError(t, err)
	assert.Equal(t, crawlResult, result)
	assert.Equal(t, 1, crawled)
	assert.True(t, ce.IsBarrierFunction(CollectResultToolName), "collect_result ends the run once the gate is open")
	assert.Contains(t, ce.GetBarrierToolNames(), CollectResultToolName)

	got := executorToolNames(ce.Tools())
	assert.Equal(t, executorDefinitionNames(ce), got, "a successful crawl opens the whole toolset")
	assert.Subset(t, got, []string{
		CollectResultToolName, FileToolName, TerminalToolName, SearchToolName, MemoristToolName,
		AdviceToolName, CoderToolName, MaintenanceToolName,
		StoreGuideToolName, SearchGuideToolName, GraphitiSearchToolName, WebSearchToolName,
	})
}

func TestTools_CrawlerGate_RefusesAGatedToolWhileClosed(t *testing.T) {
	memoristCalls := 0
	memorist := func(context.Context, string, json.RawMessage) (string, error) {
		memoristCalls++
		return "memorist answer", nil
	}

	fte := toolsAgentFlow(t, false)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) { return "crawled", nil }, nil
	}

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCrawlerExecutor(CrawlerExecutorConfig{
		CollectResult: handler, Adviser: handler, Coder: handler,
		Installer: handler, Memorist: memorist, Searcher: handler,
	})
	require.NoError(t, err)
	ce := executor.(*customExecutor)
	ce.mlp, ce.tclp = &executorMsgLog{}, &executorToolCallLog{}

	result, err := ce.Execute(t.Context(), 1, "call-1", MemoristToolName, MemoristToolName, "", json.RawMessage(`{}`))

	require.NoError(t, err, "the model has to read the gate as guidance, not as a crash")
	assert.Equal(t, GateClosedMessage, result)
	assert.Zero(t, memoristCalls, "a gated tool must not reach its handler")
	assert.NotContains(t, executorToolNames(ce.Tools()), MemoristToolName)
}

func TestTools_OtherExecutors_AreNotGated(t *testing.T) {
	fte := toolsAgentFlow(t, false)

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCoderExecutor(CoderExecutorConfig{
		CodeResult: handler, Adviser: handler, Installer: handler,
		Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)
	ce := executor.(*customExecutor)

	assert.Nil(t, ce.gated, "only the crawler is phased")
	assert.Equal(t, executorDefinitionNames(ce), executorToolNames(ce.Tools()),
		"the coder is offered its full set on the first turn")
	assert.NotEmpty(t, ce.Tools())
}
