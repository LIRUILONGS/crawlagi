package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	probeUserAgent = "CrawlAGI/1.0 (crawlprobe)"
	fetchTimeout   = 30 * time.Second
	maxFetchBytes  = 4 << 20
)

// scraperShots renders pages through the scraper's /screenshot endpoint and
// keeps the PNGs under one directory so a probe run can cite them the way the
// server cites workspace-relative paths.
type scraperShots struct {
	base   string
	dir    string
	client *http.Client
}

func newScraperShots(base string) (*scraperShots, error) {
	dir, err := os.MkdirTemp("", "crawlprobe-shots-")
	if err != nil {
		return nil, fmt.Errorf("crawlprobe: cannot create the screenshot directory: %w", err)
	}

	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}

	return &scraperShots{
		base:   strings.TrimSuffix(base, "/"),
		dir:    dir,
		client: &http.Client{Timeout: 60 * time.Second, Transport: transport},
	}, nil
}

func (s *scraperShots) Capture(ctx context.Context, target string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.base+"/screenshot?url="+url.QueryEscape(target), nil)
	if err != nil {
		return "", fmt.Errorf("crawlprobe: cannot build the screenshot request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("crawlprobe: scraper answered %d for the screenshot of %s", resp.StatusCode, target)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes))
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256([]byte(target))
	path := filepath.Join(s.dir, hex.EncodeToString(sum[:8])+".png")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return "", err
	}

	return path, nil
}

// httpFetcher is the page source used when SCRAPER_PRIVATE_URL is unset: plain
// net/http with href links and readable text, so the probe needs no scraper
// service. It is deliberately not a readability pipeline.
type httpFetcher struct {
	client *http.Client
}

func newHTTPFetcher() *httpFetcher {
	return &httpFetcher{client: &http.Client{Timeout: fetchTimeout}}
}

func (f *httpFetcher) Links(ctx context.Context, target string) ([]string, error) {
	final, body, err := f.get(ctx, target)
	if err != nil {
		return nil, err
	}

	base, err := url.Parse(final)
	if err != nil {
		return nil, fmt.Errorf("crawlprobe: malformed final url %q", final)
	}

	return extractLinks(body, base), nil
}

func (f *httpFetcher) Markdown(ctx context.Context, target string) (string, error) {
	_, body, err := f.get(ctx, target)
	if err != nil {
		return "", err
	}

	return htmlToText(body), nil
}

// Resolve performs a bounded header exchange and reports where the redirect
// chain landed, mirroring crawl.ScraperFetcher.Resolve.
func (f *httpFetcher) Resolve(ctx context.Context, target string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", fmt.Errorf("crawlprobe: cannot build resolve request: %w", err)
	}
	req.Header.Set("User-Agent", probeUserAgent)
	req.Header.Set("Range", "bytes=0-0")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	return resp.Request.URL.String(), nil
}

func (f *httpFetcher) get(ctx context.Context, target string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", "", fmt.Errorf("crawlprobe: cannot build request: %w", err)
	}
	req.Header.Set("User-Agent", probeUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes+1))
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("http status %d", resp.StatusCode)
	}
	if len(body) > maxFetchBytes {
		body = body[:maxFetchBytes]
	}

	return resp.Request.URL.String(), string(body), nil
}

var (
	htmlCommentPattern  = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlScriptPattern   = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>`)
	htmlStylePattern    = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style\s*>`)
	htmlNoscriptPattern = regexp.MustCompile(`(?is)<noscript\b[^>]*>.*?</noscript\s*>`)
	htmlTemplatePattern = regexp.MustCompile(`(?is)<template\b[^>]*>.*?</template\s*>`)
	htmlHeadingPattern  = regexp.MustCompile(`(?is)<h([1-6])\b[^>]*>(.*?)</h[1-6]\s*>`)
	htmlListItemPattern = regexp.MustCompile(`(?is)<li\b[^>]*>`)
	htmlBlockPattern    = regexp.MustCompile(`(?i)</?(?:p|div|section|article|header|footer|nav|main|aside|ul|ol|dl|dt|dd|table|thead|tbody|tfoot|tr|td|th|blockquote|pre|br|hr|form|fieldset|figure|figcaption|address|details|summary)\b[^>]*>`)
	htmlTagPattern      = regexp.MustCompile(`(?s)<[^>]*>`)
	htmlHrefPattern     = regexp.MustCompile(`(?is)href\s*=\s*"([^"]*)"`)
	inlineSpacePattern  = regexp.MustCompile(`[ \t\f\v]+`)
	blankLinePattern    = regexp.MustCompile(`\n{3,}`)
)

func htmlToText(body string) string {
	text := htmlCommentPattern.ReplaceAllString(body, "")
	for _, pattern := range []*regexp.Regexp{
		htmlScriptPattern,
		htmlStylePattern,
		htmlNoscriptPattern,
		htmlTemplatePattern,
	} {
		text = pattern.ReplaceAllString(text, " ")
	}

	text = htmlHeadingPattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := htmlHeadingPattern.FindStringSubmatch(match)
		level, _ := strconv.Atoi(parts[1])

		return "\n\n" + strings.Repeat("#", level) + " " + cleanInline(parts[2]) + "\n\n"
	})
	text = htmlListItemPattern.ReplaceAllString(text, "\n- ")
	text = htmlBlockPattern.ReplaceAllString(text, "\n")
	text = htmlTagPattern.ReplaceAllString(text, " ")
	text = html.UnescapeString(text)
	text = strings.ReplaceAll(text, "\u00a0", " ")

	lines := strings.Split(text, "\n")
	for index, line := range lines {
		lines[index] = strings.TrimSpace(inlineSpacePattern.ReplaceAllString(line, " "))
	}
	text = strings.Join(lines, "\n")
	text = blankLinePattern.ReplaceAllString(text, "\n\n")

	return strings.TrimSpace(text)
}

func cleanInline(fragment string) string {
	fragment = htmlTagPattern.ReplaceAllString(fragment, " ")
	fragment = html.UnescapeString(fragment)
	fragment = strings.ReplaceAll(fragment, "\u00a0", " ")

	return strings.TrimSpace(inlineSpacePattern.ReplaceAllString(fragment, " "))
}

func extractLinks(body string, base *url.URL) []string {
	matches := htmlHrefPattern.FindAllStringSubmatch(body, -1)
	links := make([]string, 0, len(matches))
	seen := make(map[string]struct{}, len(matches))

	for _, match := range matches {
		raw := strings.TrimSpace(html.UnescapeString(match[1]))
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		lower := strings.ToLower(raw)
		if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "mailto:") ||
			strings.HasPrefix(lower, "tel:") || strings.HasPrefix(lower, "data:") {
			continue
		}

		ref, err := url.Parse(raw)
		if err != nil {
			continue
		}
		if base != nil {
			ref = base.ResolveReference(ref)
		}
		if ref.Scheme != "http" && ref.Scheme != "https" {
			continue
		}

		resolved := ref.String()
		if _, ok := seen[resolved]; ok {
			continue
		}
		seen[resolved] = struct{}{}
		links = append(links, resolved)
	}

	return links
}
