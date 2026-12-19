package crawl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func runCrawl(t *testing.T, engine *Engine, req Request) Result {
	t.Helper()

	result, err := engine.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return result
}

func newCaptureEngine(t *testing.T, fetcher Fetcher, capture func(context.Context, string) (string, error)) *Engine {
	t.Helper()

	clock := newFakeClock()
	engine, err := New(Config{
		Fetcher:           fetcher,
		Now:               clock.Now,
		Sleep:             clock.Sleep,
		UserAgent:         "CrawlAGI/1.0",
		CaptureScreenshot: capture,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return engine
}

func pageWith(t *testing.T, pages []Page, url, reason string) Page {
	t.Helper()

	for _, page := range pages {
		if page.URL == url && page.SkippedReason == reason {
			return page
		}
	}
	t.Fatalf("no page %q with skipped reason %q among %+v", url, reason, pages)
	return Page{}
}

func countPages(pages []Page, url, reason string) int {
	count := 0
	for _, page := range pages {
		if page.URL == url && page.SkippedReason == reason {
			count++
		}
	}
	return count
}

func TestCrawl_Run_FetchesSeedAndFollowsLinks(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/alpha", "https://site.example/beta#frag"}
	fetcher.markdown[seed] = "# Root\nbody"
	fetcher.links["https://site.example/alpha"] = nil
	fetcher.markdown["https://site.example/alpha"] = "# Alpha\n\nfirst body"
	fetcher.links["https://site.example/beta"] = nil
	fetcher.markdown["https://site.example/beta"] = "plain"

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed + "/"},
		MaxDepth:       1,
		MaxPages:       10,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	if result.Fetched != 3 {
		t.Errorf("Fetched = %d, want 3", result.Fetched)
	}
	if result.Skipped != 0 {
		t.Errorf("Skipped = %d, want 0", result.Skipped)
	}
	if result.Truncated {
		t.Error("Truncated = true, want false")
	}
	if result.LinksSeen != 2 {
		t.Errorf("LinksSeen = %d, want 2", result.LinksSeen)
	}

	root := pageWith(t, result.Pages, seed, "")
	if root.Depth != 0 {
		t.Errorf("root Depth = %d, want 0", root.Depth)
	}
	if root.Status != http.StatusOK {
		t.Errorf("root Status = %d, want 200", root.Status)
	}
	if root.Title != "Root" {
		t.Errorf("root Title = %q, want %q", root.Title, "Root")
	}
	if root.Content != "# Root\nbody" {
		t.Errorf("root Content = %q, want %q", root.Content, "# Root\nbody")
	}
	const rootHash = "sha256:641ded9a5e112181738bd038a92ef3ef724ba560aefe7e9ccfb4e5f0cb66e405"
	if root.ContentHash != rootHash {
		t.Errorf("root ContentHash = %q, want %q", root.ContentHash, rootHash)
	}
	if root.Bytes != len("# Root\nbody") {
		t.Errorf("root Bytes = %d, want %d", root.Bytes, len("# Root\nbody"))
	}

	alpha := pageWith(t, result.Pages, "https://site.example/alpha", "")
	const alphaHash = "sha256:77669fdff960bfab1a0a0d916c7b6bc53ec97b9f7e26d8a823bb69a1fac66002"
	if alpha.ContentHash != alphaHash {
		t.Errorf("alpha ContentHash = %q, want %q", alpha.ContentHash, alphaHash)
	}

	beta := pageWith(t, result.Pages, "https://site.example/beta", "")
	if beta.Title != "" {
		t.Errorf("beta Title = %q, want empty", beta.Title)
	}
}

func TestCrawl_Run_SkipsRobotsDisallowedPath(t *testing.T) {
	server := robotsServer(t, "User-agent: *\nDisallow: /private\n", http.StatusOK)
	seed := server.URL

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/private/report", "/public/report"}
	fetcher.links[server.URL+"/public/report"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs: []string{seed + "/"},
		MaxDepth: 1,
		MaxPages: 10,
		DelayMS:  500,
	})

	refused := pageWith(t, result.Pages, server.URL+"/private/report", SkipRobots)
	if refused.Status != 0 {
		t.Errorf("refused Status = %d, want 0", refused.Status)
	}
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
	if got := fetcher.linkCallCount(server.URL + "/private/report"); got != 0 {
		t.Errorf("disallowed path fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_SkipsOffHostLink(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"https://other.example/page", "/local"}
	fetcher.links["https://site.example/local"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
	})

	pageWith(t, result.Pages, "https://other.example/page", SkipOffHost)
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
	if got := fetcher.linkCallCount("https://other.example/page"); got != 0 {
		t.Errorf("off-host link fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_AllowsOffHostWhenSameHostDisabled(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"https://other.example/page"}
	fetcher.links["https://other.example/page"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		SameHost:      boolPtr(false),
		RespectRobots: boolPtr(false),
	})

	if result.Budget.SameHost {
		t.Error("Budget.SameHost = true, want the explicit false to survive")
	}
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if got := fetcher.linkCallCount("https://other.example/page"); got != 1 {
		t.Errorf("off-host link fetched %d times with same_host disabled, want 1", got)
	}
}

func TestCrawl_Run_ReportsAnOffHostRedirectAsOffHost(t *testing.T) {
	const seed = "https://a.example"
	const goURL = "https://a.example/go"
	const offHost = "https://b.example/x"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/go"}
	fetcher.markdown[seed] = "# A"
	fetcher.links[goURL] = []string{"https://a.example/hidden"}
	fetcher.markdown[goURL] = "# B body that belongs to b.example"
	fetcher.redirects[goURL] = offHost

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed + "/"},
		MaxDepth:       2,
		MaxPages:       10,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	redirected := pageWith(t, result.Pages, goURL, SkipOffHost)
	if redirected.Content != "" {
		t.Errorf("off-host redirect Content = %q, want empty", redirected.Content)
	}
	if redirected.Status != 0 {
		t.Errorf("off-host redirect Status = %d, want 0", redirected.Status)
	}
	if got := countPages(result.Pages, offHost, ""); got != 0 {
		t.Errorf("pages reported as fetched at %q = %d, want 0", offHost, got)
	}
	if result.Fetched != 1 {
		t.Errorf("Fetched = %d, want 1", result.Fetched)
	}
	if got := fetcher.linkCallCount("https://a.example/hidden"); got != 0 {
		t.Errorf("link from an off-host redirect fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_KeepsASameHostRedirect(t *testing.T) {
	const seed = "https://a.example"
	const oldURL = "https://a.example/old"
	const newURL = "https://a.example/new"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/old"}
	fetcher.markdown[seed] = "# Root"
	fetcher.links[oldURL] = nil
	fetcher.markdown[oldURL] = "# New body"
	fetcher.redirects[oldURL] = newURL

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed},
		MaxDepth:       1,
		MaxPages:       10,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	if got := countPages(result.Pages, oldURL, ""); got != 0 {
		t.Errorf("pages reported at the redirecting URL = %d, want 0", got)
	}
	moved := pageWith(t, result.Pages, newURL, "")
	if moved.Content != "# New body" {
		t.Errorf("redirected Content = %q, want %q", moved.Content, "# New body")
	}
	if got := countPages(result.Pages, newURL, ""); got != 1 {
		t.Errorf("pages reported at the final URL = %d, want 1", got)
	}
	if len(result.Pages) != 2 {
		t.Errorf("pages = %d, want 2 (the seed and one redirected page)", len(result.Pages))
	}
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
}

func TestCrawl_Run_KeepsThePageWhenResolutionFails(t *testing.T) {
	const seed = "https://a.example"
	const kept = "https://a.example/kept"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/kept"}
	fetcher.markdown[seed] = "# Root"
	fetcher.links[kept] = nil
	fetcher.markdown[kept] = "# Kept"
	fetcher.resolveErr = errors.New("resolver unavailable")

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed},
		MaxDepth:       1,
		MaxPages:       10,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	page := pageWith(t, result.Pages, kept, "")
	if page.Status != http.StatusOK {
		t.Errorf("Status = %d, want 200 when resolution fails", page.Status)
	}
	if page.Content != "# Kept" {
		t.Errorf("Content = %q, want %q", page.Content, "# Kept")
	}
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
}

func TestCrawl_Run_FetchesDuplicateURLOnce(t *testing.T) {
	const seed = "https://site.example"
	const page = "https://site.example/page"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/page", "/page?utm_source=newsletter", page + "#frag"}
	fetcher.links[page] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
	})

	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if got := fetcher.linkCallCount(page); got != 1 {
		t.Errorf("duplicate url fetched %d times, want 1", got)
	}
	if got := countPages(result.Pages, page, SkipDuplicate); got != 1 {
		t.Errorf("duplicate skip entries = %d, want 1", got)
	}
	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
}

