package providers

import (
	"crawlagi/pkg/config"
	"crawlagi/pkg/providers/anthropic"
	"crawlagi/pkg/providers/bedrock"
	"crawlagi/pkg/providers/custom"
	"crawlagi/pkg/providers/deepseek"
	"crawlagi/pkg/providers/gemini"
	"crawlagi/pkg/providers/glm"
	"crawlagi/pkg/providers/kimi"
	"crawlagi/pkg/providers/minimax"
	"crawlagi/pkg/providers/mistral"
	"crawlagi/pkg/providers/multigateway"
	"crawlagi/pkg/providers/ollama"
	"crawlagi/pkg/providers/openai"
	"crawlagi/pkg/providers/pconfig"
	"crawlagi/pkg/providers/provider"
	"crawlagi/pkg/providers/qwen"
	"crawlagi/pkg/providers/xai"
)

// registryEntry describes how to construct one provider type. It absorbs the
// small per-provider variance — which constructors take *config.Config and the
// credential gating — so the controller can wire every provider in one loop.
type registryEntry struct {
	Type        provider.ProviderType
	Name        provider.ProviderName
	Enabled     func(*config.Config) bool
	NewConfig   func(*config.Config) (*pconfig.ProviderConfig, error)
	New         func(*config.Config, provider.ProviderName, *pconfig.ProviderConfig) (provider.Provider, error)
	BuildConfig func(*config.Config, []byte) (*pconfig.ProviderConfig, error)
}

// ignoreConfig adapts a no-argument default-config loader to the registry signature.
func ignoreConfig(
	fn func() (*pconfig.ProviderConfig, error),
) func(*config.Config) (*pconfig.ProviderConfig, error) {
	return func(*config.Config) (*pconfig.ProviderConfig, error) { return fn() }
}

// fromData adapts a []byte-only config builder to the registry signature.
func fromData(
	fn func([]byte) (*pconfig.ProviderConfig, error),
) func(*config.Config, []byte) (*pconfig.ProviderConfig, error) {
	return func(_ *config.Config, data []byte) (*pconfig.ProviderConfig, error) { return fn(data) }
}

