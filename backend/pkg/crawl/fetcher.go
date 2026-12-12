package crawl

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const scraperTimeout = 65 * time.Second

// Fetcher is the page source of the engine. Links returns the outbound links
// of one page; Markdown returns its readable body.
type Fetcher interface {
	Links(ctx context.Context, url string) ([]string, error)
	Markdown(ctx context.Context, url string) (string, error)
}

// ScraperFetcher talks to the scraper service over its HTTP endpoints.
type ScraperFetcher struct {
	base     *url.URL
	username string
	password string
	hasAuth  bool
	client   *http.Client
}

func NewScraperFetcher(baseURL string) (*ScraperFetcher, error) {
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, errMalformedURL
	}
	if base.Host == "" {
		return nil, errMissingHost
	}
	scheme := strings.ToLower(base.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, errUnsupportedScheme
	}

	fetcher := &ScraperFetcher{
		base: base,
		client: &http.Client{
			Timeout: scraperTimeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
	if base.User != nil {
		fetcher.username = base.User.Username()
		fetcher.password, _ = base.User.Password()
		fetcher.hasAuth = true
		base.User = nil
	}

	return fetcher, nil
}

func (f *ScraperFetcher) Links(ctx context.Context, target string) ([]string, error) {
	body, err := f.get(ctx, "/links", target)
	if err != nil {
		return nil, err
	}
	return decodeLinks(body)
}

func (f *ScraperFetcher) Markdown(ctx context.Context, target string) (string, error) {
	body, err := f.get(ctx, "/markdown", target)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (f *ScraperFetcher) get(ctx context.Context, path, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint(path, target), nil)
	if err != nil {
		return nil, errors.New("crawl: cannot build scraper request")
	}
	if f.hasAuth {
		req.SetBasicAuth(f.username, f.password)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("crawl: scraper request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("crawl: cannot read scraper response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("crawl: scraper returned status %d", resp.StatusCode)
	}
	return body, nil
}

func (f *ScraperFetcher) endpoint(path, target string) string {
	endpoint := *f.base
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + path
	endpoint.RawQuery = url.Values{"url": []string{target}}.Encode()
	return endpoint.String()
}

func decodeLinks(body []byte) ([]string, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, errors.New("crawl: empty links response")
	}

	switch body[0] {
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(body, &items); err != nil {
			return nil, fmt.Errorf("crawl: malformed links response: %w", err)
		}
		return decodeLinkItems(items), nil
	case '{':
		var wrapper struct {
			Links []json.RawMessage `json:"links"`
		}
		if err := json.Unmarshal(body, &wrapper); err != nil {
			return nil, fmt.Errorf("crawl: malformed links response: %w", err)
		}
		return decodeLinkItems(wrapper.Links), nil
	default:
		return nil, errors.New("crawl: unexpected links response")
	}
}

func decodeLinkItems(items []json.RawMessage) []string {
	links := make([]string, 0, len(items))
	for _, item := range items {
		var raw string
		if err := json.Unmarshal(item, &raw); err == nil {
			if raw = strings.TrimSpace(raw); raw != "" {
				links = append(links, raw)
			}
			continue
		}

		var object struct {
			URL  string `json:"url"`
			Link string `json:"link"`
		}
		if err := json.Unmarshal(item, &object); err != nil {
			continue
		}
		link := object.URL
		if link == "" {
			link = object.Link
		}
		if link = strings.TrimSpace(link); link != "" {
			links = append(links, link)
		}
	}
	return links
}
