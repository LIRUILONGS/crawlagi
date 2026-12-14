package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"crawlagi/pkg/tools"

	"github.com/vxcontrol/langchaingo/llms"
)

func TestCrawlprobe_Tools_SelectsCrawlerSet(t *testing.T) {
	definitions := func() map[string]llms.FunctionDefinition {
		all := make(map[string]llms.FunctionDefinition)
		for _, name := range crawlerToolNames {
			all[name] = llms.FunctionDefinition{Name: name}
		}
		all[tools.BrowserToolName] = llms.FunctionDefinition{Name: tools.BrowserToolName}
		all[tools.FinalyToolName] = llms.FunctionDefinition{Name: tools.FinalyToolName}
		return all
	}

	without := func(drop string) map[string]llms.FunctionDefinition {
		all := definitions()
		delete(all, drop)
		return all
	}

	tests := []struct {
		name        string
		definitions map[string]llms.FunctionDefinition
		want        []string
		wantErr     string
	}{
		{
			name:        "crawler tools in executor order and nothing else",
			definitions: definitions(),
			want:        crawlerToolNames,
		},
		{
			name:        "a missing crawler tool is refused",
			definitions: without(tools.CrawlToolName),
			wantErr:     `tool "crawl" is missing`,
		},
		{
			name:        "a missing collect_result is refused",
			definitions: without(tools.CollectResultToolName),
			wantErr:     `tool "collect_result" is missing`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selected, err := selectCrawlerTools(test.definitions)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("selectCrawlerTools() error = %v, want containing %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("selectCrawlerTools() error = %v", err)
			}

			got := make([]string, 0, len(selected))
			for _, tool := range selected {
				if tool.Type != "function" || tool.Function == nil {
					t.Fatalf("tool %+v is not a function definition", tool)
				}
				got = append(got, tool.Function.Name)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("selected tools = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCrawlprobe_Verdict_ExitCode(t *testing.T) {
	tests := []struct {
		name string
		v    verdict
		want int
	}{
		{
			name: "no crawl call is exit 3",
			v:    verdict{Turns: 4},
			want: exitNoCrawl,
		},
		{
			name: "collect_result without crawl is exit 3",
			v:    verdict{Turns: 1, CollectResult: true},
			want: exitNoCrawl,
		},
		{
			name: "successful crawl without collect_result is exit 2",
			v:    verdict{CrawlCalls: 1, CrawlSucceeded: true, Turns: 3},
			want: exitUnfinished,
		},
		{
			name: "failed crawl without collect_result is exit 2",
			v:    verdict{CrawlCalls: 1, Turns: 2},
			want: exitUnfinished,
		},
		{
			name: "failed crawl with collect_result is exit 2",
			v:    verdict{CrawlCalls: 1, CollectResult: true, Turns: 2},
			want: exitUnfinished,
		},
		{
			name: "successful crawl and collect_result is exit 0",
			v:    verdict{CrawlCalls: 2, CrawlSucceeded: true, CollectResult: true, Turns: 4},
			want: exitOK,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.v.exitCode(); got != test.want {
				t.Fatalf("verdict.exitCode() = %d, want %d", got, test.want)
			}
		})
	}

	line := verdict{Turns: 2}.line()
	if !strings.HasPrefix(line, "first_tool=none crawl_calls=0 deviations=0 turns=2 collect_result=no keywords=0") {
		t.Fatalf("verdict line = %q, want a zero verdict with first_tool=none", line)
	}
}

func TestCrawlprobe_Tools_GateOffersOnlyCrawl(t *testing.T) {
	definitions := map[string]llms.FunctionDefinition{
		tools.CrawlToolName:    {Name: tools.CrawlToolName},
		tools.MemoristToolName: {Name: tools.MemoristToolName},
	}

	gate, err := selectCrawlerGateTools(definitions)
	if err != nil {
		t.Fatalf("selectCrawlerGateTools() error = %v", err)
	}
	if len(gate) != 1 || gate[0].Function == nil || gate[0].Function.Name != tools.CrawlToolName {
		t.Fatalf("gate tools = %+v, want only %q", gate, tools.CrawlToolName)
	}

	if _, err := selectCrawlerGateTools(map[string]llms.FunctionDefinition{}); err == nil ||
		!strings.Contains(err.Error(), `tool "crawl" is missing`) {
		t.Fatalf("selectCrawlerGateTools() error = %v, want a missing crawl", err)
	}
}

func TestCrawlprobe_Probe_OffersTheGateUntilCrawlSucceeds(t *testing.T) {
	p := &probe{
		tools: []llms.Tool{{Function: &llms.FunctionDefinition{Name: tools.CollectResultToolName}}},
		gateTools: []llms.Tool{
			{Function: &llms.FunctionDefinition{Name: tools.CrawlToolName}},
		},
	}

	if offered := p.offeredTools(false); len(offered) != 1 || offered[0].Function.Name != tools.CrawlToolName {
		t.Fatalf("offered before a crawl = %+v, want only %q", offered, tools.CrawlToolName)
	}
	if offered := p.offeredTools(true); len(offered) != 1 || offered[0].Function.Name != tools.CollectResultToolName {
		t.Fatalf("offered after a crawl = %+v, want the full set", offered)
	}
}

func TestCrawlprobe_Gate_CountsAPreCrawlAttemptAsADeviation(t *testing.T) {
	p := &probe{}
	current := verdict{}
	tr := &transcript{}

	result, _, kind := p.executeCall(t.Context(), tools.MemoristToolName, `{}`, &current, tr)
	if result != tools.GateClosedMessage || kind != "gate" {
		t.Fatalf("pre-crawl memorist = %q (%s), want the gate (%s)", result, kind, tools.GateClosedMessage)
	}
	if current.Deviations != 1 {
		t.Fatalf("deviations = %d, want 1", current.Deviations)
	}

	current.CrawlSucceeded = true
	_, _, kind = p.executeCall(t.Context(), tools.MemoristToolName, `{}`, &current, tr)
	if kind != "stub" || current.Deviations != 2 {
		t.Fatalf("post-crawl memorist = %s with %d deviations, want a stub and 2", kind, current.Deviations)
	}
}

type scriptedModel struct {
	calls []llms.ToolCall
}

func (m *scriptedModel) GenerateContent(_ context.Context, _ []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{ToolCalls: m.calls}}}, nil
}

func (m *scriptedModel) Call(_ context.Context, _ string, _ ...llms.CallOption) (string, error) {
	return "", nil
}

func TestCrawlprobe_Probe_CountsGateRefusalsPerTurn(t *testing.T) {
	refusal := llms.ToolCall{FunctionCall: &llms.FunctionCall{Name: tools.MemoristToolName, Arguments: `{}`}}
	p := &probe{
		model:    &scriptedModel{calls: []llms.ToolCall{refusal, refusal}},
		maxTurns: 1,
		stdout:   io.Discard,
		stderr:   io.Discard,
		quiet:    true,
	}

	tr := &transcript{}
	p.run(t.Context(), nil, tr)

	if tr.Verdict.Deviations != 2 {
		t.Fatalf("deviations = %d, want 2", tr.Verdict.Deviations)
	}
	if tr.Verdict.GateRefusals != 1 {
		t.Fatalf("gate refusals = %d, want 1 for one turn with two gated calls", tr.Verdict.GateRefusals)
	}
}

func TestCrawlprobe_CollectResult_Issues(t *testing.T) {
	complete := tools.CollectResult{
		Result:   "Collected the ledger and settlement articles.",
		Message:  "Collection complete.",
		Summary:  "The fixture establishes the ledger settlement vocabulary.",
		Keywords: []string{"ledger", "settlement"},
	}

	tests := []struct {
		name   string
		mutate func(*tools.CollectResult)
		want   []string
	}{
		{
			name: "complete payload has no issues",
		},
		{
			name:   "missing keywords",
			mutate: func(result *tools.CollectResult) { result.Keywords = nil },
			want:   []string{"keywords is empty"},
		},
		{
			name:   "missing result prose",
			mutate: func(result *tools.CollectResult) { result.Result = "  " },
			want:   []string{"result is empty"},
		},
		{
			name:   "missing message prose",
			mutate: func(result *tools.CollectResult) { result.Message = "" },
			want:   []string{"message is empty"},
		},
		{
			name:   "missing summary prose",
			mutate: func(result *tools.CollectResult) { result.Summary = "\n" },
			want:   []string{"summary is empty"},
		},
		{
			name:   "blank keyword entry",
			mutate: func(result *tools.CollectResult) { result.Keywords = []string{"ledger", " "} },
			want:   []string{"keywords contains an empty entry"},
		},
		{
			name: "all prose and keywords missing",
			mutate: func(result *tools.CollectResult) {
				result.Result = ""
				result.Message = ""
				result.Summary = ""
				result.Keywords = nil
			},
			want: []string{"result is empty", "message is empty", "summary is empty", "keywords is empty"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := complete
			if test.mutate != nil {
				test.mutate(&result)
			}

			issues := collectResultIssues(result)
			if len(issues) != len(test.want) {
				t.Fatalf("collectResultIssues() = %v, want %d issues (%v)", issues, len(test.want), test.want)
			}
			for index, substring := range test.want {
				if !strings.Contains(issues[index], substring) {
					t.Fatalf("issue %d = %q, want containing %q", index, issues[index], substring)
				}
			}
		})
	}
}

func TestCrawlprobe_Budget_CapsToFlags(t *testing.T) {
	tests := []struct {
		name      string
		requested int
		ceiling   int
		want      int
	}{
		{name: "request above the flag uses the flag", requested: 25, ceiling: 5, want: 5},
		{name: "request below the flag keeps the request", requested: 2, ceiling: 5, want: 2},
		{name: "omitted request uses the flag", requested: 0, ceiling: 5, want: 5},
		{name: "negative request uses the flag", requested: -1, ceiling: 5, want: 5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := capBudget(test.requested, test.ceiling); got != test.want {
				t.Fatalf("capBudget(%d, %d) = %d, want %d", test.requested, test.ceiling, got, test.want)
			}
		})
	}
}

