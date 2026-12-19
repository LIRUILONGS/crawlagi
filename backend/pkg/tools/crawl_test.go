package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"crawlagi/pkg/config"
	"crawlagi/pkg/crawl"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vxcontrol/langchaingo/llms"
)

func TestCrawlAction_CaptureScreenshots_DefaultsOff(t *testing.T) {
	var off CrawlAction
	if err := json.Unmarshal([]byte(`{"seed_urls":["https://site.example/"]}`), &off); err != nil {
		t.Fatalf("unmarshal an action without the field: %v", err)
	}
	if off.CaptureScreenshots {
		t.Error("CaptureScreenshots = true for an omitted field, want the default false")
	}

	var on CrawlAction
	if err := json.Unmarshal([]byte(`{"seed_urls":["https://site.example/"],"capture_screenshots":true}`), &on); err != nil {
		t.Fatalf("unmarshal an action with the field: %v", err)
	}
	if !on.CaptureScreenshots {
		t.Error("CaptureScreenshots = false for capture_screenshots:true, want true")
	}
}

func TestCrawl_MarshalCrawlResult_CapsPageContentAt16000Bytes(t *testing.T) {
	const marker = "\n\n[truncated at 16000 bytes: work from this text and the title; re-crawling the same URL returns the same truncation]"

	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "under the cap", content: "short page", want: "short page"},
		{name: "exactly the cap", content: strings.Repeat("a", 16000), want: strings.Repeat("a", 16000)},
		{
			name:    "over the cap",
			content: strings.Repeat("b", 16001),
			want:    strings.Repeat("b", 16000) + marker,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := marshalCrawlResult(crawl.Result{
				Pages: []crawl.Page{{URL: "https://example.com/page", Status: 200, Content: tt.content}},
			}, false)
			require.NoError(t, err)

			var out crawlToolResult
			require.NoError(t, json.Unmarshal([]byte(encoded), &out))
			require.Len(t, out.Pages, 1)
			assert.Equal(t, tt.want, out.Pages[0].Content)
		})
	}
}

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

// The crawler is a normal agent: it gets its whole toolset, collect_result
// included, on the first turn. Anything that filters the offer per phase would
// break this.
func TestCrawl_Executor_OffersTheWholeToolsetBeforeTheFirstCrawl(t *testing.T) {
	fte := toolsAgentFlow(t, true)
	fte.crawlHandlerFactory = func(*config.Config) (ExecutorHandler, error) {
		return func(context.Context, string, json.RawMessage) (string, error) {
			return `{"fetched":1}`, nil
		}, nil
	}

	handler := func(context.Context, string, json.RawMessage) (string, error) { return "", nil }
	executor, err := fte.GetCrawlerExecutor(CrawlerExecutorConfig{
		CollectResult: handler, Adviser: handler, Coder: handler,
		Installer: handler, Memorist: handler, Searcher: handler,
	})
	require.NoError(t, err)
	ce := executor.(*customExecutor)

	offered := executorToolNames(ce.Tools())
	assert.Equal(t, executorDefinitionNames(ce), offered,
		"the crawler is offered its whole toolset from the first turn, not a phased subset")
	assert.Contains(t, offered, MemoristToolName)
	assert.Contains(t, offered, CollectResultToolName)
	assert.Contains(t, offered, BrowserToolName)
	assert.Contains(t, offered, CrawlToolName)

	assert.True(t, ce.IsBarrierFunction(CollectResultToolName), "collect_result can end the run from the first turn")
	assert.True(t, ce.IsFunctionExists(MemoristToolName))
	assert.Contains(t, ce.GetBarrierToolNames(), CollectResultToolName)
}
