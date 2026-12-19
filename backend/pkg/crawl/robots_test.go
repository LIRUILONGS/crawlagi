package crawl

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func robotsServer(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("writing robots body: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func robotsAllowed(t *testing.T, cache *RobotsCache, target string) bool {
	t.Helper()

	allowed, err := cache.Allowed(context.Background(), target)
	if err != nil {
		t.Fatalf("Allowed(%q): %v", target, err)
	}
	return allowed
}

func TestCrawl_Robots_AppliesDisallowWithAllowOverride(t *testing.T) {
	server := robotsServer(t, "User-agent: *\nDisallow: /private\nAllow: /private/open\n", http.StatusOK)
	cache := NewRobotsCache("CrawlAGI/1.0")

	if !robotsAllowed(t, cache, server.URL+"/") {
		t.Error("root path was refused, want allowed")
	}
	if robotsAllowed(t, cache, server.URL+"/private/report") {
		t.Error("disallowed path was allowed, want refused")
	}
	if !robotsAllowed(t, cache, server.URL+"/private/open/report") {
		t.Error("allow override was ignored, want allowed")
	}
}

func TestCrawl_Robots_MatchesWildcardsWithLongestRuleWinning(t *testing.T) {
	body := "User-agent: *\n" +
		"Disallow: /*.pdf$\n" +
		"Allow: /docs/*.pdf$\n" +
		"Disallow: /tie\n" +
		"Allow: /tie\n"
	server := robotsServer(t, body, http.StatusOK)
	cache := NewRobotsCache("CrawlAGI/1.0")

	if robotsAllowed(t, cache, server.URL+"/paper.pdf") {
		t.Error("anchored wildcard did not refuse, want refused")
	}
	if !robotsAllowed(t, cache, server.URL+"/docs/paper.pdf") {
		t.Error("longer allow rule lost, want allowed")
	}
	if !robotsAllowed(t, cache, server.URL+"/tie") {
		t.Error("equal-length tie did not fall to Allow, want allowed")
	}
}

func TestCrawl_Robots_PrefersUserAgentGroup(t *testing.T) {
	body := "User-agent: *\nDisallow: /\n\nUser-agent: CrawlAGI\nDisallow: /hidden\n"
	server := robotsServer(t, body, http.StatusOK)

	crawler := NewRobotsCache("CrawlAGI/1.0")
	if !robotsAllowed(t, crawler, server.URL+"/public") {
		t.Error("crawler-specific group was not used, want /public allowed")
	}
	if robotsAllowed(t, crawler, server.URL+"/hidden") {
		t.Error("crawler-specific disallow was ignored, want /hidden refused")
	}

	other := NewRobotsCache("OtherBot/1.0")
	if robotsAllowed(t, other, server.URL+"/public") {
		t.Error("wildcard group was not used for the other agent, want refused")
	}
}

func TestCrawl_Robots_AllowsEverythingOnNotFound(t *testing.T) {
	server := robotsServer(t, "missing", http.StatusNotFound)
	cache := NewRobotsCache("CrawlAGI/1.0")

	if !robotsAllowed(t, cache, server.URL+"/anything") {
		t.Error("404 robots.txt refused a path, want allow-all")
	}
}

func TestCrawl_Robots_AllowsEverythingOnServerError(t *testing.T) {
	server := robotsServer(t, "down", http.StatusServiceUnavailable)
	cache := NewRobotsCache("CrawlAGI/1.0")

	if !robotsAllowed(t, cache, server.URL+"/anything") {
		t.Error("5xx robots.txt refused a path, want allow-all")
	}
}

func TestCrawl_Robots_CachesPerHost(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, "User-agent: *\nDisallow: /private\n")
	}))
	t.Cleanup(server.Close)

	cache := NewRobotsCache("CrawlAGI/1.0")
	robotsAllowed(t, cache, server.URL+"/one")
	robotsAllowed(t, cache, server.URL+"/two")

	if got := requests.Load(); got != 1 {
		t.Errorf("robots.txt fetched %d times, want 1 within the TTL", got)
	}
}

func TestCrawl_Robots_RefetchesAfterCacheExpiry(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, "User-agent: *\nDisallow: /private\n")
	}))
	t.Cleanup(server.Close)

	clock := newFakeClock()
	cache := NewRobotsCache("CrawlAGI/1.0")
	cache.now = clock.Now

	robotsAllowed(t, cache, server.URL+"/one")
	clock.advance(16 * time.Minute)
	robotsAllowed(t, cache, server.URL+"/two")

	if got := requests.Load(); got != 2 {
		t.Errorf("robots.txt fetched %d times, want 2 after the TTL expired", got)
	}
}

