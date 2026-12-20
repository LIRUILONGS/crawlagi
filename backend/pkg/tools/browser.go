package tools

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"crawlagi/pkg/crawl"
	"crawlagi/pkg/flowfiles"
	obs "crawlagi/pkg/observability"
	"crawlagi/pkg/observability/langfuse"

	"github.com/sirupsen/logrus"
)

const (
	minMdContentSize         = 50
	minHtmlContentSize       = 300
	minImgContentSize        = 2048
	maxScraperErrorBodyBytes = 512

	// blankColorShare is the share of sampled pixels that must be one colour for
	// a render to count as blank. Real pages paint text, images and margins
	// across the grid, while a white SPA shell or a failed render leaves nearly
	// all of it one colour. 97% clears antialiased fringes and a few stray pixels.
	blankColorShare = 0.97
	// blankSampleStep is the pixel distance, in each direction, between samples.
	blankSampleStep = 16
)

// notFoundPageMarkers are the phrases a scraper-rendered error page carries in
// its title or body. Matched case-insensitively against the whole HTML.
var notFoundPageMarkers = []string{"Page Not Found", "404 Not Found", "页面不存在"}

// nonHTMLExtensions lists URL path suffixes that point to resources the scraper
// cannot render as text. When a URL matches, the browser tool returns a
// descriptive hint instead of a generic "content too small" error.
var nonHTMLExtensions = []string{
	".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
	".zip", ".tar", ".gz", ".bz2", ".rar", ".7z",
	".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".ico",
	".mp3", ".mp4", ".avi", ".mov", ".mkv", ".wav",
	".exe", ".bin", ".dll", ".so", ".dmg", ".apk",
}

// isBinaryURL returns true when the URL points to a known non-HTML resource.
func isBinaryURL(rawURL string) bool {
	lower := strings.ToLower(rawURL)
	if idx := strings.Index(lower, "?"); idx != -1 {
		lower = lower[:idx]
	}
	for _, ext := range nonHTMLExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

var localZones = []string{
	".localdomain",
	".local",
	".lan",
	".htb",
	".dev",
	".test",
	".corp",
	".example",
	".invalid",
	".internal",
	".home.arpa",
}

type browser struct {
	flowID    int64
	taskID    *int64
	subtaskID *int64
	dataDir   string
	scPrvURL  string
	scPubURL  string
	scp       ScreenshotProvider
	robots    robotsGate
	// syncScreenshot copies a captured file into the flow's sandbox. Nil when
	// this browser has no sandbox (the function tester, most unit tests).
	syncScreenshot func(ctx context.Context, name string, data []byte) error
}

type robotsGate interface {
	Decide(ctx context.Context, rawURL string) (crawl.Decision, error)
}

func NewBrowserTool(
	flowID int64, taskID, subtaskID *int64,
	dataDir, scPrvURL, scPubURL string,
	scp ScreenshotProvider,
) Tool {
	return &browser{
		flowID:    flowID,
		taskID:    taskID,
		subtaskID: subtaskID,
		dataDir:   dataDir,
		scPrvURL:  scPrvURL,
		scPubURL:  scPubURL,
		scp:       scp,
		robots:    crawl.NewRobotsCache(crawlUserAgent),
	}
}

func (b *browser) robotsVerdict(ctx context.Context, targetURL string) (refusal, warning string) {
	gate := b.robots
	if gate == nil {
		gate = crawl.NewRobotsCache(crawlUserAgent)
	}

	decision, err := gate.Decide(ctx, targetURL)
	if err != nil {
		// A URL robots cannot parse is left for the normal URL path to report.
		return "", ""
	}

	host := decision.Host
	if host == "" {
		host = targetURL
	}
	switch {
	case decision.Unavailable:
		reason := decision.Reason
		if reason == "" {
			reason = "request failed"
		}
		return "", fmt.Sprintf(
			"[WARNING: robots.txt for host %q could not be read (%s); fetching %s without a robots check]",
			host, reason, targetURL,
		)
	case decision.Oversized:
		return "", fmt.Sprintf(
			"[WARNING: robots.txt for host %q exceeded the read cap; fetching %s without a robots check]",
			host, targetURL,
		)
	case !decision.Allowed:
		rule := decision.Rule
		if rule == "" {
			rule = "Disallow: /"
		}
		return fmt.Sprintf(
			"browser refused: robots.txt for host %q disallows %s for user agent %q (rule %q); do not bypass this refusal through another tool, choose a permitted page or report the gap",
			host, targetURL, decision.UserAgent, rule,
		), ""
	}

	return "", ""
}

func withRobotsWarning(content, warning string) string {
	if warning == "" {
		return content
	}
	return warning + "\n\n" + content
}

func (b *browser) wrapCommandResult(ctx context.Context, name, result, url, screen string, err error) (string, error) {
	ctx, observation := obs.Observer.NewObservation(ctx)
	if err != nil {
		observation.Event(
			langfuse.WithEventName("browser tool error swallowed"),
			langfuse.WithEventInput(map[string]any{
				"url":    url,
				"action": name,
			}),
			langfuse.WithEventStatus(err.Error()),
			langfuse.WithEventLevel(langfuse.ObservationLevelWarning),
			langfuse.WithEventMetadata(langfuse.Metadata{
				"tool_name": BrowserToolName,
				"url":       url,
				"screen":    screen,
				"error":     err.Error(),
			}),
		)

		logrus.WithContext(ctx).WithError(err).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
			"tool":   name,
			"url":    url,
			"screen": screen,
			"result": result[:min(len(result), 1000)],
		})).Error("browser tool failed")
		return fmt.Sprintf("browser tool '%s' handled with error: %v", name, err), nil
	}
	if screen != "" {
		_, _ = b.scp.PutScreenshot(ctx, screen, url, b.taskID, b.subtaskID)
	}
	return result, nil
}

