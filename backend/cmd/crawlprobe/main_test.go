package main

import (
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