func TestCrawl_Run_WaitsBetweenSameHostRequests(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/a", "/b"}
	fetcher.links["https://site.example/a"] = nil
	fetcher.links["https://site.example/b"] = nil

	clock := newFakeClock()
	engine := newTestEngine(t, fetcher, clock)
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
	})

	if result.Fetched != 3 {
		t.Fatalf("Fetched = %d, want 3", result.Fetched)
	}
	slept := clock.slept()
	if len(slept) != 2 {
		t.Fatalf("slept %d times, want 2 (one per later request)", len(slept))
	}
	for i, duration := range slept {
		if duration != 1000*time.Millisecond {
			t.Errorf("sleep %d = %v, want 1s", i, duration)
		}
	}
}

func TestCrawl_Run_ClampsDelayToMinimum(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/a"}
	fetcher.links["https://site.example/a"] = nil

	clock := newFakeClock()
	engine := newTestEngine(t, fetcher, clock)
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
		DelayMS:       100,
	})

	if result.Budget.DelayMS != 500 {
		t.Errorf("Budget.DelayMS = %d, want 500", result.Budget.DelayMS)
	}
	if result.Clamped {
		t.Error("Clamped = true, want false: the delay floor protects the target, it is not the runaway breaker")
	}
	slept := clock.slept()
	if len(slept) != 1 || slept[0] != 500*time.Millisecond {
		t.Errorf("slept = %v, want [500ms]", slept)
	}
}

