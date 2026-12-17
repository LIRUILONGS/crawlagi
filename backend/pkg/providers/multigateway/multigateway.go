// Package multigateway presents a priority-ordered list of OpenAI-compatible
// gateways as one provider. A request that fails retryably moves to the next
// gateway; anything that would fail the same way everywhere returns at once.
package multigateway

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"crawlagi/pkg/providers/pconfig"
	"crawlagi/pkg/providers/provider"
	"crawlagi/pkg/templates"

	"github.com/vxcontrol/langchaingo/llms"
	"github.com/vxcontrol/langchaingo/llms/streaming"
)

const (
	defaultCooldown         = 60 * time.Second
	defaultFailureThreshold = 3
)

// Option customizes the gateway. The provider factory is the only required one:
// the caller supplies it so this package never reimplements the HTTP transport
// and the door's catalogue enrichment reaches every endpoint.
type Option func(*options)

type options struct {
	build     func(Endpoint) (provider.Provider, error)
	now       func() time.Time
	cooldown  time.Duration
	threshold int
}

// WithProviderFactory sets how each Endpoint is turned into an inner provider,
// normally the custom provider's own constructor with the endpoint's URL, key
// and model substituted.
func WithProviderFactory(build func(Endpoint) (provider.Provider, error)) Option {
	return func(o *options) { o.build = build }
}

// WithClock injects the time source so a cooldown can be tested without sleeping.
func WithClock(now func() time.Time) Option {
	return func(o *options) {
		if now != nil {
			o.now = now
		}
	}
}

// WithCooldown sets how long an endpoint is skipped after its consecutive
// failures reach the threshold. A dead gateway must not add its timeout to every
// call while the rest of the pool is healthy.
func WithCooldown(cooldown time.Duration) Option {
	return func(o *options) {
		if cooldown > 0 {
			o.cooldown = cooldown
		}
	}
}

// WithFailureThreshold sets how many consecutive failures put an endpoint into
// cooldown.
func WithFailureThreshold(threshold int) Option {
	return func(o *options) {
		if threshold > 0 {
			o.threshold = threshold
		}
	}
}

type endpointState struct {
	mu        sync.Mutex
	failures  int
	coolUntil time.Time
}

type gateway struct {
	// Provider is the first endpoint that answered with a catalogue; every method
	// outside the calling surface answers for it, so a flow keeps one identity.
	provider.Provider

	endpoints []Endpoint
	providers []provider.Provider
	states    []endpointState
	opts      options
}

// New builds one inner provider per endpoint and returns a provider that fails
// calls over the list in order. A single endpoint is returned unchanged: there is
// nothing to fail over to, and the legacy deployment's behaviour and error text
// must stay identical.
func New(endpoints []Endpoint, opts ...Option) (provider.Provider, error) {
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("multigateway: at least one endpoint is required")
	}

	o := options{
		now:       time.Now,
		cooldown:  defaultCooldown,
		threshold: defaultFailureThreshold,
	}
	for _, opt := range opts {
		opt(&o)
	}
	if o.build == nil {
		return nil, fmt.Errorf("multigateway: a provider factory is required")
	}

	providers := make([]provider.Provider, len(endpoints))
	for i, endpoint := range endpoints {
		if strings.TrimSpace(endpoint.URL) == "" {
			return nil, fmt.Errorf("multigateway: endpoint %d has no URL", i+1)
		}

		inner, err := o.build(endpoint)
		if err != nil {
			return nil, fmt.Errorf("multigateway: building endpoint %s: %w", endpoint.host(), err)
		}
		providers[i] = inner
	}

	if len(providers) == 1 {
		return providers[0], nil
	}

	delegate := providers[0]
	for _, inner := range providers {
		if len(inner.GetModels()) > 0 {
			delegate = inner
			break
		}
	}

	return &gateway{
		Provider:  delegate,
		endpoints: endpoints,
		providers: providers,
		states:    make([]endpointState, len(providers)),
		opts:      o,
	}, nil
}

func (e Endpoint) host() string {
	if parsed, err := url.Parse(e.URL); err == nil && parsed.Host != "" {
		return parsed.Host
	}

	return e.URL
}

func (g *gateway) Call(
	ctx context.Context, opt pconfig.ProviderOptionsType, prompt string,
) (string, error) {
	var answer string
	err := g.dispatch(ctx, func(callCtx context.Context, p provider.Provider) error {
		var callErr error
		answer, callErr = p.Call(callCtx, opt, prompt)
		return callErr
	}, nil)
	if err != nil {
		return "", err
	}

	return answer, nil
}