func (b *browser) Handle(ctx context.Context, name string, args json.RawMessage) (string, error) {
	if !b.IsAvailable() {
		return "", fmt.Errorf("browser is not available")
	}

	var action Browser
	logger := logrus.WithContext(ctx).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
		"tool": name,
		"args": string(args),
	}))

	if name != "browser" {
		logger.Error("unknown tool")
		return "", fmt.Errorf("unknown tool: %s", name)
	}

	if err := json.Unmarshal(args, &action); err != nil {
		logger.WithError(err).Error("failed to unmarshal browser action")
		return "", fmt.Errorf("failed to unmarshal browser action: %w", err)
	}

	// LLMs occasionally wrap the URL with an incidental leading/trailing
	// newline, carriage return, or space (e.g. copy-pasted from command
	// output); net/url.Parse rejects control characters outright, failing the
	// whole call over whitespace that carries no meaning. Strip it here so it
	// never reaches resolveUrl.
	action.Url = strings.TrimSpace(action.Url)

	if action.Action == "" {
		// The LLM occasionally omits the required 'action' field even though the
		// tool schema marks it required. 'markdown' is the safest default: it is
		// the most commonly used and most versatile content format, so infer it
		// instead of failing the call outright and burning a tool-call-fixer
		// round-trip on something that doesn't need one.
		action.Action = Markdown
	}

	logger = logger.WithFields(logrus.Fields{
		"action": action.Action,
		"url":    action.Url,
	})

	switch action.Action {
	case Markdown:
		result, screen, warning, err := b.contentMD(ctx, action.Url)
		return b.wrapCommandResult(ctx, name, withRobotsWarning(result, warning), action.Url, screen, err)
	case HTML:
		result, screen, warning, err := b.contentHTML(ctx, action.Url)
		return b.wrapCommandResult(ctx, name, withRobotsWarning(result, warning), action.Url, screen, err)
	case Links:
		result, screen, warning, err := b.links(ctx, action.Url)
		return b.wrapCommandResult(ctx, name, withRobotsWarning(result, warning), action.Url, screen, err)
	default:
		logger.Error("unknown browser action")
		return "", fmt.Errorf("unknown browser action: %s", action.Action)
	}
}

