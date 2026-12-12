package crawl

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"golang.org/x/net/publicsuffix"
)

const trackingParamPrefix = "utm_"

var trackingParams = map[string]struct{}{
	"fbclid":  {},
	"gclid":   {},
	"yclid":   {},
	"mc_cid":  {},
	"mc_eid":  {},
	"ref":     {},
	"ref_src": {},
	"spm":     {},
}

var (
	errMalformedURL      = errors.New("crawl: malformed url")
	errUnsupportedScheme = errors.New("crawl: unsupported url scheme")
	errMissingHost       = errors.New("crawl: url has no host")
)

// Canonicalize resolves raw against base, then removes what must not affect
// identity: the fragment, tracking parameters, default ports, the case of the
// scheme and host, and the trailing slash of a root path. Query parameters that
// remain are sorted so two spellings of one request compare equal.
func Canonicalize(raw, base string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errMalformedURL
	}

	ref, err := url.Parse(raw)
	if err != nil {
		return "", errMalformedURL
	}
	if base != "" {
		baseURL, err := url.Parse(base)
		if err != nil {
			return "", errMalformedURL
		}
		ref = baseURL.ResolveReference(ref)
	}

	scheme := strings.ToLower(ref.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("%w: %q", errUnsupportedScheme, ref.Scheme)
	}
	host := strings.ToLower(strings.TrimSuffix(ref.Hostname(), "."))
	if host == "" {
		return "", errMissingHost
	}

	port := ref.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}

	var builder strings.Builder
	builder.WriteString(scheme)
	builder.WriteString("://")
	if ref.User != nil && ref.User.String() != "" {
		builder.WriteString(ref.User.String())
		builder.WriteString("@")
	}
	builder.WriteString(hostPort(host, port))

	path := ref.EscapedPath()
	if path == "/" {
		path = ""
	}
	builder.WriteString(path)

	query := ref.Query()
	for key := range query {
		if isTrackingParam(key) {
			query.Del(key)
		}
	}
	if encoded := query.Encode(); encoded != "" {
		builder.WriteString("?")
		builder.WriteString(encoded)
	}

	return builder.String(), nil
}

func hostPort(host, port string) string {
	if port != "" {
		return net.JoinHostPort(host, port)
	}
	if strings.Contains(host, ":") {
		return "[" + host + "]"
	}
	return host
}

func isTrackingParam(key string) bool {
	lower := strings.ToLower(key)
	if strings.HasPrefix(lower, trackingParamPrefix) {
		return true
	}
	_, ok := trackingParams[lower]
	return ok
}

// SameSite reports whether two URLs share a registrable domain, so www. and
// blog. on one site count as the same target while neighbouring sites do not.
func SameSite(a, b string) bool {
	domainA, ok := registrableDomain(a)
	if !ok {
		return false
	}
	domainB, ok := registrableDomain(b)
	if !ok {
		return false
	}
	return domainA == domainB
}

func registrableDomain(raw string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" {
		return "", false
	}
	if net.ParseIP(host) != nil {
		return host, true
	}
	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		// localhost and other single-label hosts have no public suffix to strip.
		return host, true
	}
	return domain, true
}
