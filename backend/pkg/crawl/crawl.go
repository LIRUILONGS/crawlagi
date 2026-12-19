// Package crawl walks a site inside a fixed budget: a breadth-first frontier
// over canonical URLs, robots.txt refusal, a per-host delay and a page ceiling.
package crawl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Reasons a queued URL can be left unfetched. They travel back to the agent in
// Page.SkippedReason.
const (
	SkipRobots    = "robots"
	SkipOffHost   = "off-host"
	SkipBinary    = "binary"
	SkipDenyPath  = "deny-path"
	SkipBudget    = "budget"
	SkipDuplicate = "duplicate"
	SkipError     = "error"
)

const (
	// maxLinksPerPage caps the links kept from one page. A hostile page can list
	// hundreds of thousands of anchors and flood the frontier, while any real
	// navigation fits well inside two thousand.
	maxLinksPerPage = 2000

	// maxPageMarkdownBytes caps one page's retained markdown at 1 MiB, so the
	// engine bounds its own memory even when a caller asks for full bodies.
	maxPageMarkdownBytes = 1 << 20

	// maxCrawlBytes caps the total body bytes one crawl reads at 8 MiB, so an
	// endless supply of large pages cannot stall a campaign.
	maxCrawlBytes = 8 << 20

	// maxScreenshotsPerCall caps the render calls one crawl makes. A screenshot
	// is a second render of a page it already fetched, so the count is bounded
	// here rather than left to a model asking for one per page.
	maxScreenshotsPerCall = 5
)

// Request is one crawl call. SameHost and RespectRobots are pointers so that a
// missing value means true while an explicit false survives decoding.
type Request struct {
	SeedURLs       []string
	MaxDepth       int
	MaxPages       int
	SameHost       *bool
	RespectRobots  *bool
	AllowPaths     []string
	DenyPaths      []string
	DelayMS        int
	IncludeContent bool
	// CaptureScreenshots asks the caller's hook to render each kept page. It is
	// opt-in because every screenshot is a second render of a page already read.
	CaptureScreenshots bool
}

// Page is one visited URL. Status is 200 only for a page fetched successfully;
// a skipped page carries SkippedReason and a zero status.
type Page struct {
	URL            string
	Title          string
	Content        string
	ContentHash    string
	SkippedReason  string
	Depth          int
	Status         int
	Bytes          int
	TruncatedBytes int    // body bytes dropped when the page exceeded the markdown cap
	Screenshot     string // workspace-relative path of the page's screenshot, empty when none
}

type Result struct {
	Fetched         int
	Skipped         int
	Clamped         bool
	Truncated       bool
	StopReason      string // SkipBudget when the total byte budget stopped the walk
	RobotsOversized bool   // a robots.txt exceeded the read cap and was treated as allow-all
	Budget          Budget
	Pages           []Page
	LinksSeen       int // distinct links observed, including those past the per-page cap
	LinksTruncated  int // pages whose link list was cut to maxLinksPerPage
	// ScreenshotsFailed counts hook calls that returned an error. A failed
	// screenshot leaves the page kept and its Screenshot empty.
	ScreenshotsFailed int
}

// Config carries the engine's collaborators. Now and Sleep are injectable so
// the per-host delay can be tested without waiting. CaptureScreenshot is the
// optional side channel that renders a kept page; the engine has no storage of
// its own, so a nil hook leaves every Screenshot empty.
type Config struct {
	Fetcher           Fetcher
	Robots            *RobotsCache
	UserAgent         string
	Now               func() time.Time
	Sleep             func(context.Context, time.Duration) error
	CaptureScreenshot func(ctx context.Context, rawURL string) (path string, err error)
}

type Engine struct {
	fetcher           Fetcher
	robots            *RobotsCache
	now               func() time.Time
	sleep             func(context.Context, time.Duration) error
	captureScreenshot func(context.Context, string) (string, error)
}

