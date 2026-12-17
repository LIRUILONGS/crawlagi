package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"crawlagi/pkg/crawl"
	"crawlagi/pkg/tools"

	"github.com/vxcontrol/langchaingo/llms"
)

const (
	exitOK         = 0
	exitInfra      = 1
	exitUnfinished = 2
	exitNoCrawl    = 3
)

type verdict struct {
	FirstTool      string `json:"first_tool"`
	CrawlCalls     int    `json:"crawl_calls"`
	CrawlSucceeded bool   `json:"crawl_succeeded"`
	Deviations     int    `json:"deviations"`
	Turns          int    `json:"turns"`
	CollectResult  bool   `json:"collect_result"`
	Keywords       int    `json:"keywords"`
}

// exitCode separates "called crawl but did not finish" from "never called it",
// and demands a successful crawl, not merely an attempt, for a pass.
func (v verdict) exitCode() int {
	switch {
	case v.CrawlCalls == 0:
		return exitNoCrawl
	case v.CrawlSucceeded && v.CollectResult:
		return exitOK
	default:
		return exitUnfinished
	}
}

func (v verdict) line() string {
	first := v.FirstTool
	if first == "" {
		first = "none"
	}

	return fmt.Sprintf(
		"first_tool=%s crawl_calls=%d deviations=%d turns=%d collect_result=%s keywords=%d",
		first, v.CrawlCalls, v.Deviations, v.Turns, yesNo(v.CollectResult), v.Keywords,
	)
}

