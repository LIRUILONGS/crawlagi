package multigateway

import "strings"

// Endpoint is one gateway in priority order: position i of LLM_SERVER_URLS,
// LLM_SERVER_KEYS and LLM_SERVER_MODELS belong together.
type Endpoint struct {
	URL   string
	Key   string
	Model string
}

// EndpointsFromLists expands the multi-gateway environment lists into endpoints.
// KEYS and MODELS may be shorter than URLS, in which case the last entry is
// reused; an empty KEYS or MODELS list falls back to the single-endpoint value.
// An empty URLS list produces the single legacy endpoint, so a deployment that
// never adopted the list form keeps behaving exactly as before.
func EndpointsFromLists(urls, keys, models []string, singleURL, singleKey, singleModel string) []Endpoint {
	urls = compact(urls)
	keys = compact(keys)
	models = compact(models)

	if len(urls) == 0 {
		if trimmedURL := strings.TrimSpace(singleURL); trimmedURL != "" {
			return []Endpoint{{
				URL:   trimmedURL,
				Key:   strings.TrimSpace(singleKey),
				Model: strings.TrimSpace(singleModel),
			}}
		}

		return nil
	}

	endpoints := make([]Endpoint, len(urls))
	for i, url := range urls {
		endpoints[i] = Endpoint{
			URL:   url,
			Key:   valueAt(keys, i, singleKey),
			Model: valueAt(models, i, singleModel),
		}
	}

	return endpoints
}

func valueAt(list []string, i int, fallback string) string {
	switch {
	case i < len(list):
		return list[i]
	case len(list) > 0:
		return list[len(list)-1]
	default:
		return strings.TrimSpace(fallback)
	}
}

func compact(values []string) []string {
	compacted := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			compacted = append(compacted, trimmed)
		}
	}

	return compacted
}
