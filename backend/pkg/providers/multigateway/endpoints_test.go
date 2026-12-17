package multigateway

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMultigateway_EndpointsFromLists_ReusesTheLastEntryAndFallsBackToTheSingleEndpoint(t *testing.T) {
	t.Parallel()

	t.Run("two URLs share one key and one model", func(t *testing.T) {
		got := EndpointsFromLists(
			[]string{"http://gw1:8904/v1", "http://gw2:8904/v1"},
			[]string{"sk-a"},
			[]string{"deepseek-v4-flash"},
			"", "", "",
		)

		assert.Equal(t, []Endpoint{
			{URL: "http://gw1:8904/v1", Key: "sk-a", Model: "deepseek-v4-flash"},
			{URL: "http://gw2:8904/v1", Key: "sk-a", Model: "deepseek-v4-flash"},
		}, got)
	})

	t.Run("an empty URLS list builds the single legacy endpoint", func(t *testing.T) {
		got := EndpointsFromLists(
			nil, nil, nil,
			"http://single:8904/v1", "sk-single", "single-model",
		)

		assert.Equal(t, []Endpoint{{
			URL:   "http://single:8904/v1",
			Key:   "sk-single",
			Model: "single-model",
		}}, got)
	})

	t.Run("blank entries are ignored rather than becoming an endpoint", func(t *testing.T) {
		got := EndpointsFromLists(
			[]string{"", "  "},
			[]string{""},
			[]string{""},
			"http://single:8904/v1", "sk-single", "single-model",
		)

		assert.Equal(t, []Endpoint{{
			URL:   "http://single:8904/v1",
			Key:   "sk-single",
			Model: "single-model",
		}}, got)
	})

	t.Run("no URL at all yields no endpoint", func(t *testing.T) {
		assert.Empty(t, EndpointsFromLists(nil, nil, nil, "", "", ""))
	})
}
