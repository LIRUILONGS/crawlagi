package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"crawlagi/pkg/database"
)

type fakeReportStore struct {
	calls []database.Toolcall
	err   error
}

func (f fakeReportStore) GetFlowToolcalls(context.Context, int64) ([]database.Toolcall, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.calls, nil
}

func reportCollectCall(t *testing.T, taskID int64, payload CollectResult) database.Toolcall {
	t.Helper()

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal collect payload: %v", err)
	}
	return database.Toolcall{
		Name:   CollectResultToolName,
		Args:   raw,
		TaskID: database.Int64ToNullInt64(&taskID),
	}
}

func threeReportPayloads(t *testing.T) []database.Toolcall {
	t.Helper()

	const taskID int64 = 7
	crawlTask := taskID

	calls := []database.Toolcall{
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://a.example/x",
			PagesCollected: 1,
			Keywords:       []string{"alpha", "beta"},
		}),
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://b.example/y",
			PagesCollected: 2,
			PagesSkipped:   3,
			Keywords:       []string{"beta", "gamma", "delta"},
		}),
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://c.example/z",
			PagesCollected: 1,
			Keywords:       []string{"epsilon"},
		}),
		// Same flow, other task: must not leak into this task's report.
		reportCollectCall(t, 99, CollectResult{
			URL:            "https://other.example/",
			PagesCollected: 100,
			Keywords:       []string{"noise"},
		}),
		{
			Name:   CrawlToolName,
			TaskID: database.Int64ToNullInt64(&crawlTask),
			Result: `{"pages":[{"url":"https://b.example/y","skipped_reason":"robots"},{"url":"https://b.example/z","skipped_reason":"robots"},{"url":"https://b.example/w","skipped_reason":"off_host"},{"url":"https://b.example/kept","status":200}]}`,
		},
	}
	return calls
}

// The computed block must carry the payload sum and one row per URL, and it must
// ignore a collect_result that belongs to a different task.
func TestReport_ComputeCoverage_SumsTaskPayloads(t *testing.T) {
	t.Parallel()

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: threeReportPayloads(t)}, 45, 7)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}

	if agg.Payloads != 3 {
		t.Errorf("Payloads = %d, want 3", agg.Payloads)
	}
	if agg.Collected != 4 {
		t.Errorf("Collected = %d, want 4", agg.Collected)
	}
	if agg.Skipped != 3 {
		t.Errorf("Skipped = %d, want 3", agg.Skipped)
	}
	if agg.Keywords != 5 {
		t.Errorf("Keywords = %d, want 5 distinct terms", agg.Keywords)
	}
	if agg.SkipReasons["robots"] != 2 || agg.SkipReasons["off_host"] != 1 {
		t.Errorf("SkipReasons = %v, want robots=2 off_host=1", agg.SkipReasons)
	}
	if len(agg.Rows) != 3 {
		t.Fatalf("Rows = %d, want 3", len(agg.Rows))
	}

	byURL := map[string]CoverageRow{}
	for _, row := range agg.Rows {
		byURL[row.URL] = row
	}
	b := byURL["https://b.example/y"]
	if b.Collected != 2 || b.Skipped != 3 || b.Keywords != 3 {
		t.Errorf("row %q = %+v, want collected=2 skipped=3 keywords=3", b.URL, b)
	}

	block := agg.GroundTruthBlock()
	for _, want := range []string{
		"collected=4 skipped=3 keywords=5",
		"https://b.example/y | 2 | 3",
		"copied from this block",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("ground truth block missing %q:\n%s", want, block)
		}
	}
	if strings.Contains(block, "other.example") {
		t.Error("ground truth block includes a collect_result from another task")
	}

	section := agg.ComputedSection()
	for _, want := range []string{
		"## Coverage (computed)",
		"| https://b.example/y | 2 | 3 | 3 |",
		"| **Total** | **4** | **3** | **5** |",
		"Skip reasons (from crawl results): off_host=1, robots=2",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("computed section missing %q:\n%s", want, section)
		}
	}
}

// A task with no payloads must get a one-line block, and the report must still
// publish with an explicit "nothing collected" computed section.
func TestReport_GroundTruthBlock_SaysSoWhenNoPayloads(t *testing.T) {
	t.Parallel()

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{}, 45, 7)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}

	block := agg.GroundTruthBlock()
	if strings.Contains(block, "\n") {
		t.Errorf("no-payload block should be one line, got:\n%s", block)
	}
	if !strings.Contains(block, "no collect_result payloads were recorded") {
		t.Errorf("no-payload block does not say so: %s", block)
	}

	section := agg.ComputedSection()
	if !strings.Contains(section, "## Coverage (computed)") || !strings.Contains(section, "No `collect_result` payloads were recorded") {
		t.Errorf("no-payload computed section is wrong:\n%s", section)
	}

	published := AppendComputedSection("Nothing was collected in this task.", section)
	if !strings.Contains(published, "Nothing was collected in this task.") || !strings.Contains(published, section) {
		t.Errorf("report did not publish with the computed section:\n%s", published)
	}
}

// The numbers are taken from the payloads only: a contradictory model report
// keeps its prose, but the appended table still shows the payload truth.
func TestReport_AppendComputedSection_IgnoresContradictoryModelNumbers(t *testing.T) {
	t.Parallel()

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: threeReportPayloads(t)}, 45, 7)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}

	if strings.Contains(agg.GroundTruthBlock(), "59") {
		t.Fatal("ground truth picked up a number from the model's narrative")
	}

	modelReport := "## Coverage\n\n| Site | Fetched | Skipped |\n| --- | --- | --- |\n| github | 11 | 0 |\n\n原始抓取 59 次 → 唯一页 56（去重 3）"
	published := AppendComputedSection(modelReport, agg.ComputedSection())

	if !strings.Contains(published, "59") {
		t.Error("the model's narrative was rewritten; only the computed table should be appended")
	}
	if !strings.Contains(published, "| **Total** | **4** | **3** | **5** |") {
		t.Errorf("appended table does not show the payload truth:\n%s", published)
	}
	if strings.Index(published, "## Coverage (computed)") < strings.Index(published, "原始抓取") {
		t.Error("the computed section should come after the model's report")
	}
}
