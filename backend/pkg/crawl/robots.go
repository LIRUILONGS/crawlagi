package crawl

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	robotsTTL          = 15 * time.Minute
	robotsFetchTimeout = 5 * time.Second
	// maxRobotsBytes caps the robots.txt read at 512 KiB. A larger file is
	// treated as allow-all rather than parsed from a truncated prefix, because a
	// half-read rule can refuse pages the site actually allows.
	maxRobotsBytes = 512 << 10
)

// RobotsCache answers robots.txt questions per scheme and host. It is safe for
// concurrent use: entries carry their own lock and are fetched at most once per
// TTL even when several goroutines ask for one host at the same time.
type RobotsCache struct {
	userAgent string
	client    *http.Client
	now       func() time.Time

	mu      sync.Mutex
	entries map[string]*robotsEntry
}

type robotsEntry struct {
	mu      sync.Mutex
	policy  *robotsPolicy
	expires time.Time
}

type robotsPolicy struct {
	rules       []robotsRule
	oversized   bool
	unavailable bool
	reason      string
}

// Decision is one robots.txt verdict. Rule names the winning directive when a
// rule matched, and Unavailable says the file could not be read at all, so a
// caller that still proceeds can warn instead of pretending it checked.
type Decision struct {
	Allowed     bool
	Rule        string
	Host        string
	UserAgent   string
	Oversized   bool
	Unavailable bool
	Reason      string
}

type robotsRule struct {
	allow   bool
	pattern string
}

func NewRobotsCache(userAgent string) *RobotsCache {
	return &RobotsCache{
		userAgent: userAgent,
		client:    &http.Client{Timeout: robotsFetchTimeout},
		now:       time.Now,
		entries:   make(map[string]*robotsEntry),
	}
}

// Allowed reports whether rawURL may be fetched. An unreachable robots.txt is
// allow-all: a missing, failing or timed-out file must not stop a campaign.
func (c *RobotsCache) Allowed(ctx context.Context, rawURL string) (bool, error) {
	decision, err := c.Decide(ctx, rawURL)
	return decision.Allowed, err
}

// AllowedOversized is Allowed plus whether the host's robots.txt exceeded the
// read cap and was treated as allow-all instead of parsed in part.
func (c *RobotsCache) AllowedOversized(ctx context.Context, rawURL string) (allowed, oversized bool, err error) {
	decision, err := c.Decide(ctx, rawURL)
	return decision.Allowed, decision.Oversized, err
}

// Decide returns the full verdict for rawURL. A fetch failure is still
// allow-all, with Unavailable set so callers that need to explain the gap can.
func (c *RobotsCache) Decide(ctx context.Context, rawURL string) (Decision, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return Decision{}, errMalformedURL
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return Decision{}, errUnsupportedScheme
	}

	key := scheme + "://" + strings.ToLower(parsed.Host)
	policy := c.policy(ctx, key)

	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	if parsed.RawQuery != "" {
		path += "?" + parsed.RawQuery
	}

	allowed, rule := policy.decide(path)
	return Decision{
		Allowed:     allowed,
		Rule:        rule,
		Host:        parsed.Host,
		UserAgent:   c.userAgent,
		Oversized:   policy.oversized,
		Unavailable: policy.unavailable,
		Reason:      policy.reason,
	}, nil
}

func (c *RobotsCache) policy(ctx context.Context, key string) *robotsPolicy {
	entry := c.entry(key)

	entry.mu.Lock()
	defer entry.mu.Unlock()

	now := c.now()
	if now.Before(entry.expires) {
		return entry.policy
	}
	entry.policy = c.fetch(ctx, key)
	entry.expires = now.Add(robotsTTL)
	return entry.policy
}

func (c *RobotsCache) entry(key string) *robotsEntry {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		entry = &robotsEntry{}
		c.entries[key] = entry
	}
	return entry
}

