package multigateway

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/vxcontrol/langchaingo/llms"
)

type verdict int

const (
	// verdictRetryable moves the request to the next gateway.
	verdictRetryable verdict = iota
	// verdictFatal returns immediately: the same request fails the same way on
	// every gateway, so failing over would hide a bad key or model behind another
	// gateway's success.
	verdictFatal
	// verdictCanceled is the caller giving up, not the gateway failing.
	verdictCanceled
)

// vendorStatusPattern matches the text langchaingo's openaiclient emits for a
// non-2xx response. The inner provider surfaces it as a plain error, so the
// status code is only reachable from the message.
var vendorStatusPattern = regexp.MustCompile(`status code: (\d{3})`)

func classify(ctx context.Context, err error) verdict {
	if err == nil {
		return verdictFatal
	}
	if ctx.Err() != nil {
		return verdictCanceled
	}
	if errors.Is(err, context.Canceled) {
		return verdictCanceled
	}

	if status, ok := statusCode(err); ok {
		switch {
		case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
			return verdictRetryable
		case status >= 400 && status < 500:
			return verdictFatal
		default:
			return verdictFatal
		}
	}

	if isTransportError(err) {
		return verdictRetryable
	}

	return verdictFatal
}

func statusCode(err error) (int, bool) {
	var llmErr *llms.Error
	if errors.As(err, &llmErr) {
		switch llmErr.Code {
		case llms.ErrCodeRateLimit:
			return http.StatusTooManyRequests, true
		case llms.ErrCodeProviderUnavailable:
			return http.StatusServiceUnavailable, true
		case llms.ErrCodeAuthentication:
			return http.StatusUnauthorized, true
		case llms.ErrCodeResourceNotFound:
			return http.StatusNotFound, true
		case llms.ErrCodeInvalidRequest:
			return http.StatusBadRequest, true
		}
	}

	match := vendorStatusPattern.FindStringSubmatch(err.Error())
	if match == nil {
		return 0, false
	}

	status, convErr := strconv.Atoi(match[1])
	if convErr != nil {
		return 0, false
	}

	return status, true
}

// isTimeoutError reports a failure caused by a deadline or a transport timeout.
// The caller's own cancellation is not one: dispatch answers that before asking.
func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"i/o timeout",
		"tls handshake timeout",
		"connection timed out",
		"request timeout: api call exceeded deadline",
		"request timeout: network operation exceeded timeout",
		"context deadline exceeded",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}

	return false
}

func isTransportError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EHOSTUNREACH) || errors.Is(err, syscall.ENETUNREACH) ||
		errors.Is(err, syscall.EPIPE) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"connection refused",
		"connection reset",
		"no such host",
		"i/o timeout",
		"dial tcp",
		"tls handshake timeout",
		"connection timed out",
		"broken pipe",
		"network is unreachable",
		"server misbehaving",
		"temporary failure in name resolution",
		// langchaingo's openaiclient strips a transport failure down to one of
		// these fixed strings before returning it, so the net error itself is gone.
		"failed to reach api server",
		"request timeout: api call exceeded deadline",
		"request timeout: network operation exceeded timeout",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}

	return false
}