func TestCrawl_Run_TruncatesAtMaxPages(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/p1", "/p2", "/p3", "/p4", "/p5"}
	fetcher.links["https://site.example/p1"] = nil
	fetcher.links["https://site.example/p2"] = nil
	fetcher.links["https://site.example/p3"] = nil
	fetcher.links["https://site.example/p4"] = nil
	fetcher.links["https://site.example/p5"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      3,
		RespectRobots: boolPtr(false),
		DelayMS:       500,
	})

	if result.Fetched != 3 {
		t.Errorf("Fetched = %d, want exactly 3", result.Fetched)
	}
	if !result.Truncated {
		t.Error("Truncated = false, want true while URLs remain queued")
	}

	fetched := 0
	for _, page := range result.Pages {
		if page.Status == http.StatusOK {
			fetched++
		}
	}
	if fetched != 3 {
		t.Errorf("pages with status 200 = %d, want 3", fetched)
	}
}

func TestCrawl_Run_AppliesTheRunawayBreaker(t *testing.T) {
	const seed = "https://site.example"

	tests := []struct {
		name     string
		maxDepth int
		maxPages int
	}{
		{name: "pages above the ceiling", maxDepth: 5, maxPages: 5000},
		{name: "depth above the ceiling", maxDepth: 99, maxPages: 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fetcher := newFakeFetcher()
			fetcher.links[seed] = nil

			engine := newTestEngine(t, fetcher, newFakeClock())
			result := runCrawl(t, engine, Request{
				SeedURLs:      []string{seed},
				MaxDepth:      test.maxDepth,
				MaxPages:      test.maxPages,
				RespectRobots: boolPtr(false),
				DelayMS:       100,
			})

			if !result.Clamped {
				t.Error("Clamped = false, want true when the runaway breaker lowered the request")
			}
			if result.Budget.MaxPages > 1000 {
				t.Errorf("Budget.MaxPages = %d, want at most 1000", result.Budget.MaxPages)
			}
			if result.Budget.MaxDepth > 10 {
				t.Errorf("Budget.MaxDepth = %d, want at most 10", result.Budget.MaxDepth)
			}
			if result.Budget.DelayMS != 500 {
				t.Errorf("Budget.DelayMS = %d, want 500", result.Budget.DelayMS)
			}
		})
	}
}