func New(cfg Config) (*Engine, error) {
	if cfg.Fetcher == nil {
		return nil, errors.New("crawl: a fetcher is required")
	}

	engine := &Engine{
		fetcher:           cfg.Fetcher,
		robots:            cfg.Robots,
		now:               cfg.Now,
		sleep:             cfg.Sleep,
		captureScreenshot: cfg.CaptureScreenshot,
	}
	if engine.robots == nil {
		engine.robots = NewRobotsCache(cfg.UserAgent)
	}
	if engine.now == nil {
		engine.now = time.Now
	}
	if engine.sleep == nil {
		engine.sleep = sleepContext
	}
	return engine, nil
}

func (e *Engine) Run(ctx context.Context, req Request) (Result, error) {
	budget, clamped := normalizeRequest(req)
	result := Result{Budget: budget, Clamped: clamped}

	allow, deny, err := compilePathPatterns(req.AllowPaths, req.DenyPaths)
	if err != nil {
		return Result{}, err
	}

	seeds := make([]*url.URL, 0, len(req.SeedURLs))
	for _, raw := range req.SeedURLs {
		canonical, err := Canonicalize(raw, "")
		if err != nil {
			continue
		}
		parsed, err := url.Parse(canonical)
		if err != nil {
			continue
		}
		seeds = append(seeds, parsed)
	}
	if len(seeds) == 0 {
		return Result{}, errors.New("crawl: no valid seed urls")
	}

	visitor := &visitor{
		engine:         e,
		budget:         budget,
		includeContent: req.IncludeContent,
		seeds:          seeds,
		allow:          allow,
		deny:           deny,
		lastRequest:    make(map[string]time.Time),
	}

	frontier := NewFrontier(budget.MaxDepth)
	for _, seed := range seeds {
		frontier.Push(seed.String(), 0)
	}

	seenLinks := make(map[string]struct{})
	reportedDuplicates := make(map[string]struct{})
	bytesFetched := 0
	screenshots := 0

	for result.Fetched < budget.MaxPages {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if bytesFetched >= maxCrawlBytes {
			result.Truncated = true
			result.StopReason = SkipBudget
			break
		}
		item, ok := frontier.Pop()
		if !ok {
			break
		}

		page, links, fetched, err := visitor.visit(ctx, item)
		if err != nil {
			return result, err
		}
		if fetched {
			result.Fetched++
			bytesFetched += page.Bytes
			if req.CaptureScreenshots && e.captureScreenshot != nil && screenshots < maxScreenshotsPerCall {
				screenshots++
				path, shotErr := e.captureScreenshot(ctx, page.URL)
				if shotErr != nil || strings.TrimSpace(path) == "" {
					result.ScreenshotsFailed++
				} else {
					page.Screenshot = path
				}
			}
		} else {
			result.Skipped++
		}
		result.Pages = append(result.Pages, page)

		if err := ctx.Err(); err != nil {
			return result, err
		}

		for _, link := range links {
			if _, ok := seenLinks[link]; !ok {
				seenLinks[link] = struct{}{}
				result.LinksSeen++
			}
		}
		if len(links) > maxLinksPerPage {
			links = links[:maxLinksPerPage]
			result.LinksTruncated++
		}

		for _, link := range links {
			if item.Depth+1 > budget.MaxDepth {
				continue
			}
			if frontier.Seen(link) {
				if _, reported := reportedDuplicates[link]; !reported {
					reportedDuplicates[link] = struct{}{}
					result.Pages = append(result.Pages, Page{
						URL:           link,
						Depth:         item.Depth + 1,
						SkippedReason: SkipDuplicate,
					})
					result.Skipped++
				}
				continue
			}
			frontier.Push(link, item.Depth+1)
		}
	}

	if visitor.robotsOversized {
		result.RobotsOversized = true
	}
	if bytesFetched >= maxCrawlBytes {
		result.Truncated = true
		result.StopReason = SkipBudget
	}
	if frontier.Len() > 0 {
		result.Truncated = true
	}
	return result, nil
}

