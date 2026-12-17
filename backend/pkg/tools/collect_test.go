package tools

import (
	"strings"
	"testing"
)

// The corrective message has to survive the executor's return path intact: the
// performer hands that error to the tool-call fixer, which is the agent's one
// chance to resend the call.
func TestCollectResultHandler_ACorrectedCallCarriesTheReasonBack(t *testing.T) {
	t.Parallel()

	var stored CollectResult
	ce := &customExecutor{
		flowID:   45,
		mlp:      &executorMsgLog{},
		tclp:     &executorToolCallLog{},
		replacer: identityReplacer{},
		handlers: map[string]ExecutorHandler{
			CollectResultToolName: CollectResultHandler(t.TempDir(), 45, &stored),
		},
	}

	args := mustJSON(map[string]any{
		"result":   "The GPT-6.2 article was collected.",
		"message":  "Article read.",
		"summary":  "One article about GPT-6.2.",
		"url":      "https://qbitai.com/2026/11/511779.html",
		"keywords": []string{"gpt-6.2"},
		"hot_signals": []map[string]any{{
			"term":       "sense nova 6.9 flash",
			"weight":     0.85,
			"source":     "title of the December feature",
			"source_url": "https://qbitai.com/2026/12/600001.html",
		}},
		"evidence":        []string{"screenshots/flow-45/511779.png"},
		"pages_collected": 1,
	})

	_, err := ce.Execute(t.Context(), 1, "call-1", CollectResultToolName, "", "", args)
	if err == nil {
		t.Fatal("a signal read on another page was accepted through the handler")
	}
	for _, want := range []string{
		"collect_result rejected",
		"sense nova 6.9 flash",
		"https://qbitai.com/2026/11/511779.html",
		"https://qbitai.com/2026/12/600001.html",
		"one payload per page",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the agent's correction %q does not mention %q", err, want)
		}
	}
	if stored.Result != "" {
		t.Error("a rejected payload was stored as the collection result")
	}
}

func TestCollectResultHandler_AcceptsAOnePagePayload(t *testing.T) {
	t.Parallel()

	var stored CollectResult
	ce := &customExecutor{
		flowID:   45,
		mlp:      &executorMsgLog{},
		tclp:     &executorToolCallLog{},
		replacer: identityReplacer{},
		handlers: map[string]ExecutorHandler{
			CollectResultToolName: CollectResultHandler(t.TempDir(), 45, &stored),
		},
	}

	args := mustJSON(map[string]any{
		"result":          "The page was collected.",
		"message":         "Page read.",
		"summary":         "One page.",
		"url":             "https://a.example/news/x",
		"keywords":        []string{"ai chip"},
		"hot_signals":     []map[string]any{{"term": "ai chip", "weight": 0.8, "source": "title", "source_url": "https://a.example/news/x"}},
		"evidence":        []string{"screenshots/flow-45/x.png"},
		"pages_collected": 1,
	})

	result, err := ce.Execute(t.Context(), 1, "call-1", CollectResultToolName, "", "", args)
	if err != nil {
		t.Fatalf("a complete one-page payload was refused: %v", err)
	}
	if result != "collection result successfully processed" {
		t.Errorf("result = %q, want the acknowledgement", result)
	}
	if stored.URL != "https://a.example/news/x" {
		t.Errorf("stored url = %q, want the payload's page", stored.URL)
	}
}
