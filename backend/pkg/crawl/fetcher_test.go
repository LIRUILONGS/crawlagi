package crawl

import (
	"context"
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