func TestCrawl_Run_SkipsBinaryAndDeniedPaths(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/files/report.pdf", "/logout", "/ok"}
	fetcher.links["https://site.example/ok"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
		DenyPaths:     []string{"^/logout"},
	})

	pageWith(t, result.Pages, "https://site.example/files/report.pdf", SkipBinary)
	pageWith(t, result.Pages, "https://site.example/logout", SkipDenyPath)
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if result.Skipped != 2 {
		t.Errorf("Skipped = %d, want 2", result.Skipped)
	}
	if got := fetcher.linkCallCount("https://site.example/files/report.pdf"); got != 0 {
		t.Errorf("binary url fetched %d times, want 0", got)
	}
	if got := fetcher.linkCallCount("https://site.example/logout"); got != 0 {
		t.Errorf("denied url fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_EnforcesAllowList(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/blog/a", "/news/b"}
	fetcher.links["https://site.example/blog/a"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
		AllowPaths:    []string{"^/blog/"},
	})

	pageWith(t, result.Pages, "https://site.example/news/b", SkipDenyPath)
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if got := fetcher.linkCallCount("https://site.example/news/b"); got != 0 {
		t.Errorf("path outside the allow list fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_RecordsFetchFailure(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/broken", "/ok"}
	fetcher.linksErr["https://site.example/broken"] = errors.New("boom")
	fetcher.links["https://site.example/ok"] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
	})

	failed := pageWith(t, result.Pages, "https://site.example/broken", SkipError)
	if failed.Status != 0 {
		t.Errorf("failed Status = %d, want 0", failed.Status)
	}
	if result.Fetched != 2 {
		t.Errorf("Fetched = %d, want 2", result.Fetched)
	}
	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
}

func TestCrawl_Run_SkipsMarkdownWhenContentNotRequested(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = nil
	fetcher.markdown[seed] = "# Should Not Be Read\nbody"

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      10,
		RespectRobots: boolPtr(false),
	})

	page := pageWith(t, result.Pages, seed, "")
	if page.Content != "" {
		t.Errorf("Content = %q, want empty", page.Content)
	}
	if page.ContentHash != "" {
		t.Errorf("ContentHash = %q, want empty", page.ContentHash)
	}
	if got := fetcher.markdownCallCount(seed); got != 0 {
		t.Errorf("markdown fetched %d times, want 0", got)
	}
}

func TestCrawl_Run_RejectsInvalidPathPattern(t *testing.T) {
	fetcher := newFakeFetcher()
	engine := newTestEngine(t, fetcher, newFakeClock())

	_, err := engine.Run(context.Background(), Request{
		SeedURLs:   []string{"https://site.example"},
		AllowPaths: []string{"("},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid path pattern") {
		t.Errorf("Run error = %v, want an invalid path pattern error", err)
	}
}

func TestCrawl_Run_RejectsRequestWithoutValidSeeds(t *testing.T) {
	fetcher := newFakeFetcher()
	engine := newTestEngine(t, fetcher, newFakeClock())

	_, err := engine.Run(context.Background(), Request{SeedURLs: []string{"mailto:someone@example.com"}})
	if err == nil || !strings.Contains(err.Error(), "no valid seed urls") {
		t.Errorf("Run error = %v, want a no-valid-seeds error", err)
	}
}

func TestCrawl_Run_CapsLinksPerPage(t *testing.T) {
	const seed = "https://site.example"
	const observed = maxLinksPerPage + 50

	fetcher := newFakeFetcher()
	links := make([]string, 0, observed)
	for i := 0; i < observed; i++ {
		links = append(links, fmt.Sprintf("https://site.example/p/%d", i))
	}
	fetcher.links[seed] = links

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      200,
		RespectRobots: boolPtr(false),
	})

	if result.LinksSeen != observed {
		t.Errorf("LinksSeen = %d, want %d (every observed link, not just the kept ones)", result.LinksSeen, observed)
	}
	if result.LinksTruncated != 1 {
		t.Errorf("LinksTruncated = %d, want 1", result.LinksTruncated)
	}
}

func TestCrawl_Run_IgnoresAnOversizedRobotsFile(t *testing.T) {
	body := "User-agent: *\nDisallow: /\n" + strings.Repeat("# padding beyond the read cap\n", maxRobotsBytes/24+1)
	// The client stops reading at the cap, so a write error after that point is
	// the expected outcome of a refused read rather than a test failure.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	seed := server.URL

	fetcher := newFakeFetcher()
	fetcher.links[seed] = nil

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs: []string{seed + "/"},
		MaxDepth: 1,
		MaxPages: 10,
	})

	if !result.RobotsOversized {
		t.Error("RobotsOversized = false, want true for a robots.txt over the read cap")
	}
	if result.Fetched != 1 {
		t.Errorf("Fetched = %d, want 1: an oversized robots.txt is allow-all", result.Fetched)
	}
	if got := countPages(result.Pages, seed, SkipRobots); got != 0 {
		t.Errorf("pages skipped as robots = %d, want 0", got)
	}
}