func (b *browser) ContentMD(ctx context.Context, url string) (string, string, error) {
	content, screenshotName, _, err := b.contentMD(ctx, url)
	return content, screenshotName, err
}

func (b *browser) contentMD(ctx context.Context, url string) (content, screenshotName, warning string, err error) {
	logger := logrus.WithContext(ctx).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
		"tool":   "browser",
		"action": "markdown",
		"url":    url,
	}))
	logger.Debug("trying to get markdown content")

	refusal, warning := b.robotsVerdict(ctx, url)
	if refusal != "" {
		return "", "", "", errors.New(refusal)
	}

	var (
		wg                        sync.WaitGroup
		errContent, errScreenshot error
	)
	wg.Add(2)

	go func() {
		defer wg.Done()
		content, errContent = b.getMD(ctx, url)
	}()

	go func() {
		defer wg.Done()
		screenshotName, errScreenshot = b.getScreenshot(ctx, url)
	}()

	wg.Wait()

	if errContent != nil {
		return "", "", "", errContent
	}
	if errScreenshot != nil {
		logger.WithError(errScreenshot).Warn("failed to capture screenshot, continuing without it")
		screenshotName = ""
	}

	return content, screenshotName, warning, nil
}

func (b *browser) ContentHTML(ctx context.Context, url string) (string, string, error) {
	content, screenshotName, _, err := b.contentHTML(ctx, url)
	return content, screenshotName, err
}

func (b *browser) contentHTML(ctx context.Context, url string) (content, screenshotName, warning string, err error) {
	logger := logrus.WithContext(ctx).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
		"tool":   "browser",
		"action": "html",
		"url":    url,
	}))
	logger.Debug("trying to get HTML content")

	refusal, warning := b.robotsVerdict(ctx, url)
	if refusal != "" {
		return "", "", "", errors.New(refusal)
	}

	var (
		wg                        sync.WaitGroup
		errContent, errScreenshot error
	)
	wg.Add(2)

	go func() {
		defer wg.Done()
		content, errContent = b.getHTML(ctx, url)
	}()

	go func() {
		defer wg.Done()
		screenshotName, errScreenshot = b.getScreenshot(ctx, url)
	}()

	wg.Wait()

	if errContent != nil {
		return "", "", "", errContent
	}
	if errScreenshot != nil {
		logger.WithError(errScreenshot).Warn("failed to capture screenshot, continuing without it")
		screenshotName = ""
	}

	return content, screenshotName, warning, nil
}

func (b *browser) Links(ctx context.Context, url string) (string, string, error) {
	links, screenshotName, _, err := b.links(ctx, url)
	return links, screenshotName, err
}

func (b *browser) links(ctx context.Context, url string) (links, screenshotName, warning string, err error) {
	logger := logrus.WithContext(ctx).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
		"tool":   "browser",
		"action": "links",
		"url":    url,
	}))
	logger.Debug("trying to get links")

	refusal, warning := b.robotsVerdict(ctx, url)
	if refusal != "" {
		return "", "", "", errors.New(refusal)
	}

	var (
		wg                      sync.WaitGroup
		errLinks, errScreenshot error
	)
	wg.Add(2)

	go func() {
		defer wg.Done()
		links, errLinks = b.getLinks(ctx, url)
	}()

	go func() {
		defer wg.Done()
		screenshotName, errScreenshot = b.getScreenshot(ctx, url)
	}()

	wg.Wait()

	if errLinks != nil {
		return "", "", "", errLinks
	}
	if errScreenshot != nil {
		logger.WithError(errScreenshot).Warn("failed to capture screenshot, continuing without it")
		screenshotName = ""
	}

	return links, screenshotName, warning, nil
}

