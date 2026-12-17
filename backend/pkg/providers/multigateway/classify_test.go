package multigateway

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMultigateway_Classify_MapsFailuresToRetryFatalOrCanceled(t *testing.T) {
	t.Parallel()

	statusError := func(status int) error {
		return fmt.Errorf("API returned unexpected status code: %d: boom", status)
	}
	timeout := &url.Error{Op: "Post", URL: "http://gw", Err: context.DeadlineExceeded}
	refused := &url.Error{Op: "Post", URL: "http://gw", Err: syscall.ECONNREFUSED}
	dns := &url.Error{Op: "Post", URL: "http://gw", Err: &net.DNSError{Err: "no such host", Name: "gw"}}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	expiredCtx, expire := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer expire()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want verdict
	}{
		{"HTTP 500", context.Background(), statusError(500), verdictRetryable},
		{"HTTP 502", context.Background(), statusError(502), verdictRetryable},
		{"HTTP 503", context.Background(), statusError(503), verdictRetryable},
		{"HTTP 429", context.Background(), statusError(429), verdictRetryable},
		{"HTTP 408", context.Background(), statusError(408), verdictRetryable},
		{"HTTP 400", context.Background(), statusError(400), verdictFatal},
		{"HTTP 401", context.Background(), statusError(401), verdictFatal},
		{"HTTP 403", context.Background(), statusError(403), verdictFatal},
		{"HTTP 404", context.Background(), statusError(404), verdictFatal},
		{"HTTP 422", context.Background(), statusError(422), verdictFatal},
		{"connection refused", context.Background(), refused, verdictRetryable},
		{"a transport failure langchaingo sanitized", context.Background(),
			errors.New("network error: failed to reach API server"), verdictRetryable},
		{"a sanitized request timeout", context.Background(),
			errors.New("request timeout: API call exceeded deadline"), verdictRetryable},
		{"DNS failure", context.Background(), dns, verdictRetryable},
		{"client timeout", context.Background(), timeout, verdictRetryable},
		{"a deadline the caller did not set", context.Background(), context.DeadlineExceeded, verdictRetryable},
		{"a context the caller canceled", canceledCtx, errors.New("anything"), verdictCanceled},
		{"a context the caller's deadline expired", expiredCtx, errors.New("anything"), verdictCanceled},
		{"an unknown error", context.Background(), errors.New("boom"), verdictFatal},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, classify(test.ctx, test.err))
		})
	}
}

func TestMultigateway_IsTimeoutError_DetectsAttemptDeadlinesOnly(t *testing.T) {
	t.Parallel()

	timedOut := &url.Error{Op: "Post", URL: "http://gw", Err: context.DeadlineExceeded}
	refused := &url.Error{Op: "Post", URL: "http://gw", Err: syscall.ECONNREFUSED}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"an HTTP client timeout", timedOut, true},
		{"a sanitized request timeout", errors.New("request timeout: API call exceeded deadline"), true},
		{"the attempt deadline itself", context.DeadlineExceeded, true},
		{"a connection refused is not a timeout", refused, false},
		{"a 500 is not a timeout", errors.New("API returned unexpected status code: 500: boom"), false},
		{"no error", nil, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, isTimeoutError(test.err))
		})
	}
}