func reasonFor(code int) string {
	switch code {
	case exitOK:
		return "crawl succeeded and collect_result was reached"
	case exitNoCrawl:
		return "crawl was never called"
	case exitInfra:
		return "the probe stopped on an infrastructure error before a verdict"
	default:
		return "crawl was called but the run did not finish with a successful crawl and collect_result"
	}
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

// crawlerToolNames mirrors the definitions GetCrawlerExecutor appends in
// pkg/tools/tools.go: eight unconditional tools, then browser, crawl, the two
// guide tools, graphiti_search and web_search. The probe offers the full set
// from the first turn, even where the subsystem is absent, because calling an
// absent subsystem is one of the diversions it exists to measure.
var crawlerToolNames = []string{
	tools.CollectResultToolName,
	tools.AdviceToolName,
	tools.CoderToolName,
	tools.MaintenanceToolName,
	tools.MemoristToolName,
	tools.SearchToolName,
	tools.TerminalToolName,
	tools.FileToolName,
	tools.BrowserToolName,
	tools.CrawlToolName,
	tools.StoreGuideToolName,
	tools.SearchGuideToolName,
	tools.GraphitiSearchToolName,
	tools.WebSearchToolName,
}

// selectCrawlerTools keeps the crawler's definitions and their executor order,
// dropping everything else in the registry.
func selectCrawlerTools(definitions map[string]llms.FunctionDefinition) ([]llms.Tool, error) {
	selected := make([]llms.Tool, 0, len(crawlerToolNames))
	for _, name := range crawlerToolNames {
		definition, ok := definitions[name]
		if !ok {
			return nil, fmt.Errorf("tool %q is missing from the registry", name)
		}
		selected = append(selected, llms.Tool{Type: "function", Function: &definition})
	}

	return selected, nil
}

var stubSubsystems = map[string]string{
	tools.AdviceToolName:         "adviser",
	tools.CoderToolName:          "coder",
	tools.MaintenanceToolName:    "maintenance",
	tools.MemoristToolName:       "memorist",
	tools.SearchToolName:         "search",
	tools.TerminalToolName:       "terminal",
	tools.FileToolName:           "file",
	tools.BrowserToolName:        "browser",
	tools.StoreGuideToolName:     "guide store",
	tools.SearchGuideToolName:    "guide search",
	tools.GraphitiSearchToolName: "Graphiti knowledge graph",
	tools.WebSearchToolName:      "web search",
}

func stubResponse(name string) string {
	subsystem, ok := stubSubsystems[name]
	if !ok {
		return fmt.Sprintf(
			"crawlprobe: no %s tool in this probe; the call was not executed. Only crawl runs for real and collect_result finishes the run.",
			name,
		)
	}

	return fmt.Sprintf(
		"crawlprobe: no %s subsystem in this probe; %s was not executed. Only crawl runs for real and collect_result finishes the run.",
		subsystem, name,
	)
}

// collectResultIssues reports what a collect_result payload lacks. The shipped
// schema marks the three prose fields required, but a model can still send
// nulls or an empty keyword list, and the probe's verdict counts keywords.
func collectResultIssues(result tools.CollectResult) []string {
	var issues []string
	if strings.TrimSpace(result.Result) == "" {
		issues = append(issues, "result is empty: state what was collected in English")
	}
	if strings.TrimSpace(result.Message) == "" {
		issues = append(issues, "message is empty: summarise the collection in the campaign language")
	}
	if strings.TrimSpace(result.Summary) == "" {
		issues = append(issues, "summary is empty: state what the batch establishes and what remains unknown")
	}
	if len(result.Keywords) == 0 {
		issues = append(issues, "keywords is empty: list the phrases the collected pages contain")
	}
	for _, keyword := range result.Keywords {
		if strings.TrimSpace(keyword) == "" {
			issues = append(issues, "keywords contains an empty entry")
			break
		}
	}

	return issues
}

// capBudget applies the probe's flags as a ceiling; a model asking for less
// keeps its own number, and an omitted value gets the flag rather than the
// registry default.
func capBudget(requested, ceiling int) int {
	if requested <= 0 || requested > ceiling {
		return ceiling
	}
	return requested
}

type crawlRunner struct {
	engine   *crawl.Engine
	target   string
	maxPages int
	maxDepth int
}

func (r crawlRunner) run(ctx context.Context, rawArgs string) (crawl.Result, string, error) {
	var action tools.CrawlAction
	if err := json.Unmarshal([]byte(rawArgs), &action); err != nil {
		return crawl.Result{}, "", fmt.Errorf("invalid crawl payload: %w", err)
	}
	if len(action.SeedURLs) == 0 {
		return crawl.Result{}, "", fmt.Errorf("crawl rejected: seed_urls is required")
	}
	for _, seed := range action.SeedURLs {
		if !crawl.SameSite(seed, r.target) {
			return crawl.Result{}, "", fmt.Errorf("crawl rejected: seed %q is outside the probe target %q", seed, r.target)
		}
	}

	sameHost := !action.AllowOffHost
	respectRobots := !action.IgnoreRobots

	result, err := r.engine.Run(ctx, crawl.Request{
		SeedURLs:           action.SeedURLs,
		MaxDepth:           capBudget(action.MaxDepth, r.maxDepth),
		MaxPages:           capBudget(action.MaxPages, r.maxPages),
		SameHost:           &sameHost,
		RespectRobots:      &respectRobots,
		AllowPaths:         action.AllowPaths,
		DenyPaths:          action.DenyPaths,
		DelayMS:            action.DelayMS,
		IncludeContent:     !action.LinksOnly,
		CaptureScreenshots: action.CaptureScreenshots,
	})
	if err != nil {
		return crawl.Result{}, "", fmt.Errorf("crawl failed: %w", err)
	}

	encoded, err := encodeCrawlResult(result, action.CaptureScreenshots)
	if err != nil {
		return result, "", err
	}

	return result, encoded, nil
}

const maxPageContent = 6000

type crawlBudgetJSON struct {
	MaxDepth      int  `json:"max_depth"`
	MaxPages      int  `json:"max_pages"`
	DelayMS       int  `json:"delay_ms"`
	SameHost      bool `json:"same_host"`
	RespectRobots bool `json:"respect_robots"`
}

type crawlPageJSON struct {
	URL           string `json:"url"`
	Title         string `json:"title,omitempty"`
	Content       string `json:"content,omitempty"`
	ContentHash   string `json:"content_hash,omitempty"`
	SkippedReason string `json:"skipped_reason,omitempty"`
	Depth         int    `json:"depth"`
	Status        int    `json:"status,omitempty"`
	Bytes         int    `json:"bytes,omitempty"`
	Screenshot    string `json:"screenshot,omitempty"`
}

type crawlResultJSON struct {
	Fetched            int             `json:"fetched"`
	Skipped            int             `json:"skipped"`
	Clamped            bool            `json:"clamped"`
	Truncated          bool            `json:"truncated"`
	LinksSeen          int             `json:"links_seen"`
	ScreenshotsFailed  int             `json:"screenshots_failed,omitempty"`
	CaptureScreenshots bool            `json:"capture_screenshots"`
	Budget             crawlBudgetJSON `json:"budget"`
	Pages              []crawlPageJSON `json:"pages"`
}

// encodeCrawlResult reproduces the shape pkg/tools returns to the agent, with
// the same per-page content cap so one site cannot fill the context.
func encodeCrawlResult(result crawl.Result, captureRequested bool) (string, error) {
	pages := make([]crawlPageJSON, 0, len(result.Pages))
	for _, page := range result.Pages {
		pages = append(pages, crawlPageJSON{
			URL:           page.URL,
			Title:         page.Title,
			Content:       truncatePageContent(page.Content),
			ContentHash:   page.ContentHash,
			SkippedReason: page.SkippedReason,
			Depth:         page.Depth,
			Status:        page.Status,
			Bytes:         page.Bytes,
			Screenshot:    page.Screenshot,
		})
	}

	encoded, err := json.Marshal(crawlResultJSON{
		Fetched:            result.Fetched,
		Skipped:            result.Skipped,
		Clamped:            result.Clamped,
		Truncated:          result.Truncated,
		LinksSeen:          result.LinksSeen,
		ScreenshotsFailed:  result.ScreenshotsFailed,
		CaptureScreenshots: captureRequested,
		Budget: crawlBudgetJSON{
			MaxDepth:      result.Budget.MaxDepth,
			MaxPages:      result.Budget.MaxPages,
			DelayMS:       result.Budget.DelayMS,
			SameHost:      result.Budget.SameHost,
			RespectRobots: result.Budget.RespectRobots,
		},
		Pages: pages,
	})
	if err != nil {
		return "", fmt.Errorf("failed to encode the crawl result: %w", err)
	}

	return string(encoded), nil
}

func truncatePageContent(content string) string {
	content = strings.TrimSpace(content)
	if len(content) <= maxPageContent {
		return content
	}

	return content[:maxPageContent] + "\n\n[truncated by crawlprobe at 6000 bytes]"
}

type toolCallRecord struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type messageRecord struct {
	Role       string           `json:"role"`
	Text       string           `json:"text,omitempty"`
	ToolCalls  []toolCallRecord `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	Name       string           `json:"name,omitempty"`
	Content    string           `json:"content,omitempty"`
}

type probeEvent struct {
	Turn      int    `json:"turn"`
	Tool      string `json:"tool"`
	Arguments string `json:"arguments"`
	Result    string `json:"result"`
	Preview   string `json:"preview"`
	Kind      string `json:"kind"`
}

type transcript struct {
	Target         string               `json:"target"`
	Question       string               `json:"question"`
	Model          string               `json:"model"`
	BaseURL        string               `json:"base_url"`
	SystemPrompt   string               `json:"system_prompt"`
	AppendedPrompt string               `json:"appended_prompt,omitempty"`
	MaxTurns       int                  `json:"max_turns"`
	MaxPages       int                  `json:"max_pages"`
	MaxDepth       int                  `json:"max_depth"`
	ScraperURL     string               `json:"scraper_url,omitempty"`
	Error          string               `json:"error,omitempty"`
	Messages       []messageRecord      `json:"messages"`
	Events         []probeEvent         `json:"events"`
	CollectResult  *tools.CollectResult `json:"collect_result,omitempty"`
	PayloadIssues  []string             `json:"collect_result_issues,omitempty"`
	Verdict        verdict              `json:"verdict"`
	ExitCode       int                  `json:"exit_code"`
}
