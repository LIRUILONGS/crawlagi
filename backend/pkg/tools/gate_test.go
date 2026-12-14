package tools

import (
	"context"
	"encoding/json"
	"errors"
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

// newGateCrawler builds a crawler whose crawl handler answers as the test scripts,
// and wires the two log providers Execute writes through.
func newGateCrawler(t *testing.T, fte *flowToolsExecutor, collect ExecutorHandler) *customExecutor {
	t.Helper()

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCrawlerExecutor(CrawlerExecutorConfig{
		CollectResult: collect, Adviser: handler, Coder: handler,
		Installer: handler, Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)

	ce := executor.(*customExecutor)
	ce.mlp, ce.tclp = &executorMsgLog{}, &executorToolCallLog{}

	return ce
}

func crawlArgs(t *testing.T) json.RawMessage {
	t.Helper()

	args, err := json.Marshal(CrawlAction{SeedURLs: []string{"http://example.test/"}})
	require.NoError(t, err)

	return args
}

func TestTools_CrawlerGate_AFailedCrawlLeavesTheGateClosed(t *testing.T) {
	crawlErr := errors.New("connection refused")
	crawlCalls := 0

	fte := toolsAgentFlow(t, false)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) {
			crawlCalls++
			return "", crawlErr
		}, nil
	}

	ce := newGateCrawler(t, fte, func(context.Context, string, json.RawMessage) (string, error) { return "", nil })

	result, err := ce.Execute(t.Context(), 1, "call-1", CrawlToolName, CrawlToolName, "", crawlArgs(t))

	require.Error(t, err, "the failed crawl has to surface its error")
	assert.Contains(t, err.Error(), crawlErr.Error())
	assert.Empty(t, result)
	assert.Equal(t, 1, crawlCalls, "the crawl handler was reached")

	assert.Equal(t, []string{CrawlToolName}, executorToolNames(ce.Tools()),
		"a failed crawl must not open the gate")
	assert.False(t, ce.IsFunctionExists(MemoristToolName))
	assert.False(t, ce.IsBarrierFunction(CollectResultToolName))
}

func TestTools_CrawlerGate_EachExecutorHasItsOwnGate(t *testing.T) {
	fte := toolsAgentFlow(t, false)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) { return "crawled", nil }, nil
	}

	noop := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	opened, untouched := newGateCrawler(t, fte, noop), newGateCrawler(t, fte, noop)

	require.False(t, opened.IsFunctionExists(MemoristToolName))
	require.False(t, untouched.IsFunctionExists(MemoristToolName))

	_, err := opened.Execute(t.Context(), 1, "call-1", CrawlToolName, CrawlToolName, "", crawlArgs(t))
	require.NoError(t, err)

	assert.True(t, opened.IsFunctionExists(MemoristToolName), "the executor that crawled opens its gate")
	assert.False(t, untouched.IsFunctionExists(MemoristToolName),
		"an independently built executor keeps its own gate closed")
	assert.Equal(t, []string{CrawlToolName}, executorToolNames(untouched.Tools()),
		"opening one executor must not open another")
}

func TestTools_CrawlerGate_QueryHelpersFollowTheGate(t *testing.T) {
	fte := toolsAgentFlow(t, false)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) { return "crawled", nil }, nil
	}

	ce := newGateCrawler(t, fte, func(context.Context, string, json.RawMessage) (string, error) { return "", nil })

	assert.True(t, ce.IsFunctionExists(CrawlToolName), "crawl is available before the gate opens")
	assert.False(t, ce.IsFunctionExists(MemoristToolName), "a gated tool does not exist while the gate is closed")
	assert.False(t, ce.IsBarrierFunction(CollectResultToolName), "a gated barrier is closed with the rest")

	_, err := ce.Execute(t.Context(), 1, "call-1", CrawlToolName, CrawlToolName, "", crawlArgs(t))
	require.NoError(t, err)

	assert.True(t, ce.IsFunctionExists(MemoristToolName), "the gate opens the tool to IsFunctionExists")
	assert.True(t, ce.IsBarrierFunction(CollectResultToolName), "the gate opens the barrier to IsBarrierFunction")
}

func TestTools_CrawlerGate_GatedCallReturnsTheMessageWithoutReachingTheHandler(t *testing.T) {
	fte := toolsAgentFlow(t, false)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) { return "crawled", nil }, nil
	}

	spyCalls := 0
	spy := func(context.Context, string, json.RawMessage) (string, error) {
		spyCalls++
		return "the collect handler ran", nil
	}

	ce := newGateCrawler(t, fte, spy)

	result, err := ce.Execute(t.Context(), 1, "call-1", CollectResultToolName, CollectResultToolName, "",
		json.RawMessage(`{"result":"r","message":"m","summary":"s"}`))

	require.NoError(t, err, "a closed gate is guidance the model can act on, not a crash")
	assert.Equal(t, GateClosedMessage, result, "the exact refusal text is the contract")
	assert.Equal(t, "the gate is closed: call crawl first; the rest of the toolset opens after the first successful crawl", result)
	assert.Zero(t, spyCalls, "a gated tool must never reach its handler")
}