func (b *browser) resolveUrl(targetURL string) (*url.URL, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse url: %w", err)
	}

	host, _, err := net.SplitHostPort(u.Host)
	if err != nil {
		host = u.Host
	}

	isPrivate := false

	hostIP := net.ParseIP(host)
	if hostIP != nil {
		isPrivate = hostIP.IsPrivate() || hostIP.IsLoopback()
	} else {
		ip, err := net.ResolveIPAddr("ip", host)
		if err == nil {
			isPrivate = ip.IP.IsPrivate() || ip.IP.IsLoopback()
		} else {
			lowerHost := strings.ToLower(host)
			if strings.Contains(lowerHost, "localhost") || !strings.Contains(lowerHost, ".") {
				isPrivate = true
			} else {
				for _, zone := range localZones {
					if strings.HasSuffix(lowerHost, zone) {
						isPrivate = true
						break
					}
				}
			}
		}
	}

	var scraperURL string
	if isPrivate {
		scraperURL = b.scPrvURL
		if scraperURL == "" {
			scraperURL = b.scPubURL
		}
	} else {
		scraperURL = b.scPubURL
		if scraperURL == "" {
			scraperURL = b.scPrvURL
		}
	}

	if scraperURL == "" {
		return nil, fmt.Errorf("no scraper URL configured")
	}

	parsed, err := url.Parse(scraperURL)
	if err != nil {
		// net/url quotes malformed input in its error, including Basic Auth.
		return nil, errors.New("invalid scraper URL")
	}
	return parsed, nil
}

func (b *browser) saveScreenshotData(ctx context.Context, screenshot []byte) (string, error) {
	screenshotName := fmt.Sprintf("screenshot-%d.png", time.Now().Unix())
	if err := b.writeScreenshot(ctx, screenshotName, screenshot); err != nil {
		return "", err
	}

	return screenshotName, nil
}

func (b *browser) writeScreenshot(ctx context.Context, name string, screenshot []byte) error {
	if !flowfiles.ValidScreenshotName(name) {
		return fmt.Errorf("invalid screenshot name %q", name)
	}
	screenshotDir := flowfiles.FlowScreenshotDir(b.dataDir, uint64(b.flowID))
	if err := os.MkdirAll(screenshotDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to prepare screenshot directory: %w", err)
	}

	path := filepath.Join(screenshotDir, name)
	if err := os.WriteFile(path, screenshot, 0644); err != nil {
		return fmt.Errorf("screenshot write operation failed: %w", err)
	}
	if err := verifyScreenshotFile(path, screenshot); err != nil {
		return fmt.Errorf("screenshot is not readable at the advertised path: %w", err)
	}
	if b.syncScreenshot != nil {
		if err := b.syncScreenshot(ctx, name, screenshot); err != nil {
			return fmt.Errorf("failed to copy screenshot into the sandbox: %w", err)
		}
	}

	return nil
}

func verifyScreenshotFile(path string, want []byte) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	stored, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	if !bytes.Equal(stored, want) {
		return fmt.Errorf("stored %d bytes, want the %d rendered bytes", len(stored), len(want))
	}

	return nil
}

// ensureStoredScreenshot keeps a row that predates the move reachable: a file
// still in the legacy directory is copied into the work directory under the
// same name. A row with no usable file returns false so the caller re-renders.
func (b *browser) ensureStoredScreenshot(ctx context.Context, name string) (bool, error) {
	if !flowfiles.ValidScreenshotName(name) {
		return false, nil
	}
	if _, ok := flowfiles.ResolveScreenshotFile(b.dataDir, uint64(b.flowID), name); !ok {
		return false, nil
	}

	newPath := filepath.Join(flowfiles.FlowScreenshotDir(b.dataDir, uint64(b.flowID)), name)
	if info, err := os.Stat(newPath); err == nil && info.Mode().IsRegular() {
		return true, nil
	}

	legacyPath := filepath.Join(flowfiles.LegacyFlowScreenshotDir(b.dataDir, uint64(b.flowID)), name)
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		return false, nil
	}
	if err := b.writeScreenshot(ctx, name, data); err != nil {
		return false, err
	}

	return true, nil
}