var providerRegistry = []registryEntry{
	{
		Type:        provider.ProviderOpenAI,
		Name:        provider.DefaultProviderNameOpenAI,
		Enabled:     func(c *config.Config) bool { return c.OpenAIKey != "" },
		NewConfig:   ignoreConfig(openai.DefaultProviderConfig),
		New:         openai.New,
		BuildConfig: fromData(openai.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderAnthropic,
		Name:        provider.DefaultProviderNameAnthropic,
		Enabled:     anthropic.Configured,
		NewConfig:   ignoreConfig(anthropic.DefaultProviderConfig),
		New:         anthropic.New,
		BuildConfig: fromData(anthropic.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderGemini,
		Name:        provider.DefaultProviderNameGemini,
		Enabled:     func(c *config.Config) bool { return c.GeminiAPIKey != "" },
		NewConfig:   ignoreConfig(gemini.DefaultProviderConfig),
		New:         gemini.New,
		BuildConfig: fromData(gemini.BuildProviderConfig),
	},
	{
		Type: provider.ProviderBedrock,
		Name: provider.DefaultProviderNameBedrock,
		// Bedrock accepts default AWS SDK auth, a bearer token, or static credentials.
		Enabled: func(c *config.Config) bool {
			return c.BedrockDefaultAuth || c.BedrockBearerToken != "" ||
				(c.BedrockAccessKey != "" && c.BedrockSecretKey != "")
		},
		NewConfig:   bedrock.DefaultProviderConfig,
		New:         bedrock.New,
		BuildConfig: fromData(bedrock.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderOllama,
		Name:        provider.DefaultProviderNameOllama,
		Enabled:     func(c *config.Config) bool { return c.OllamaServerURL != "" },
		NewConfig:   ollama.DefaultProviderConfig,
		New:         ollama.New,
		BuildConfig: ollama.BuildProviderConfig,
	},
	{
		Type: provider.ProviderCustom,
		Name: provider.DefaultProviderNameCustom,
		Enabled: func(c *config.Config) bool {
			if len(c.LLMServerURLsList()) > 0 {
				hasKey := len(c.LLMServerKeysList()) > 0 || c.LLMServerKey != ""
				hasModel := len(c.LLMServerModelsList()) > 0 ||
					c.LLMServerModel != "" || c.LLMServerConfig != ""

				return hasKey && hasModel
			}

			return c.LLMServerURL != "" && c.LLMServerKey != "" &&
				(c.LLMServerModel != "" || c.LLMServerConfig != "")
		},
		NewConfig:   custom.DefaultProviderConfig,
		New:         newCustomProvider,
		BuildConfig: custom.BuildProviderConfig,
	},
	{
		Type:        provider.ProviderDeepSeek,
		Name:        provider.DefaultProviderNameDeepSeek,
		Enabled:     func(c *config.Config) bool { return c.DeepSeekAPIKey != "" },
		NewConfig:   ignoreConfig(deepseek.DefaultProviderConfig),
		New:         deepseek.New,
		BuildConfig: fromData(deepseek.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderGLM,
		Name:        provider.DefaultProviderNameGLM,
		Enabled:     func(c *config.Config) bool { return c.GLMAPIKey != "" },
		NewConfig:   ignoreConfig(glm.DefaultProviderConfig),
		New:         glm.New,
		BuildConfig: fromData(glm.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderMistral,
		Name:        provider.DefaultProviderNameMistral,
		Enabled:     func(c *config.Config) bool { return c.MistralAPIKey != "" },
		NewConfig:   ignoreConfig(mistral.DefaultProviderConfig),
		New:         mistral.New,
		BuildConfig: fromData(mistral.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderXAI,
		Name:        provider.DefaultProviderNameXAI,
		Enabled:     func(c *config.Config) bool { return c.XAIAPIKey != "" },
		NewConfig:   ignoreConfig(xai.DefaultProviderConfig),
		New:         xai.New,
		BuildConfig: fromData(xai.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderKimi,
		Name:        provider.DefaultProviderNameKimi,
		Enabled:     func(c *config.Config) bool { return c.KimiAPIKey != "" },
		NewConfig:   ignoreConfig(kimi.DefaultProviderConfig),
		New:         kimi.New,
		BuildConfig: fromData(kimi.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderQwen,
		Name:        provider.DefaultProviderNameQwen,
		Enabled:     func(c *config.Config) bool { return c.QwenAPIKey != "" },
		NewConfig:   ignoreConfig(qwen.DefaultProviderConfig),
		New:         qwen.New,
		BuildConfig: fromData(qwen.BuildProviderConfig),
	},
	{
		Type:        provider.ProviderMiniMax,
		Name:        provider.DefaultProviderNameMiniMax,
		Enabled:     func(c *config.Config) bool { return c.MiniMaxAPIKey != "" },
		NewConfig:   ignoreConfig(minimax.DefaultProviderConfig),
		New:         minimax.New,
		BuildConfig: fromData(minimax.BuildProviderConfig),
	},
}

func entryForType(t provider.ProviderType) (registryEntry, bool) {
	for _, e := range providerRegistry {
		if e.Type == t {
			return e, true
		}
	}
	return registryEntry{}, false
}

// customEndpoints assembles the priority-ordered gateways from the environment.
// An empty LLM_SERVER_URLS collapses to the single-URL form so a deployment that
// only sets the legacy variables keeps exactly one endpoint.
func customEndpoints(cfg *config.Config) []multigateway.Endpoint {
	return multigateway.EndpointsFromLists(
		cfg.LLMServerURLsList(),
		cfg.LLMServerKeysList(),
		cfg.LLMServerModelsList(),
		cfg.LLMServerURL,
		cfg.LLMServerKey,
		cfg.LLMServerModel,
	)
}

func newCustomProvider(
	cfg *config.Config,
	name provider.ProviderName,
	pc *pconfig.ProviderConfig,
) (provider.Provider, error) {
	return multigateway.New(customEndpoints(cfg), multigateway.WithProviderFactory(
		func(endpoint multigateway.Endpoint) (provider.Provider, error) {
			// The custom door reads the endpoint from the config, so each inner
			// provider gets a copy with its own URL, key and model substituted.
			endpointCfg := *cfg
			endpointCfg.LLMServerURL = endpoint.URL
			endpointCfg.LLMServerKey = endpoint.Key
			endpointCfg.LLMServerModel = endpoint.Model

			return custom.New(&endpointCfg, name, pc, EnrichCatalogCapabilities)
		},
	))
}

// EnabledDefaultProviderTypes reports the built-in (environment-configured)
func EnabledDefaultProviderTypes(cfg *config.Config) []string {
	types := make([]string, 0, len(providerRegistry))
	for _, e := range providerRegistry {
		if e.Enabled(cfg) {
			types = append(types, string(e.Type))
		}
	}
	return types
}