func (c *RobotsCache) fetch(ctx context.Context, key string) *robotsPolicy {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, key+"/robots.txt", nil)
	if err != nil {
		return &robotsPolicy{unavailable: true, reason: "invalid robots URL"}
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return &robotsPolicy{unavailable: true, reason: robotsFetchReason(err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return &robotsPolicy{}
	}
	if resp.StatusCode != http.StatusOK {
		return &robotsPolicy{unavailable: true, reason: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRobotsBytes+1))
	if err != nil {
		return &robotsPolicy{unavailable: true, reason: "read failed"}
	}
	if len(body) > maxRobotsBytes {
		return &robotsPolicy{oversized: true}
	}
	return parseRobots(string(body), c.userAgent)
}

func robotsFetchReason(err error) string {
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

// decide applies the longest matching pattern; on a tie Allow wins, which is
// how a site re-opens one subpath under a broader Disallow. The returned rule
// is the directive that decided the path, empty when no rule matched.
func (p *robotsPolicy) decide(path string) (allow bool, rule string) {
	bestLen := -1
	for _, candidate := range p.rules {
		if !robotsPatternMatches(candidate.pattern, path) {
			continue
		}
		length := len(candidate.pattern)
		if length > bestLen || (length == bestLen && candidate.allow) {
			bestLen, allow = length, candidate.allow
			directive := "Disallow"
			if candidate.allow {
				directive = "Allow"
			}
			rule = directive + ": " + candidate.pattern
		}
	}
	if bestLen < 0 {
		return true, ""
	}
	return allow, rule
}

func robotsPatternMatches(pattern, path string) bool {
	if pattern == "" {
		return true
	}

	anchored := strings.HasSuffix(pattern, "$")
	if anchored {
		pattern = strings.TrimSuffix(pattern, "$")
	}

	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		if anchored {
			return path == pattern
		}
		return strings.HasPrefix(path, pattern)
	}

	if !strings.HasPrefix(path, parts[0]) {
		return false
	}
	rest := path[len(parts[0]):]
	for _, part := range parts[1 : len(parts)-1] {
		index := strings.Index(rest, part)
		if index < 0 {
			return false
		}
		rest = rest[index+len(part):]
	}

	last := parts[len(parts)-1]
	if anchored {
		return strings.HasSuffix(rest, last)
	}
	return strings.Contains(rest, last)
}

func parseRobots(body, userAgent string) *robotsPolicy {
	type group struct {
		agents []string
		rules  []robotsRule
	}

	var groups []group
	var current *group
	inRules := false

	scanner := bufio.NewScanner(strings.NewReader(body))
	scanner.Buffer(make([]byte, 0, 64*1024), maxRobotsBytes)
	for scanner.Scan() {
		line := scanner.Text()
		if index := strings.IndexByte(line, '#'); index >= 0 {
			line = line[:index]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		directive := strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)

		switch directive {
		case "user-agent":
			if current == nil || inRules {
				groups = append(groups, group{})
				current = &groups[len(groups)-1]
				inRules = false
			}
			if value != "" {
				current.agents = append(current.agents, value)
			}
		case "allow", "disallow":
			if current == nil {
				continue
			}
			inRules = true
			if value == "" {
				continue
			}
			current.rules = append(current.rules, robotsRule{
				allow:   directive == "allow",
				pattern: value,
			})
		}
	}

	policy := &robotsPolicy{}
	specific := false
	for _, candidate := range groups {
		for _, agent := range candidate.agents {
			if !isWildcardAgent(agent) && agentMatches(agent, userAgent) {
				specific = true
			}
		}
	}
	for _, candidate := range groups {
		if groupApplies(candidate.agents, userAgent, specific) {
			policy.rules = append(policy.rules, candidate.rules...)
		}
	}
	return policy
}

func groupApplies(agents []string, userAgent string, specific bool) bool {
	for _, agent := range agents {
		if specific {
			if !isWildcardAgent(agent) && agentMatches(agent, userAgent) {
				return true
			}
			continue
		}
		if isWildcardAgent(agent) {
			return true
		}
	}
	return false
}

func isWildcardAgent(agent string) bool {
	return strings.TrimSpace(agent) == "*"
}

func agentMatches(agent, userAgent string) bool {
	agent = strings.ToLower(strings.TrimSpace(agent))
	userAgent = strings.ToLower(strings.TrimSpace(userAgent))
	if agent == "" || userAgent == "" {
		return false
	}
	return strings.HasPrefix(userAgent, agent)
}