func (g *gateway) CallEx(
	ctx context.Context,
	opt pconfig.ProviderOptionsType,
	chain []llms.MessageContent,
	streamCb streaming.Callback,
) (*llms.ContentResponse, error) {
	guard := &streamGuard{}
	var response *llms.ContentResponse
	err := g.dispatch(ctx, func(callCtx context.Context, p provider.Provider) error {
		var callErr error
		response, callErr = p.CallEx(callCtx, opt, chain, guard.wrap(streamCb))
		return callErr
	}, guard.emitted)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (g *gateway) CallWithTools(
	ctx context.Context,
	opt pconfig.ProviderOptionsType,
	chain []llms.MessageContent,
	tools []llms.Tool,
	streamCb streaming.Callback,
) (*llms.ContentResponse, error) {
	guard := &streamGuard{}
	var response *llms.ContentResponse
	err := g.dispatch(ctx, func(callCtx context.Context, p provider.Provider) error {
		var callErr error
		response, callErr = p.CallWithTools(callCtx, opt, chain, tools, guard.wrap(streamCb))
		return callErr
	}, guard.emitted)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (g *gateway) CallWithExtraOptions(
	ctx context.Context,
	opt pconfig.ProviderOptionsType,
	chain []llms.MessageContent,
	tools []llms.Tool,
	streamCb streaming.Callback,
	extra ...llms.CallOption,
) (*llms.ContentResponse, error) {
	guard := &streamGuard{}
	var response *llms.ContentResponse
	err := g.dispatch(ctx, func(callCtx context.Context, p provider.Provider) error {
		var callErr error
		response, callErr = p.CallWithExtraOptions(callCtx, opt, chain, tools, guard.wrap(streamCb), extra...)
		return callErr
	}, guard.emitted)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// GetToolCallIDTemplate is detected by calling the model when a flow is created,
// so it needs the same failover as a normal call or a down first gateway fails
// creation before any agent could run.
func (g *gateway) GetToolCallIDTemplate(
	ctx context.Context, prompter templates.Prompter,
) (string, error) {
	var template string
	err := g.dispatch(ctx, func(callCtx context.Context, p provider.Provider) error {
		var callErr error
		template, callErr = p.GetToolCallIDTemplate(callCtx, prompter)
		return callErr
	}, nil)
	if err != nil {
		return "", err
	}

	return template, nil
}

type outcome struct {
	host string
	err  error
}

// dispatch walks the endpoints in configured order. streamed reports whether the
// failed attempt already delivered a chunk to the caller; if so the error is
// final, because repeating the request elsewhere would duplicate the output.
//
// Every attempt derives its context from the caller's, never from the previous
// attempt: a timeout on one gateway must not shorten the deadline left for the
// next. The wrapper is told to make one attempt, so a 429 reaches this loop
// instead of being retried against the same rate-limited gateway.
func (g *gateway) dispatch(
	ctx context.Context, call func(context.Context, provider.Provider) error, streamed func() bool,
) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	cooling := make([]bool, len(g.providers))
	anyAvailable := false
	for i := range g.providers {
		cooling[i] = !g.available(i)
		if !cooling[i] {
			anyAvailable = true
		}
	}

	outcomes := make([]outcome, 0, len(g.providers))
	for i, inner := range g.providers {
		if anyAvailable && cooling[i] {
			outcomes = append(outcomes, outcome{g.endpoints[i].host(), errCoolingDown})
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := call(provider.WithRateLimitAttempts(ctx, 1), inner)
		if err == nil {
			g.recordSuccess(i)
			return nil
		}
		if streamed != nil && streamed() {
			g.recordFailure(i)
			return err
		}

		switch classify(ctx, err) {
		case verdictCanceled:
			return err
		case verdictFatal:
			g.recordFailure(i)
			return fmt.Errorf("endpoint %s refused the request: %w", g.endpoints[i].host(), err)
		case verdictRetryable:
			// A hung endpoint has already cost a full timeout; parking it now keeps
			// the next call from paying that cost twice more before the threshold.
			if isTimeoutError(err) {
				g.recordTimeout(i)
			} else {
				g.recordFailure(i)
			}
			outcomes = append(outcomes, outcome{g.endpoints[i].host(), err})
		}
	}

	return failedEveryEndpoint(outcomes)
}

var errCoolingDown = errors.New("skipped, cooling down after repeated failures")

func failedEveryEndpoint(outcomes []outcome) error {
	var builder strings.Builder
	builder.WriteString("every LLM gateway failed")

	for _, failed := range outcomes {
		fmt.Fprintf(&builder, "; %s: %v", failed.host, failed.err)
	}

	return errors.New(builder.String())
}

func (g *gateway) available(i int) bool {
	state := &g.states[i]
	state.mu.Lock()
	defer state.mu.Unlock()

	return !g.opts.now().Before(state.coolUntil)
}

func (g *gateway) recordSuccess(i int) {
	state := &g.states[i]
	state.mu.Lock()
	defer state.mu.Unlock()

	state.failures = 0
	state.coolUntil = time.Time{}
}

func (g *gateway) recordFailure(i int) {
	state := &g.states[i]
	state.mu.Lock()
	defer state.mu.Unlock()

	state.failures++
	if state.failures >= g.opts.threshold {
		state.coolUntil = g.opts.now().Add(g.opts.cooldown)
		state.failures = 0
	}
}

// recordTimeout parks the endpoint at once. A timeout already wasted one full
// HTTP timeout, so waiting for two more would turn one slow call into three.
func (g *gateway) recordTimeout(i int) {
	state := &g.states[i]
	state.mu.Lock()
	defer state.mu.Unlock()

	state.failures = 0
	state.coolUntil = g.opts.now().Add(g.opts.cooldown)
}

type streamGuard struct {
	mu   sync.Mutex
	seen bool
}

func (s *streamGuard) wrap(callback streaming.Callback) streaming.Callback {
	if callback == nil {
		return nil
	}

	return func(ctx context.Context, chunk streaming.Chunk) error {
		s.mu.Lock()
		s.seen = true
		s.mu.Unlock()

		return callback(ctx, chunk)
	}
}

func (s *streamGuard) emitted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.seen
}