func TestCrawl_Run_TruncatesAPageBody(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = nil
	fetcher.markdown[seed] = strings.Repeat("a", maxPageMarkdownBytes+4096)

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed},
		MaxDepth:       1,
		MaxPages:       10,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	page := pageWith(t, result.Pages, seed, "")
	if len(page.Content) != maxPageMarkdownBytes {
		t.Errorf("Content length = %d, want %d", len(page.Content), maxPageMarkdownBytes)
	}
	if page.TruncatedBytes != 4096 {
		t.Errorf("TruncatedBytes = %d, want 4096", page.TruncatedBytes)
	}
	if page.Bytes != maxPageMarkdownBytes {
		t.Errorf("Bytes = %d, want %d", page.Bytes, maxPageMarkdownBytes)
	}
}

func TestCrawl_Run_StopsAtTheTotalByteBudget(t *testing.T) {
	const seed = "https://site.example"
	const children = 20

	fetcher := newFakeFetcher()
	body := strings.Repeat("b", 1<<20)
	links := make([]string, 0, children)
	for i := 0; i < children; i++ {
		link := fmt.Sprintf("https://site.example/body/%d", i)
		links = append(links, link)
		fetcher.links[link] = nil
		fetcher.markdown[link] = body
	}
	fetcher.links[seed] = links
	fetcher.markdown[seed] = body

	engine := newTestEngine(t, fetcher, newFakeClock())
	result := runCrawl(t, engine, Request{
		SeedURLs:       []string{seed},
		MaxDepth:       1,
		MaxPages:       50,
		RespectRobots:  boolPtr(false),
		IncludeContent: true,
	})

	if !result.Truncated {
		t.Error("Truncated = false, want true once the byte budget is reached")
	}
	if result.StopReason != SkipBudget {
		t.Errorf("StopReason = %q, want %q", result.StopReason, SkipBudget)
	}
	if result.Fetched >= children+1 {
		t.Errorf("Fetched = %d, want fewer than %d: the byte budget must stop the walk", result.Fetched, children+1)
	}
}

type cancelAfterFirstLinksFetcher struct {
	*fakeFetcher
	cancel context.CancelFunc
	once   sync.Once
}

func (f *cancelAfterFirstLinksFetcher) Links(ctx context.Context, url string) ([]string, error) {
	links, err := f.fakeFetcher.Links(ctx, url)
	f.once.Do(f.cancel)
	return links, err
}