// syncStoredScreenshot re-copies a row's file into the sandbox; a row recorded
// before the screenshot sync existed is still absent from a named volume.
func (b *browser) syncStoredScreenshot(ctx context.Context, name string) error {
	if b.syncScreenshot == nil {
		return nil
	}
	path := filepath.Join(flowfiles.FlowScreenshotDir(b.dataDir, uint64(b.flowID)), name)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read screenshot %q to copy it into the sandbox: %w", name, err)
	}
	if err := b.syncScreenshot(ctx, name, data); err != nil {
		return fmt.Errorf("failed to copy screenshot into the sandbox: %w", err)
	}

	return nil
}

func (b *browser) getMD(ctx context.Context, targetURL string) (string, error) {
	if isBinaryURL(targetURL) {
		return "", fmt.Errorf(
			"the URL appears to point to a binary/non-HTML resource (e.g. PDF, image, archive) " +
				"that cannot be rendered as markdown. Use the terminal tool with curl/wget to download it instead",
		)
	}

	scraperURL, err := b.resolveUrl(targetURL)
	if err != nil {
		return "", fmt.Errorf("failed to resolve url: %w", err)
	}

	query := scraperURL.Query()
	query.Add("url", targetURL)
	scraperURL.Path = "/markdown"
	scraperURL.RawQuery = query.Encode()

	content, err := b.callScraper(ctx, scraperURL.String())
	if err != nil {
		return "", fmt.Errorf("failed to fetch content by url '%s': %w", targetURL, err)
	}
	if len(content) < minMdContentSize {
		return fmt.Sprintf(
			"[WARNING: page returned very little content (%d bytes), it may be a redirect, error page, or near-empty]\n\n%s",
			len(content), string(content),
		), nil
	}

	return string(content), nil
}

func (b *browser) getHTML(ctx context.Context, targetURL string) (string, error) {
	if isBinaryURL(targetURL) {
		return "", fmt.Errorf(
			"the URL appears to point to a binary/non-HTML resource (e.g. PDF, image, archive) " +
				"that cannot be rendered as HTML. Use the terminal tool with curl/wget to download it instead",
		)
	}

	scraperURL, err := b.resolveUrl(targetURL)
	if err != nil {
		return "", fmt.Errorf("failed to resolve url: %w", err)
	}

	query := scraperURL.Query()
	query.Add("url", targetURL)
	scraperURL.Path = "/html"
	scraperURL.RawQuery = query.Encode()

	content, err := b.callScraper(ctx, scraperURL.String())
	if err != nil {
		return "", fmt.Errorf("failed to fetch content by url '%s': %w", targetURL, err)
	}
	if len(content) < minHtmlContentSize {
		return fmt.Sprintf(
			"[WARNING: page returned very little HTML content (%d bytes), it may be a redirect, error page, or near-empty]\n\n%s",
			len(content), string(content),
		), nil
	}

	return string(content), nil
}

func (b *browser) getLinks(ctx context.Context, targetURL string) (string, error) {
	scraperURL, err := b.resolveUrl(targetURL)
	if err != nil {
		return "", fmt.Errorf("failed to resolve url: %w", err)
	}

	query := scraperURL.Query()
	query.Add("url", targetURL)
	scraperURL.Path = "/links"
	scraperURL.RawQuery = query.Encode()

	content, err := b.callScraper(ctx, scraperURL.String())
	if err != nil {
		return "", fmt.Errorf("failed to fetch links by url '%s': %w", targetURL, err)
	}

	links := []struct {
		Title string
		Link  string
	}{}
	err = json.Unmarshal(content, &links)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal links: %w", err)
	}

	var buffer strings.Builder
	fmt.Fprintf(&buffer, "Links list from URL '%s'\n", targetURL)
	for _, l := range links {
		link := strings.TrimSpace(l.Link)
		if link == "" {
			continue
		}
		title := strings.TrimSpace(l.Title)
		if title == "" {
			title = "UNTITLED"
		}
		fmt.Fprintf(&buffer, "[%s](%s)\n", title, l.Link)
	}

	return buffer.String(), nil
}