func TestCrawl_Robots_HandlesConcurrentCalls(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, "User-agent: *\nDisallow: /private\n")
	}))
	t.Cleanup(server.Close)

	cache := NewRobotsCache("CrawlAGI/1.0")

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := cache.Allowed(context.Background(), server.URL+"/public"); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("Allowed in goroutine: %v", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("robots.txt fetched %d times concurrently, want 1", got)
	}
}

func TestCrawl_Robots_DecisionNamesTheRuleAndHost(t *testing.T) {
	server := robotsServer(t, "User-agent: *\nDisallow: /private\nAllow: /private/open\n", http.StatusOK)
	cache := NewRobotsCache("CrawlAGI/1.0")
	host := strings.TrimPrefix(server.URL, "http://")

	refused, err := cache.Decide(context.Background(), server.URL+"/private/secret")
	if err != nil {
		t.Fatalf("Decide(%q): %v", server.URL+"/private/secret", err)
	}
	if refused.Allowed {
		t.Error("Allowed = true for a disallowed path, want false")
	}
	if refused.Rule != "Disallow: /private" {
		t.Errorf("Rule = %q, want %q", refused.Rule, "Disallow: /private")
	}
	if refused.Host != host {
		t.Errorf("Host = %q, want %q", refused.Host, host)
	}
	if refused.UserAgent != "CrawlAGI/1.0" {
		t.Errorf("UserAgent = %q, want %q", refused.UserAgent, "CrawlAGI/1.0")
	}
	if refused.Unavailable {
		t.Error("Unavailable = true for a read robots.txt, want false")
	}

	allowed, err := cache.Decide(context.Background(), server.URL+"/private/open/report")
	if err != nil {
		t.Fatalf("Decide(%q): %v", server.URL+"/private/open/report", err)
	}
	if !allowed.Allowed {
		t.Error("Allowed = false for an allowed path, want true")
	}
	if allowed.Rule != "Allow: /private/open" {
		t.Errorf("Rule = %q, want %q", allowed.Rule, "Allow: /private/open")
	}
}

func TestCrawl_Robots_DecisionMarksAnUnreadableFileAndAllows(t *testing.T) {
	server := robotsServer(t, "down", http.StatusServiceUnavailable)
	cache := NewRobotsCache("CrawlAGI/1.0")

	decision, err := cache.Decide(context.Background(), server.URL+"/anything")
	if err != nil {
		t.Fatalf("Decide() error = %v, want allow-all fallback", err)
	}
	if !decision.Allowed {
		t.Error("Allowed = false for an unreadable robots.txt, want true")
	}
	if !decision.Unavailable {
		t.Error("Unavailable = false for a 503 robots.txt, want true")
	}
	if decision.Reason != "HTTP 503" {
		t.Errorf("Reason = %q, want %q", decision.Reason, "HTTP 503")
	}
}

func TestCrawl_Robots_DecisionTreatsAnAbsentFileAsAllowWithoutWarning(t *testing.T) {
	server := robotsServer(t, "missing", http.StatusNotFound)
	cache := NewRobotsCache("CrawlAGI/1.0")

	decision, err := cache.Decide(context.Background(), server.URL+"/anything")
	if err != nil {
		t.Fatalf("Decide() error = %v", err)
	}
	if !decision.Allowed {
		t.Error("Allowed = false for a 404 robots.txt, want true")
	}
	if decision.Unavailable {
		t.Error("Unavailable = true for a 404 robots.txt, want false")
	}
	if decision.Rule != "" {
		t.Errorf("Rule = %q with no matching rule, want empty", decision.Rule)
	}
}

func TestCrawl_Robots_RejectsMalformedURL(t *testing.T) {
	cache := NewRobotsCache("CrawlAGI/1.0")

	if _, err := cache.Allowed(context.Background(), "ftp://example.com/robots.txt"); !errors.Is(err, errUnsupportedScheme) {
		t.Errorf("Allowed error = %v, want %v", err, errUnsupportedScheme)
	}
	if _, err := cache.Allowed(context.Background(), "not a url"); !errors.Is(err, errMalformedURL) {
		t.Errorf("Allowed error = %v, want %v", err, errMalformedURL)
	}
}
