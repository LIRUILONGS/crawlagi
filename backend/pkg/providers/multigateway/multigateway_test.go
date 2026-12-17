package multigateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"crawlagi/pkg/config"
	"crawlagi/pkg/providers/custom"
	"crawlagi/pkg/providers/pconfig"
	"crawlagi/pkg/providers/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vxcontrol/langchaingo/llms"
)

const testModel = "deepseek-v4-flash"

// gatewayServer answers the model listing the custom door performs at build time
// and counts only the calls under test (chat/completions).
type gatewayServer struct {
	*httptest.Server

	mu     sync.Mutex
	status int
	chats  int
}

func newGatewayServer(t *testing.T, status int) *gatewayServer {
	t.Helper()

	server := &gatewayServer{status: status}
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)

		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"object":"list","data":[{"id":"`+testModel+`"}]}`)
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			server.mu.Lock()
			server.chats++
			status := server.status
			server.mu.Unlock()

			if status != http.StatusOK {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, `{"error":{"message":"gateway refused"}}`)

				return
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"1","object":"chat.completion","created":1,"model":"`+testModel+
				`","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],`+
				`"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func (s *gatewayServer) endpoint() Endpoint {
	return Endpoint{URL: s.URL, Key: "sk-test", Model: testModel}
}

func (s *gatewayServer) host() string {
	return strings.TrimPrefix(s.URL, "http://")
}

func (s *gatewayServer) chatCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.chats
}

func endpointFactory(t *testing.T) func(Endpoint) (provider.Provider, error) {
	t.Helper()

	return func(endpoint Endpoint) (provider.Provider, error) {
		cfg := &config.Config{
			LLMServerURL:      endpoint.URL,
			LLMServerKey:      endpoint.Key,
			LLMServerModel:    endpoint.Model,
			HTTPClientTimeout: 5,
		}
		providerConfig, err := custom.DefaultProviderConfig(cfg)
		if err != nil {
			return nil, err
		}

		return custom.New(cfg, provider.DefaultProviderNameCustom, providerConfig, nil)
	}
}

func newGateway(t *testing.T, endpoints []Endpoint, options ...Option) provider.Provider {
	t.Helper()

	all := append([]Option{WithProviderFactory(endpointFactory(t))}, options...)
	gateway, err := New(endpoints, all...)
	require.NoError(t, err)

	return gateway
}

// countingProvider is an inner provider with no transport: it answers or fails
// on command and records how many calls reached it.
type countingProvider struct {
	provider.Provider

	mu     sync.Mutex
	calls  int
	err    error
	answer string
}

func (p *countingProvider) GetModels() pconfig.ModelsConfig { return nil }

func (p *countingProvider) Call(_ context.Context, _ pconfig.ProviderOptionsType, _ string) (string, error) {
	p.mu.Lock()
	p.calls++
	err, answer := p.err, p.answer
	p.mu.Unlock()

	if err != nil {
		return "", err
	}

	return answer, nil
}

func (p *countingProvider) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.calls
}

func fakeFactory(t *testing.T, byURL map[string]provider.Provider) func(Endpoint) (provider.Provider, error) {
	t.Helper()

	return func(endpoint Endpoint) (provider.Provider, error) {
		inner, ok := byURL[endpoint.URL]
		require.True(t, ok, "no provider for %s", endpoint.URL)

		return inner, nil
	}
}

func TestMultigateway_Call_FailsOverOnRateLimitAfterOneAttempt(t *testing.T) {
	t.Parallel()

	primary := newGatewayServer(t, http.StatusTooManyRequests)
	secondary := newGatewayServer(t, http.StatusOK)

	gateway := newGateway(t, []Endpoint{primary.endpoint(), secondary.endpoint()})

	start := time.Now()
	answer, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Equal(t, "ok", answer)
	assert.Equal(t, 1, primary.chatCount(), "a 429 reaches the failover after exactly one request to the primary")
	assert.Equal(t, 1, secondary.chatCount())
	assert.Less(t, elapsed, provider.TooManyRequestsRetryDelay,
		"the wrapper must not sleep before handing the 429 to the failover layer")
}

func TestMultigateway_Call_ParksATimedOutGatewayImmediately(t *testing.T) {
	t.Parallel()

	primary := &countingProvider{err: context.DeadlineExceeded}
	secondary := &countingProvider{answer: "secondary-ok"}

	now := time.Now()
	gateway, err := New(
		[]Endpoint{{URL: "http://primary"}, {URL: "http://secondary"}},
		WithProviderFactory(fakeFactory(t, map[string]provider.Provider{
			"http://primary":   primary,
			"http://secondary": secondary,
		})),
		WithClock(func() time.Time { return now }),
		WithCooldown(time.Minute),
		WithFailureThreshold(3),
	)
	require.NoError(t, err)

	answer, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, "secondary-ok", answer, "the first call still returns the secondary's answer")
	assert.Equal(t, 1, primary.callCount())

	_, err = gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, 1, primary.callCount(), "a timeout parks the endpoint after a single attempt")
}

func TestMultigateway_New_RequiresEndpointsAndAFactory(t *testing.T) {
	t.Parallel()

	_, err := New(nil)
	require.Error(t, err)

	_, err = New([]Endpoint{{URL: "http://gw"}})
	require.Error(t, err, "a factory is required")
}

func TestMultigateway_Call_FailsOverOnServerError(t *testing.T) {
	t.Parallel()

	first := newGatewayServer(t, http.StatusInternalServerError)
	second := newGatewayServer(t, http.StatusOK)

	gateway := newGateway(t, []Endpoint{first.endpoint(), second.endpoint()})

	answer, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, "ok", answer)
	assert.Equal(t, 1, first.chatCount(), "the failing gateway is tried once")
	assert.Equal(t, 1, second.chatCount(), "the next gateway answers exactly once")
}

func TestMultigateway_CallEx_FailsOverOnServerError(t *testing.T) {
	t.Parallel()

	first := newGatewayServer(t, http.StatusInternalServerError)
	second := newGatewayServer(t, http.StatusOK)

	gateway := newGateway(t, []Endpoint{first.endpoint(), second.endpoint()})

	response, err := gateway.CallEx(context.Background(), pconfig.OptionsTypeSimple,
		[]llms.MessageContent{llms.TextParts(llms.ChatMessageTypeHuman, "hi")}, nil)
	require.NoError(t, err)
	require.Len(t, response.Choices, 1)
	assert.Equal(t, "ok", response.Choices[0].Content)
	assert.Equal(t, 1, first.chatCount())
	assert.Equal(t, 1, second.chatCount())
}

func TestMultigateway_Call_FailsOverWhenTheFirstGatewayIsUnreachable(t *testing.T) {
	t.Parallel()

	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closed.URL
	closed.Close()

	second := newGatewayServer(t, http.StatusOK)

	gateway := newGateway(t, []Endpoint{
		{URL: closedURL, Key: "sk-test", Model: testModel},
		second.endpoint(),
	})

	answer, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, "ok", answer)
	assert.Equal(t, 1, second.chatCount())
}

func TestMultigateway_Call_DoesNotFailOverOnAnAuthenticationError(t *testing.T) {
	t.Parallel()

	first := newGatewayServer(t, http.StatusUnauthorized)
	second := newGatewayServer(t, http.StatusOK)

	gateway := newGateway(t, []Endpoint{first.endpoint(), second.endpoint()})

	_, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.Error(t, err)
	assert.Contains(t, err.Error(), first.host(), "the error must name the gateway that refused the key")
	assert.Contains(t, err.Error(), "401")
	assert.Equal(t, 1, first.chatCount())
	assert.Zero(t, second.chatCount(), "an authentication error is fatal and must not fail over")
}

func TestMultigateway_Call_ReportsEveryGatewayOutcomeInOrder(t *testing.T) {
	t.Parallel()

	first := newGatewayServer(t, http.StatusInternalServerError)
	second := newGatewayServer(t, http.StatusInternalServerError)

	gateway := newGateway(t, []Endpoint{first.endpoint(), second.endpoint()})

	_, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.Error(t, err)

	message := err.Error()
	assert.Contains(t, message, first.host())
	assert.Contains(t, message, second.host())
	assert.Less(t, strings.Index(message, first.host()), strings.Index(message, second.host()),
		"outcomes must keep configuration order")
	assert.Equal(t, 2, strings.Count(message, "500"), "each outcome carries its status")
	assert.Equal(t, 1, first.chatCount())
	assert.Equal(t, 1, second.chatCount())
}

func TestMultigateway_Call_CoolsDownARepeatedlyFailingGateway(t *testing.T) {
	t.Parallel()

	first := newGatewayServer(t, http.StatusInternalServerError)
	second := newGatewayServer(t, http.StatusOK)

	now := time.Now()
	gateway := newGateway(t, []Endpoint{first.endpoint(), second.endpoint()},
		WithClock(func() time.Time { return now }),
		WithCooldown(time.Minute),
		WithFailureThreshold(3),
	)

	for i := 1; i <= 2; i++ {
		_, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
		require.NoError(t, err)
	}
	require.Equal(t, 2, first.chatCount(), "two failures keep the endpoint in rotation")

	// The third consecutive failure is still attempted, then parks the endpoint.
	_, err := gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	require.Equal(t, 3, first.chatCount(), "the third consecutive failure is still tried")

	// The fourth call skips the cooling gateway instead of paying its failure again.
	_, err = gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, 3, first.chatCount(), "a cooling endpoint must not receive the fourth call")
	assert.Equal(t, 4, second.chatCount())

	// After the window passes the endpoint is probed again.
	now = now.Add(time.Minute + time.Second)
	_, err = gateway.Call(context.Background(), pconfig.OptionsTypeSimple, "hi")
	require.NoError(t, err)
	assert.Equal(t, 4, first.chatCount(), "the endpoint is tried again after its cooldown")
}

func TestMultigateway_Call_SingleEndpointIsReturnedUnchanged(t *testing.T) {
	t.Parallel()

	server := newGatewayServer(t, http.StatusOK)

	inner, err := endpointFactory(t)(server.endpoint())
	require.NoError(t, err)

	got, err := New([]Endpoint{server.endpoint()}, WithProviderFactory(func(Endpoint) (provider.Provider, error) {
		return inner, nil
	}))
	require.NoError(t, err)

	assert.Same(t, inner, got, "one endpoint needs no failover wrapper")
}