type visitor struct {
	engine          *Engine
	budget          Budget
	includeContent  bool
	seeds           []*url.URL
	allow           []*regexp.Regexp
	deny            []*regexp.Regexp
	lastRequest     map[string]time.Time
	robotsOversized bool
}

func (v *visitor) visit(ctx context.Context, item Item) (Page, []string, bool, error) {
	page := Page{URL: item.URL, Depth: item.Depth}

	parsed, err := url.Parse(item.URL)
	if err != nil {
		page.SkippedReason = SkipError
		return page, nil, false, nil
	}
	if v.budget.SameHost && !v.sameHost(parsed) {
		page.SkippedReason = SkipOffHost
		return page, nil, false, nil
	}
	// Seed URLs are the operator's explicit entry points, so the path filters
	// apply only to what the walk discovers from them.
	if item.Depth > 0 {
		if reason := v.pathVerdict(parsed); reason != "" {
			page.SkippedReason = reason
			return page, nil, false, nil
		}
	}
	if isBinaryURL(parsed) {
		page.SkippedReason = SkipBinary
		return page, nil, false, nil
	}
	if v.budget.RespectRobots {
		allowed, oversized, err := v.engine.robots.AllowedOversized(ctx, item.URL)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return page, nil, false, ctxErr
			}
			page.SkippedReason = SkipError
			return page, nil, false, nil
		}
		if oversized {
			v.robotsOversized = true
		}
		if !allowed {
			page.SkippedReason = SkipRobots
			return page, nil, false, nil
		}
	}

	if err := v.wait(ctx, parsed); err != nil {
		return page, nil, false, err
	}

	links, err := v.engine.fetcher.Links(ctx, item.URL)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return page, nil, false, ctxErr
		}
		page.SkippedReason = SkipError
		return page, nil, false, nil
	}

	if !v.includeContent {
		page.Status = http.StatusOK
		resolvedPage, resolvedLinks, fetched := v.applyRedirect(ctx, page, v.canonicalLinks(item.URL, links))
		return resolvedPage, resolvedLinks, fetched, nil
	}

	content, err := v.engine.fetcher.Markdown(ctx, item.URL)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return page, nil, false, ctxErr
		}
		page.SkippedReason = SkipError
		return page, v.canonicalLinks(item.URL, links), false, nil
	}

	if len(content) > maxPageMarkdownBytes {
		page.TruncatedBytes = len(content) - maxPageMarkdownBytes
		content = content[:maxPageMarkdownBytes]
	}

	page.Status = http.StatusOK
	page.Content = content
	page.ContentHash = contentHash(content)
	page.Title = firstH1(content)
	page.Bytes = len(content)
	resolvedPage, resolvedLinks, fetched := v.applyRedirect(ctx, page, v.canonicalLinks(item.URL, links))
	return resolvedPage, resolvedLinks, fetched, nil
}

// applyRedirect applies the redirect chain the scraper followed on its own. A
// landing outside the seed's registrable domain is not the page the walk
// requested, so the page is reported off-host with its body and links dropped.
// A landing inside it renames the page to the final URL only when that URL is
// already canonical, because the frontier deduplicates by canonical URL and a
// raw final URL would otherwise become a second entry for one page. A failed
// resolution leaves the page exactly as requested: a probe must not cost the
// body the crawler already paid for.
func (v *visitor) applyRedirect(ctx context.Context, page Page, links []string) (Page, []string, bool) {
	final, err := v.engine.fetcher.Resolve(ctx, page.URL)
	if err != nil {
		return page, links, true
	}

	finalURL, err := url.Parse(final)
	if err != nil || finalURL.Host == "" {
		return page, links, true
	}
	if v.budget.SameHost && !v.sameHost(finalURL) {
		return Page{URL: page.URL, Depth: page.Depth, SkippedReason: SkipOffHost}, nil, false
	}
	if canonical, err := Canonicalize(final, ""); err == nil && canonical == final && final != page.URL {
		page.URL = final
	}
	return page, links, true
}

