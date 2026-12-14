package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"crawlagi/pkg/tools"
)

func TestCrawlprobe_Summary_ContractShape(t *testing.T) {
	started := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	tr := &transcript{
		Verdict: verdict{
			FirstTool:    "crawl",
			CrawlCalls:   2,
			Turns:        4,
			Deviations:   3,
			GateRefusals: 1,
			Keywords:     3,
		},
		CollectResult: &tools.CollectResult{PagesCollected: 5},
		PayloadIssues: []string{"summary is empty"},
		ExitCode:      exitOK,
	}

	summary := newRunSummary(tr, runMeta{
		model:        "deepseek-v4-flash",
		prompt:       "eval/prompts/v2-compact-exit.tmpl",
		promptSHA256: "abc123",
		target:       "http://127.0.0.1:8099/",
		started:      started,
		duration:     1500 * time.Millisecond,
	})

	blob, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(blob, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	want := map[string]any{
		"model":           "deepseek-v4-flash",
		"prompt":          "eval/prompts/v2-compact-exit.tmpl",
		"prompt_sha256":   "abc123",
		"target":          "http://127.0.0.1:8099/",
		"exit":            float64(exitOK),
		"first_tool":      "crawl",
		"crawl_calls":     float64(2),
		"turns":           float64(4),
		"deviations":      float64(3),
		"gate_refusals":   float64(1),
		"keywords":        float64(3),
		"payload_issues":  []any{"summary is empty"},
		"pages_collected": float64(5),
		"duration_s":      1.5,
		"started_at":      "2026-02-03T04:05:06Z",
	}

	if len(decoded) != len(want) {
		t.Fatalf("summary has %d keys, want %d: %v", len(decoded), len(want), decoded)
	}
	for key, wantValue := range want {
		gotValue, ok := decoded[key]
		if !ok {
			t.Fatalf("summary is missing key %q", key)
		}
		if !reflect.DeepEqual(gotValue, wantValue) {
			t.Fatalf("summary[%q] = %#v, want %#v", key, gotValue, wantValue)
		}
	}
}

func TestCrawlprobe_Summary_NilPayloadIssuesAreAnEmptyList(t *testing.T) {
	summary := newRunSummary(&transcript{ExitCode: exitNoCrawl}, runMeta{})
	if summary.PayloadIssues == nil {
		t.Fatal("PayloadIssues is nil, want an empty slice so JSON carries []")
	}

	blob, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if want := `"payload_issues":[]`; !strings.Contains(string(blob), want) {
		t.Fatalf("summary JSON = %s, want containing %s", blob, want)
	}
}

func TestCrawlprobe_Summary_ExitMirrorsVerdict(t *testing.T) {
	tests := []struct {
		name string
		v    verdict
		want int
	}{
		{
			name: "no crawl call maps to exit 3",
			v:    verdict{Turns: 3},
			want: exitNoCrawl,
		},
		{
			name: "successful crawl without collect_result maps to exit 2",
			v:    verdict{CrawlCalls: 1, CrawlSucceeded: true, Turns: 3},
			want: exitUnfinished,
		},
		{
			name: "crawl and collect_result map to exit 0",
			v:    verdict{CrawlCalls: 1, CrawlSucceeded: true, CollectResult: true, Turns: 4},
			want: exitOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tr := &transcript{Verdict: test.v}
			tr.ExitCode = test.v.exitCode()

			summary := newRunSummary(tr, runMeta{})
			if summary.Exit != test.want {
				t.Fatalf("summary exit = %d, want %d", summary.Exit, test.want)
			}
		})
	}
}

func TestCrawlprobe_Summary_ObjectForOneRunArrayForRepeats(t *testing.T) {
	dir := t.TempDir()
	onePath := filepath.Join(dir, "one.json")
	manyPath := filepath.Join(dir, "many.json")

	if err := writeSummary(onePath, []runSummary{{Model: "m"}}, 1); err != nil {
		t.Fatalf("writeSummary(one) error = %v", err)
	}
	if err := writeSummary(manyPath, []runSummary{{Model: "m"}, {Model: "m"}}, 2); err != nil {
		t.Fatalf("writeSummary(many) error = %v", err)
	}

	var one any
	blob, err := os.ReadFile(onePath)
	if err != nil {
		t.Fatalf("ReadFile(one) error = %v", err)
	}
	if err := json.Unmarshal(blob, &one); err != nil {
		t.Fatalf("Unmarshal(one) error = %v", err)
	}
	if _, ok := one.(map[string]any); !ok {
		t.Fatalf("-summary with one run = %#v, want a JSON object", one)
	}

	var many any
	blob, err = os.ReadFile(manyPath)
	if err != nil {
		t.Fatalf("ReadFile(many) error = %v", err)
	}
	if err := json.Unmarshal(blob, &many); err != nil {
		t.Fatalf("Unmarshal(many) error = %v", err)
	}
	if _, ok := many.([]any); !ok {
		t.Fatalf("-summary with repeated runs = %#v, want a JSON array", many)
	}
}