// screenshotIsBlank decodes a PNG and reports whether its sampled pixels are
// effectively one colour. A render that never painted shows up as a solid
// background, which must not be stored as evidence.
func screenshotIsBlank(data []byte) (bool, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false, fmt.Errorf("screenshot is not a decodable PNG: %w", err)
	}

	bounds := img.Bounds()
	if bounds.Dx() == 0 || bounds.Dy() == 0 {
		return true, nil
	}

	counts := make(map[uint64]int)
	samples := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y += blankSampleStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += blankSampleStep {
			r, g, b, a := img.At(x, y).RGBA()
			counts[uint64(r)<<48|uint64(g)<<32|uint64(b)<<16|uint64(a)]++
			samples++
		}
	}
	if samples == 0 {
		return true, nil
	}

	dominant := 0
	for _, count := range counts {
		if count > dominant {
			dominant = count
		}
	}

	return float64(dominant)/float64(samples) > blankColorShare, nil
}

// pageMissingReason fetches the page through the same HTML scraper path the
// screenshot uses and reports a not-found marker in its title or body. The
// screenshot endpoint returns only pixels, so the title comes from this GET.
func (b *browser) pageMissingReason(ctx context.Context, targetURL string) (string, bool) {
	content, err := b.getHTML(ctx, targetURL)
	if err != nil {
		return "", false
	}

	lower := strings.ToLower(content)
	for _, marker := range notFoundPageMarkers {
		if strings.Contains(lower, strings.ToLower(marker)) {
			return marker, true
		}
	}

	return "", false
}

func flowScreenshotPath(flowID int64, name string) string {
	return filepath.ToSlash(filepath.Join("screenshots", fmt.Sprintf("flow-%d", flowID), name))
}

func (b *browser) renderScreenshot(ctx context.Context, targetURL string) ([]byte, error) {
	scraperURL, err := b.resolveUrl(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve url: %w", err)
	}

	query := scraperURL.Query()
	query.Add("fullPage", "true")
	query.Add("url", targetURL)
	scraperURL.Path = "/screenshot"
	scraperURL.RawQuery = query.Encode()

	content, err := b.callScraper(ctx, scraperURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch screenshot by url '%s': %w", targetURL, err)
	}
	if len(content) < minImgContentSize {
		return nil, fmt.Errorf("image size is less than minimum: %d bytes", minImgContentSize)
	}

	blank, err := screenshotIsBlank(content)
	if err != nil {
		return nil, err
	}
	if blank {
		return nil, errors.New("screenshot rejected: the rendered page is blank")
	}

	return content, nil
}

func (b *browser) getScreenshot(ctx context.Context, targetURL string) (string, error) {
	content, err := b.renderScreenshot(ctx, targetURL)
	if err != nil {
		return "", err
	}

	return b.saveScreenshotData(ctx, content)
}

