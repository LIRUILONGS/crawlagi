package crawl

import (
	"context"
	"sync"
	"testing"
	"time"
)

// fakeFetcher serves per-URL links and markdown, records every call, can be
// told to fail a URL and can resolve a URL to a redirect target. It honours
// context cancellation like a real source.
type fakeFetcher struct {
	mu sync.Mutex

	links      map[string][]string
	markdown   map[string]string
	redirects  map[string]string
	linksErr   map[string]error
	mdErr      map[string]error
	resolveErr error

	linkCalls []string
	mdCalls   []string
}

func newFakeFetcher() *fakeFetcher {
	return &fakeFetcher{
		links:     make(map[string][]string),
		markdown:  make(map[string]string),
		redirects: make(map[string]string),
		linksErr:  make(map[string]error),
		mdErr:     make(map[string]error),
	}
}

func (f *fakeFetcher) Links(ctx context.Context, url string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	f.linkCalls = append(f.linkCalls, url)
	if err := f.linksErr[url]; err != nil {
		return nil, err
	}
	return append([]string(nil), f.links[url]...), nil
}

func (f *fakeFetcher) Markdown(ctx context.Context, url string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	f.mdCalls = append(f.mdCalls, url)
	if err := f.mdErr[url]; err != nil {
		return "", err
	}
	return f.markdown[url], nil
}

func (f *fakeFetcher) Resolve(ctx context.Context, target string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if f.resolveErr != nil {
		return "", f.resolveErr
	}
	if final, ok := f.redirects[target]; ok {
		return final, nil
	}
	return target, nil
}

func (f *fakeFetcher) linkCallCount(url string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	count := 0
	for _, called := range f.linkCalls {
		if called == url {
			count++
		}
	}
	return count
}

func (f *fakeFetcher) markdownCallCount(url string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	count := 0
	for _, called := range f.mdCalls {
		if called == url {
			count++
		}
	}
	return count
}

// fakeClock advances only when the engine asks it to sleep, so a duration the
// engine requests is exactly the duration the test observes.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	sleeps []time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, time.December, 12, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d)
	return nil
}

func (c *fakeClock) slept() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]time.Duration(nil), c.sleeps...)
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func boolPtr(value bool) *bool {
	return &value
}

func newTestEngine(t *testing.T, fetcher Fetcher, clock *fakeClock) *Engine {
	t.Helper()

	engine, err := New(Config{
		Fetcher:   fetcher,
		Now:       clock.Now,
		Sleep:     clock.Sleep,
		UserAgent: "CrawlAGI/1.0",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return engine
}
