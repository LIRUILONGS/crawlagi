package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"crawlagi/pkg/config"
	"crawlagi/pkg/crawl"
)

// maxCrawlPageContent caps how much of one page reaches the model. A crawl that
// returned full bodies would fill the context with one site, and the crawler has no
// second reader: this cap is the ceiling, so the marker below says so.
const maxCrawlPageContent = 16000

const crawlUserAgent = "CrawlAGI/1.0 (budgeted collection; operator-configured)"

type crawlTool struct {
	engine *crawl.Engine
}

type crawlToolBudget struct {
	MaxDepth      int  `json:"max_depth"`
	MaxPages      int  `json:"max_pages"`
	DelayMS       int  `json:"delay_ms"`
	SameHost      bool `json:"same_host"`
	RespectRobots bool `json:"respect_robots"`
}

type crawlToolPage struct {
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

// crawlToolResult mirrors crawl.Result. capture_screenshots echoes the effective
// flag the engine ran with (false when the model did not opt in); a screenshot
// is only attempted when that flag is true.
type crawlToolResult struct {
	Fetched            int             `json:"fetched"`
	Skipped            int             `json:"skipped"`
	Clamped            bool            `json:"clamped"`
	Truncated          bool            `json:"truncated"`
	LinksSeen          int             `json:"links_seen"`
	CaptureScreenshots bool            `json:"capture_screenshots"`
	ScreenshotsFailed  int             `json:"screenshots_failed"`
	Budget             crawlToolBudget `json:"budget"`
	Pages              []crawlToolPage `json:"pages"`
}

func newCrawlTool(cfg *config.Config, capture func(context.Context, string) (string, error)) (*crawlTool, error) {
	base := cfg.ScraperPrivateURL
	if base == "" {
		base = cfg.ScraperPublicURL
	}
	if base == "" {
		return nil, fmt.Errorf("no scraper URL configured: set SCRAPER_PRIVATE_URL or SCRAPER_PUBLIC_URL")
	}

	fetcher, err := crawl.NewScraperFetcher(base)
	if err != nil {
		return nil, fmt.Errorf("failed to build the crawl fetcher: %w", err)
	}

	engine, err := crawl.New(crawl.Config{
		Fetcher:           fetcher,
		Robots:            crawl.NewRobotsCache(crawlUserAgent),
		UserAgent:         crawlUserAgent,
		CaptureScreenshot: capture,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to build the crawl engine: %w", err)
	}

	return &crawlTool{engine: engine}, nil
}

func (t *crawlTool) Handle(ctx context.Context, name string, args json.RawMessage) (string, error) {
	var action CrawlAction
	if err := json.Unmarshal(args, &action); err != nil {
		return "", fmt.Errorf("failed to unmarshal crawl payload: %w", err)
	}

	result, err := t.engine.Run(ctx, crawlRequestFromAction(action))
	if err != nil {
		return "", fmt.Errorf("crawl failed: %w", err)
	}

	return marshalCrawlResult(result, action.CaptureScreenshots)
}

// crawlRequestFromAction inverts the two safety flags: the tool exposes
// allow_off_host and ignore_robots so that an omitted field keeps the safe
// default, while the engine reads same_host and respect_robots as true.
func crawlRequestFromAction(action CrawlAction) crawl.Request {
	sameHost := !action.AllowOffHost
	respectRobots := !action.IgnoreRobots

	return crawl.Request{
		SeedURLs:       action.SeedURLs,
		MaxDepth:       action.MaxDepth,
		MaxPages:       action.MaxPages,
		SameHost:       &sameHost,
		RespectRobots:  &respectRobots,
		AllowPaths:     action.AllowPaths,
		DenyPaths:      action.DenyPaths,
		DelayMS:        action.DelayMS,
		IncludeContent: !action.LinksOnly,

		CaptureScreenshots: action.CaptureScreenshots,
	}
}

func marshalCrawlResult(result crawl.Result, captureScreenshots bool) (string, error) {
	pages := make([]crawlToolPage, 0, len(result.Pages))
	for _, page := range result.Pages {
		pages = append(pages, crawlToolPage{
			URL:           page.URL,
			Title:         page.Title,
			Content:       truncateContent(page.Content),
			ContentHash:   page.ContentHash,
			SkippedReason: page.SkippedReason,
			Depth:         page.Depth,
			Status:        page.Status,
			Bytes:         page.Bytes,
			Screenshot:    page.Screenshot,
		})
	}

	out := crawlToolResult{
		Fetched:            result.Fetched,
		Skipped:            result.Skipped,
		Clamped:            result.Clamped,
		Truncated:          result.Truncated,
		LinksSeen:          result.LinksSeen,
		CaptureScreenshots: captureScreenshots,
		ScreenshotsFailed:  result.ScreenshotsFailed,
		Budget: crawlToolBudget{
			MaxDepth:      result.Budget.MaxDepth,
			MaxPages:      result.Budget.MaxPages,
			DelayMS:       result.Budget.DelayMS,
			SameHost:      result.Budget.SameHost,
			RespectRobots: result.Budget.RespectRobots,
		},
		Pages: pages,
	}

	encoded, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("failed to encode the crawl result: %w", err)
	}

	return string(encoded), nil
}

func truncateContent(content string) string {
	content = strings.TrimSpace(content)
	if len(content) <= maxCrawlPageContent {
		return content
	}

	return content[:maxCrawlPageContent] + fmt.Sprintf(
		"\n\n[truncated at %d bytes: work from this text and the title; re-crawling the same URL returns the same truncation]",
		maxCrawlPageContent,
	)
}
