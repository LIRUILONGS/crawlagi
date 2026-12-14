package crawl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCrawl_ScraperFetcher_TalksTLSWithBasicAuth(t *testing.T) {
	const markdownTarget = "https://site.example/article?x=1&y=2"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok || user != "scraper" || password != "secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		target := r.URL.Query().Get("url")
		switch {
		case r.URL.Path == "/links" && target == "https://site.example/strings":
			_, _ = io.WriteString(w, `["https://site.example/a","https://site.example/b"]`)
		case r.URL.Path == "/links" && target == "https://site.example/objects":
			_, _ = io.WriteString(w, `[{"url":"https://site.example/c"},{"link":"https://site.example/d"}]`)
		case r.URL.Path == "/links" && target == "https://site.example/wrapped":
			_, _ = io.WriteString(w, `{"links":[{"url":"https://site.example/e"}]}`)
		case r.URL.Path == "/links" && target == "https://site.example/boom":
			http.Error(w, "nope", http.StatusInternalServerError)
		case r.URL.Path == "/markdown" && target == markdownTarget:
			_, _ = io.WriteString(w, "# Body\n\ntext")
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}
	base.User = url.UserPassword("scraper", "secret")

	fetcher, err := NewScraperFetcher(base.String())
	if err != nil {
		t.Fatalf("NewScraperFetcher: %v", err)
	}

	tests := []struct {
		name   string
		target string
		want   []string
	}{
		{
			name:   "array of strings",
			target: "https://site.example/strings",
			want:   []string{"https://site.example/a", "https://site.example/b"},
		},
		{
			name:   "array of objects",
			target: "https://site.example/objects",
			want:   []string{"https://site.example/c", "https://site.example/d"},
		},
		{
			name:   "wrapped links object",
			target: "https://site.example/wrapped",
			want:   []string{"https://site.example/e"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := fetcher.Links(context.Background(), test.target)
			if err != nil {
				t.Fatalf("Links: %v", err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("Links() = %v, want %v", got, test.want)
			}
			for i := range test.want {
				if got[i] != test.want[i] {
					t.Errorf("Links()[%d] = %q, want %q", i, got[i], test.want[i])
				}
			}
		})
	}

	markdown, err := fetcher.Markdown(context.Background(), markdownTarget)
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if markdown != "# Body\n\ntext" {
		t.Errorf("Markdown() = %q, want %q", markdown, "# Body\n\ntext")
	}

	if _, err := fetcher.Links(context.Background(), "https://site.example/boom"); err == nil {
		t.Error("Links error = nil for a 500 response, want an error")
	} else if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("Links error = %v, want it to name the status", err)
	}
}

func TestCrawl_ScraperFetcher_RejectsMalformedBaseURL(t *testing.T) {
	if _, err := NewScraperFetcher("mailto:scraper@example.com"); err == nil {
		t.Error("NewScraperFetcher error = nil for a non-HTTP base url, want an error")
	}
}

func TestCrawl_ScraperFetcher_ResolveFollowsRedirects(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Range"); got != "bytes=0-0" {
			t.Errorf("Range header = %q, want %q", got, "bytes=0-0")
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header is empty")
		}

		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	fetcher, err := NewScraperFetcher(server.URL)
	if err != nil {
		t.Fatalf("NewScraperFetcher: %v", err)
	}

	final, err := fetcher.Resolve(context.Background(), server.URL+"/old")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if want := server.URL + "/new"; final != want {
		t.Errorf("Resolve() = %q, want %q", final, want)
	}
}

func TestCrawl_ScraperFetcher_ResolveStopsAfterTenRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var hop int
		if _, err := fmt.Sscanf(r.URL.Query().Get("n"), "%d", &hop); err != nil {
			http.Error(w, "bad hop", http.StatusBadRequest)
			return
		}
		if hop >= 10 {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/?n=%d", hop+1), http.StatusFound)
	}))
	t.Cleanup(server.Close)

	fetcher, err := NewScraperFetcher(server.URL)
	if err != nil {
		t.Fatalf("NewScraperFetcher: %v", err)
	}

	final, err := fetcher.Resolve(context.Background(), server.URL+"/?n=0")
	if err != nil {
		t.Fatalf("Resolve over ten redirects: %v", err)
	}
	if want := server.URL + "/?n=10"; final != want {
		t.Errorf("Resolve() = %q, want %q", final, want)
	}

	if final, err := fetcher.Resolve(context.Background(), server.URL+"/?n=-1"); err == nil {
		t.Errorf("Resolve() = %q, nil error after more than ten redirects, want an error", final)
	}
}