// CaptureScreenshot renders target once, stores the PNG under the flow's
// sandbox-visible screenshot directory and records the row, returning the
// workspace-relative path of the saved file. It is the browser tool's
// screenshot path without the tool interface, so the crawl engine can call it
// per kept page.
func (b *browser) CaptureScreenshot(ctx context.Context, target string) (string, error) {
	if b.scp == nil {
		return "", errors.New("no screenshot store configured")
	}

	refusal, warning := b.robotsVerdict(ctx, target)
	if refusal != "" {
		return "", errors.New(refusal)
	}
	if warning != "" {
		logrus.WithContext(ctx).WithFields(enrichLogrusFields(b.flowID, b.taskID, b.subtaskID, logrus.Fields{
			"tool": "screenshot",
			"url":  target,
		})).Warn(warning)
	}

	existingName, found, err := b.scp.GetScreenshotByURL(ctx, b.flowID, target)
	if err != nil {
		return "", fmt.Errorf("failed to look up an existing screenshot: %w", err)
	}

	reuseName := ""
	if found {
		if !flowfiles.ValidScreenshotName(existingName) {
			found = false
		} else if reachable, err := b.ensureStoredScreenshot(ctx, existingName); err != nil {
			return "", err
		} else if reachable {
			if err := b.syncStoredScreenshot(ctx, existingName); err != nil {
				return "", err
			}
			return flowScreenshotPath(b.flowID, existingName), nil
		} else {
			reuseName = existingName
		}
	}

	if marker, missing := b.pageMissingReason(ctx, target); missing {
		return "", fmt.Errorf("refusing to capture %s: page is not found (%s)", target, marker)
	}

	content, err := b.renderScreenshot(ctx, target)
	if err != nil {
		return "", err
	}

	if reuseName == "" {
		reuseName = fmt.Sprintf("screenshot-%d.png", time.Now().Unix())
	}
	if err := b.writeScreenshot(ctx, reuseName, content); err != nil {
		return "", err
	}
	if !found {
		if _, err := b.scp.PutScreenshot(ctx, reuseName, target, b.taskID, b.subtaskID); err != nil {
			return "", fmt.Errorf("failed to record the screenshot: %w", err)
		}
	}
	if _, ok := flowfiles.ResolveScreenshotFile(b.dataDir, uint64(b.flowID), reuseName); !ok {
		return "", fmt.Errorf("screenshot %q is not readable at the advertised path", reuseName)
	}

	return flowScreenshotPath(b.flowID, reuseName), nil
}

func (b *browser) callScraper(ctx context.Context, rawURL string) ([]byte, error) {
	client := &http.Client{
		Timeout: 65 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		// Parsing errors may quote the malformed URL, including its credentials.
		return nil, errors.New("failed to build scraper request")
	}
	// The URL may contain Basic Auth credentials. Keep them on the request, but
	// never put its userinfo or query string into an error returned to the model,
	// logs, or observability events.
	endpoint := scraperErrorEndpoint(req.URL)

	resp, err := client.Do(req)
	if err != nil {
		return nil, &scraperTransportError{
			endpoint: endpoint,
			cause:    err,
			detail:   scraperTransportReason(err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Only a 5xx is the scraper failing; a 4xx rejects our own request, so its body is noise to the model.
		if resp.StatusCode >= 500 && req.URL.User == nil {
			// A gateway can echo arbitrary request data, including an encoded
			// Authorization header. With Basic Auth, status is the only safe
			// diagnostic to return to logs, traces and the model.
			body, _ := io.ReadAll(io.LimitReader(resp.Body, maxScraperErrorBodyBytes+1))
			if preview := strings.TrimSpace(string(body)); preview != "" {
				if truncated := len(body) > maxScraperErrorBodyBytes; truncated {
					preview = preview[:maxScraperErrorBodyBytes] + "... [truncated]"
				}
				return nil, fmt.Errorf(
					"unexpected resp code for scraper '%s': %d, response: %s", endpoint, resp.StatusCode, preview,
				)
			}
		}
		return nil, fmt.Errorf("unexpected resp code for scraper '%s': %d", endpoint, resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for scraper '%s': %w", endpoint, err)
	} else if len(content) == 0 {
		return nil, fmt.Errorf("empty response body for scraper '%s'", endpoint)
	}

	return content, nil
}

func scraperErrorEndpoint(u *url.URL) string {
	if u == nil {
		return "scraper"
	}
	return u.Scheme + "://" + u.Host + u.EscapedPath()
}

// scraperTransportError keeps errors.Is usable for cancellation without letting
// a wrapped url.Error print the URL and its Basic Auth credentials.
type scraperTransportError struct {
	endpoint string
	cause    error
	detail   string
}

func (e *scraperTransportError) Error() string {
	return fmt.Sprintf("failed to fetch data by scraper '%s': %s", e.endpoint, e.detail)
}

func (e *scraperTransportError) Unwrap() error { return e.cause }

func scraperTransportReason(err error) string {
	if errors.Is(err, context.Canceled) {
		return "request canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "request timed out"
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return "network timeout"
	}
	return "network or TLS error"
}

func (b *browser) IsAvailable() bool {
	return b.scPrvURL != "" || b.scPubURL != ""
}