func TestCrawlprobe_Prompt_RendersFileWithDummyDataAndHashesItsBytes(t *testing.T) {
	raw := []byte("question={{ .Question }} collect={{ .CollectResultToolName }} time={{ .CurrentTime }}")
	path := filepath.Join(t.TempDir(), "variant.tmpl")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	opts := &options{promptPath: path, question: "collect the fixture"}
	first, err := renderPrompts(opts)
	if err != nil {
		t.Fatalf("renderPrompts() error = %v", err)
	}
	second, err := renderPrompts(opts)
	if err != nil {
		t.Fatalf("renderPrompts() second error = %v", err)
	}

	sum := sha256.Sum256(raw)
	if want := hex.EncodeToString(sum[:]); first.SHA256 != want {
		t.Fatalf("prompt_sha256 = %q, want %q", first.SHA256, want)
	}
	if first.SHA256 != second.SHA256 {
		t.Fatalf("prompt_sha256 changed between renders: %q then %q", first.SHA256, second.SHA256)
	}
	if first.Label != path {
		t.Fatalf("prompt label = %q, want %q", first.Label, path)
	}
	for _, want := range []string{
		"question=collect the fixture",
		"collect=" + tools.CollectResultToolName,
		"time=2025-07-02 12:30:45",
	} {
		if !strings.Contains(first.System, want) {
			t.Fatalf("rendered prompt = %q, want containing %q", first.System, want)
		}
	}
	if !strings.Contains(first.Human, "collect the fixture") {
		t.Fatalf("human prompt = %q, want the question", first.Human)
	}
}

func TestCrawlprobe_Prompt_BadTemplateFailsFast(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.tmpl")
	if err := os.WriteFile(path, []byte("{{ .Question "), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stderr strings.Builder
	code := run([]string{"-target", "http://127.0.0.1:9/", "-prompt", path}, io.Discard, &stderr)
	if code != exitInfra {
		t.Fatalf("run() = %d, want %d", code, exitInfra)
	}
	for _, want := range []string{"-prompt file", "not a valid Go text/template", "failed to parse template"} {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("stderr = %q, want containing %q", stderr.String(), want)
		}
	}
}