func (v *visitor) sameHost(parsed *url.URL) bool {
	for _, seed := range v.seeds {
		if SameSite(parsed.String(), seed.String()) {
			return true
		}
	}
	return false
}

// pathVerdict matches the path and its query, so a deny like `\?print=` catches
// print views while `^/blog/` still anchors on the path.
func (v *visitor) pathVerdict(parsed *url.URL) string {
	target := parsed.EscapedPath()
	if target == "" {
		target = "/"
	}
	if parsed.RawQuery != "" {
		target += "?" + parsed.RawQuery
	}

	for _, pattern := range v.deny {
		if pattern.MatchString(target) {
			return SkipDenyPath
		}
	}
	if len(v.allow) == 0 {
		return ""
	}
	for _, pattern := range v.allow {
		if pattern.MatchString(target) {
			return ""
		}
	}
	return SkipDenyPath
}

func (v *visitor) wait(ctx context.Context, parsed *url.URL) error {
	if v.budget.DelayMS <= 0 {
		return nil
	}

	delay := time.Duration(v.budget.DelayMS) * time.Millisecond
	host := strings.ToLower(parsed.Host)
	now := v.engine.now()
	if last, ok := v.lastRequest[host]; ok {
		if elapsed := now.Sub(last); elapsed < delay {
			if err := v.engine.sleep(ctx, delay-elapsed); err != nil {
				return err
			}
			now = v.engine.now()
		}
	}
	v.lastRequest[host] = now
	return nil
}

func (v *visitor) canonicalLinks(base string, links []string) []string {
	canonical := make([]string, 0, len(links))
	for _, link := range links {
		resolved, err := Canonicalize(link, base)
		if err != nil {
			continue
		}
		canonical = append(canonical, resolved)
	}
	return canonical
}

func normalizeRequest(req Request) (Budget, bool) {
	sameHost := true
	if req.SameHost != nil {
		sameHost = *req.SameHost
	}
	respectRobots := true
	if req.RespectRobots != nil {
		respectRobots = *req.RespectRobots
	}

	requested := Budget{MaxDepth: req.MaxDepth, MaxPages: req.MaxPages, DelayMS: req.DelayMS}
	budget := requested.Normalize()
	budget.SameHost = sameHost
	budget.RespectRobots = respectRobots

	clamped := (req.MaxDepth != 0 && req.MaxDepth != budget.MaxDepth) ||
		(req.MaxPages != 0 && req.MaxPages != budget.MaxPages)

	return budget, clamped
}

func compilePathPatterns(allow, deny []string) ([]*regexp.Regexp, []*regexp.Regexp, error) {
	compile := func(patterns []string) ([]*regexp.Regexp, error) {
		compiled := make([]*regexp.Regexp, 0, len(patterns))
		for _, pattern := range patterns {
			expression, err := regexp.Compile(pattern)
			if err != nil {
				return nil, fmt.Errorf("crawl: invalid path pattern %q: %w", pattern, err)
			}
			compiled = append(compiled, expression)
		}
		return compiled, nil
	}

	allowPatterns, err := compile(allow)
	if err != nil {
		return nil, nil, err
	}
	denyPatterns, err := compile(deny)
	if err != nil {
		return nil, nil, err
	}
	return allowPatterns, denyPatterns, nil
}

var binarySuffixes = []string{
	".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
	".zip", ".tar", ".gz", ".bz2", ".rar", ".7z",
	".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".ico",
	".mp3", ".mp4", ".avi", ".mov", ".mkv", ".wav",
	".exe", ".bin", ".dll", ".so", ".dmg", ".apk",
}

func isBinaryURL(parsed *url.URL) bool {
	path := strings.ToLower(parsed.EscapedPath())
	for _, suffix := range binarySuffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func contentHash(markdown string) string {
	sum := sha256.Sum256([]byte(markdown))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func firstH1(markdown string) string {
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