func TestCrawl_Run_ReturnsWhenCancelled(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/next"}
	fetcher.links["https://site.example/next"] = nil

	ctx, cancel := context.WithCancel(context.Background())
	wrapped := &cancelAfterFirstLinksFetcher{fakeFetcher: fetcher, cancel: cancel}
	engine := newTestEngine(t, wrapped, newFakeClock())

	result, err := engine.Run(ctx, Request{
		SeedURLs:      []string{seed},
		MaxDepth:      1,
		MaxPages:      1,
		RespectRobots: boolPtr(false),
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	if got := fetcher.linkCallCount("https://site.example/next"); got != 0 {
		t.Errorf("a cancelled crawl fetched a queued page %d times, want 0", got)
	}
	if result.Fetched != 1 {
		t.Errorf("Fetched = %d, want 1", result.Fetched)
	}
}

func TestCrawl_Run_CapturesScreenshotsForKeptPages(t *testing.T) {
	const seed = "https://site.example"
	const kept = "https://site.example/a"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = []string{"/a", "https://other.example/skip"}
	fetcher.markdown[seed] = "# Root"
	fetcher.links[kept] = nil
	fetcher.markdown[kept] = "# A"

	var called []string
	engine := newCaptureEngine(t, fetcher, func(_ context.Context, rawURL string) (string, error) {
		called = append(called, rawURL)
		return fmt.Sprintf("screenshots/flow-1/page-%d.png", len(called)), nil
	})

	result := runCrawl(t, engine, Request{
		SeedURLs:           []string{seed},
		MaxDepth:           1,
		MaxPages:           10,
		RespectRobots:      boolPtr(false),
		IncludeContent:     true,
		CaptureScreenshots: true,
	})

	if len(called) != 2 {
		t.Fatalf("CaptureScreenshot calls = %d (%v), want 2 (one per kept page)", len(called), called)
	}
	if result.ScreenshotsFailed != 0 {
		t.Errorf("ScreenshotsFailed = %d, want 0", result.ScreenshotsFailed)
	}
	for _, url := range []string{seed, kept} {
		if got := pageWith(t, result.Pages, url, "").Screenshot; got == "" {
			t.Errorf("kept page %q Screenshot = empty, want a path", url)
		}
	}
	if got := pageWith(t, result.Pages, "https://other.example/skip", SkipOffHost).Screenshot; got != "" {
		t.Errorf("skipped page Screenshot = %q, want empty", got)
	}
}

func TestCrawl_Run_StopsAtTheScreenshotCap(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	links := make([]string, 0, 7)
	for i := 1; i <= 6; i++ {
		link := fmt.Sprintf("https://site.example/p%d", i)
		links = append(links, link)
		fetcher.links[link] = nil
	}
	fetcher.links[seed] = links

	var called []string
	engine := newCaptureEngine(t, fetcher, func(_ context.Context, rawURL string) (string, error) {
		called = append(called, rawURL)
		return "screenshots/flow-1/page.png", nil
	})

	result := runCrawl(t, engine, Request{
		SeedURLs:           []string{seed},
		MaxDepth:           1,
		MaxPages:           10,
		RespectRobots:      boolPtr(false),
		CaptureScreenshots: true,
	})

	if result.Fetched != 7 {
		t.Fatalf("Fetched = %d, want 7 kept pages", result.Fetched)
	}
	if len(called) != maxScreenshotsPerCall {
		t.Errorf("CaptureScreenshot calls = %d, want %d (the hard cap)", len(called), maxScreenshotsPerCall)
	}
	if result.ScreenshotsFailed != 0 {
		t.Errorf("ScreenshotsFailed = %d, want 0: the cap is not a failure", result.ScreenshotsFailed)
	}
	for i := 5; i <= 6; i++ {
		url := fmt.Sprintf("https://site.example/p%d", i)
		if got := pageWith(t, result.Pages, url, "").Screenshot; got != "" {
			t.Errorf("page beyond the cap %q Screenshot = %q, want empty", url, got)
		}
	}
	if got := pageWith(t, result.Pages, seed, "").Screenshot; got == "" {
		t.Errorf("page within the cap %q Screenshot = empty, want a path", seed)
	}
}

func TestCrawl_Run_ScreenshotFailureDoesNotFailTheCrawl(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = nil
	fetcher.markdown[seed] = "# Root"

	engine := newCaptureEngine(t, fetcher, func(_ context.Context, _ string) (string, error) {
		return "", errors.New("scraper is down")
	})

	result := runCrawl(t, engine, Request{
		SeedURLs:           []string{seed},
		MaxDepth:           1,
		MaxPages:           10,
		RespectRobots:      boolPtr(false),
		IncludeContent:     true,
		CaptureScreenshots: true,
	})

	page := pageWith(t, result.Pages, seed, "")
	if page.Status != http.StatusOK {
		t.Errorf("Status = %d, want 200: a failed screenshot must not unkeep the page", page.Status)
	}
	if page.Screenshot != "" {
		t.Errorf("Screenshot = %q, want empty on a hook error", page.Screenshot)
	}
	if result.Fetched != 1 {
		t.Errorf("Fetched = %d, want 1", result.Fetched)
	}
	if result.ScreenshotsFailed != 1 {
		t.Errorf("ScreenshotsFailed = %d, want 1", result.ScreenshotsFailed)
	}
}

func TestCrawl_Run_EmptyScreenshotPathCountsAsAFailure(t *testing.T) {
	const seed = "https://site.example"

	fetcher := newFakeFetcher()
	fetcher.links[seed] = nil
	fetcher.markdown[seed] = "# Root"

	engine := newCaptureEngine(t, fetcher, func(_ context.Context, _ string) (string, error) {
		return "", nil
	})

	result := runCrawl(t, engine, Request{
		SeedURLs:           []string{seed},
		MaxDepth:           1,
		MaxPages:           10,
		RespectRobots:      boolPtr(false),
		IncludeContent:     true,
		CaptureScreenshots: true,
	})

	page := pageWith(t, result.Pages, seed, "")
	if page.Screenshot != "" {
		t.Errorf("Screenshot = %q, want empty for a hook that stored nothing", page.Screenshot)
	}
	if result.ScreenshotsFailed != 1 {
		t.Errorf("ScreenshotsFailed = %d, want 1: an empty path is not a stored screenshot", result.ScreenshotsFailed)
	}
}
