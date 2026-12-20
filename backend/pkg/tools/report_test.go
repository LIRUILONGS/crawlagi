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

	return reportCollectCallWithStatus(t, taskID, database.ToolcallStatusFinished, payload)
}

func reportCollectCallWithStatus(t *testing.T, taskID int64, status database.ToolcallStatus, payload CollectResult) database.Toolcall {
	t.Helper()

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal collect payload: %v", err)
	}
	return database.Toolcall{
		Name:   CollectResultToolName,
		Args:   raw,
		TaskID: database.Int64ToNullInt64(&taskID),
		Status: status,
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
			Status: database.ToolcallStatusFinished,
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
	if b.SkipReasons["robots"] != 2 || b.SkipReasons["off_host"] != 1 {
		t.Errorf("row %q SkipReasons = %v, want robots=2 off_host=1 from its host", b.URL, b.SkipReasons)
	}
	if len(byURL["https://a.example/x"].SkipReasons) != 0 {
		t.Errorf("row a.example/x picked up another host's skip reasons: %v", byURL["https://a.example/x"].SkipReasons)
	}
	if len(byURL["https://c.example/z"].SkipReasons) != 0 {
		t.Errorf("row c.example/z picked up another host's skip reasons: %v", byURL["https://c.example/z"].SkipReasons)
	}

	block := agg.GroundTruthBlock()
	for _, want := range []string{
		"collected=4 skipped=3 keywords=5",
		"rows: url | collected | skipped | skip reasons",
		"https://b.example/y | 2 | 3 | off_host=1, robots=2",
		"https://a.example/x | 1 | 0 | none",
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
		"| URL | Collected | Skipped | Keywords | Skip reasons |",
		"| https://b.example/y | 2 | 3 | 3 | off_host=1, robots=2 |",
		"| https://a.example/x | 1 | 0 | 2 | none |",
		"| **Total** | **4** | **3** | **5** | — |",
		"Skip reasons (from crawl results): off_host=1, robots=2",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("computed section missing %q:\n%s", want, section)
		}
	}
}

// A rejected collect_result is not a delivered batch: its rows, keywords and
// pages must stay out of every aggregate even though the call is in the flow.
func TestReport_AggregateCoverage_ExcludesRejectedCollectCalls(t *testing.T) {
	t.Parallel()

	const taskID int64 = 7
	crawlTask := taskID
	calls := []database.Toolcall{
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://a.example/kept",
			PagesCollected: 1,
			Keywords:       []string{"kept"},
			Records: []map[string]any{
				{"id": "1", "record_type": "product", "source_url": "https://a.example/kept"},
			},
		}),
		reportCollectCallWithStatus(t, taskID, database.ToolcallStatusFailed, CollectResult{
			URL:            "https://b.example/rejected",
			PagesCollected: 10,
			PagesSkipped:   5,
			Keywords:       []string{"rejected"},
			Records: []map[string]any{
				{"id": "2", "record_type": "product", "source_url": "https://b.example/rejected"},
				{"id": "3", "record_type": "product", "source_url": "https://b.example/rejected"},
			},
		}),
		{
			Name:   CrawlToolName,
			TaskID: database.Int64ToNullInt64(&crawlTask),
			Status: database.ToolcallStatusFailed,
			Result: `{"pages":[{"url":"https://b.example/rejected","skipped_reason":"robots"}]}`,
		},
	}

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: calls}, 45, taskID)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}
	if agg.Payloads != 1 || agg.Collected != 1 || agg.Skipped != 0 || agg.Keywords != 1 {
		t.Errorf("aggregate = payloads:%d collected:%d skipped:%d keywords:%d, want only the finished call", agg.Payloads, agg.Collected, agg.Skipped, agg.Keywords)
	}
	if agg.Records.TotalRows != 1 || agg.Records.DistinctRows != 1 {
		t.Errorf("records = total:%d distinct:%d, want only the finished call's one row", agg.Records.TotalRows, agg.Records.DistinctRows)
	}
	if len(agg.SkipReasons) != 0 {
		t.Errorf("SkipReasons = %v, want none: a failed crawl result is not a crawl", agg.SkipReasons)
	}
	block := agg.GroundTruthBlock()
	for _, forbidden := range []string{"rejected", "b.example", "robots=1"} {
		if strings.Contains(block, forbidden) {
			t.Errorf("ground truth leaked %q from the rejected call:\n%s", forbidden, block)
		}
	}
}

func reportRecordsCalls(t *testing.T, taskID int64) []database.Toolcall {
	t.Helper()

	return []database.Toolcall{
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://a.example/p1",
			PagesCollected: 1,
			Records: []map[string]any{
				{"id": "1", "record_type": "product", "source_url": "https://a.example/p1"},
				{"id": "2", "record_type": "product", "source_url": "https://a.example/p2"},
			},
		}),
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://b.example/a",
			PagesCollected: 1,
			Records: []map[string]any{
				{"id": "1", "record_type": "product", "source_url": "https://a.example/p1"},
				{"id": "3", "record_type": "article", "source_url": "https://b.example/a"},
				{"id": "4", "source_url": "https://c.example/x"},
			},
		}),
		// Same flow, other task: its rows and hosts must not leak into this report.
		reportCollectCall(t, 99, CollectResult{
			URL:            "https://other.example/",
			PagesCollected: 1,
			Records: []map[string]any{
				{"id": "other", "record_type": "noise", "source_url": "https://other.example/"},
			},
		}),
	}
}

// Records ground truth must count this task's rows and use canonical JSON for
// duplicates, so the same row repeated across payloads is one distinct row.
func TestReport_RecordsAggregate_CountsRowsTypesSourcesAndHosts(t *testing.T) {
	t.Parallel()

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: reportRecordsCalls(t, 7)}, 45, 7)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}

	if agg.Records.TotalRows != 5 {
		t.Errorf("TotalRows = %d, want 5", agg.Records.TotalRows)
	}
	if agg.Records.DistinctRows != 4 {
		t.Errorf("DistinctRows = %d, want 4", agg.Records.DistinctRows)
	}
	if agg.Records.SourceURLs != 4 {
		t.Errorf("SourceURLs = %d, want 4 distinct source_url values", agg.Records.SourceURLs)
	}
	if agg.Records.DistinctHosts != 3 || len(agg.Records.Hosts) != 3 {
		t.Errorf("DistinctHosts = %d, Hosts = %+v, want 3 hosts", agg.Records.DistinctHosts, agg.Records.Hosts)
	}
	if got := agg.Records.RecordTypes; len(got) != 2 || got[0] != (RecordTypeCount{Type: "product", Count: 3}) || got[1] != (RecordTypeCount{Type: "article", Count: 1}) {
		t.Errorf("RecordTypes = %+v, want product=3 then article=1 (untyped rows do not count)", got)
	}
	if agg.Records.UntypedRows != 1 {
		t.Errorf("UntypedRows = %d, want 1 row without record_type", agg.Records.UntypedRows)
	}
	if got := agg.Records.Hosts; got[0] != (RecordHostCount{Host: "a.example", Count: 3}) || got[1] != (RecordHostCount{Host: "b.example", Count: 1}) || got[2] != (RecordHostCount{Host: "c.example", Count: 1}) {
		t.Errorf("Hosts = %+v, want a.example=3, b.example=1, c.example=1", got)
	}

	block := agg.GroundTruthBlock()
	for _, want := range []string{
		"records: total=5 distinct=4 source_urls=4 hosts=3 untyped=1",
		"record types: product=3, article=1",
		"content hashes: verified=0 unverified=0",
		"top source hosts (3 of 3 distinct): a.example=3, b.example=1, c.example=1",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("ground truth block missing %q:\n%s", want, block)
		}
	}
	if strings.Contains(block, "other.example") || strings.Contains(block, "noise") {
		t.Error("ground truth picked up another task's records")
	}

	section := agg.ComputedSection()
	for _, want := range []string{
		"## Records (computed)",
		"| product | 3 |",
		"| article | 1 |",
		"| (untyped) | 1 |",
		"| **Total** | **5** |",
		"verified=0 unverified=0",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("computed records section missing %q:\n%s", want, section)
		}
	}
}

// The reporter needs a bounded list: more hosts than the cap must be cut, and
// ties must keep a deterministic order so two runs print the same block.
func TestReport_RecordsAggregate_CapsAndSortsTopHosts(t *testing.T) {
	t.Parallel()

	records := []map[string]any{
		{"id": "a1", "source_url": "https://a.example/1"},
		{"id": "a2", "source_url": "https://a.example/2"},
	}
	for i := 0; i < 11; i++ {
		records = append(records, map[string]any{
			"id":         i,
			"source_url": "https://h" + string(rune('a'+i)) + ".example/",
		})
	}
	calls := []database.Toolcall{reportCollectCall(t, 7, CollectResult{
		URL:            "https://a.example/1",
		PagesCollected: 1,
		Records:        records,
	})}

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: calls}, 45, 7)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}

	if agg.Records.DistinctHosts != 12 {
		t.Errorf("DistinctHosts = %d, want 12", agg.Records.DistinctHosts)
	}
	hosts := agg.Records.Hosts
	if len(hosts) != maxRecordHosts {
		t.Fatalf("Hosts = %d entries, want capped at %d", len(hosts), maxRecordHosts)
	}
	if hosts[0] != (RecordHostCount{Host: "a.example", Count: 2}) {
		t.Errorf("first host = %+v, want the most frequent a.example=2", hosts[0])
	}
	if hosts[1] != (RecordHostCount{Host: "ha.example", Count: 1}) || hosts[9] != (RecordHostCount{Host: "hi.example", Count: 1}) {
		t.Errorf("Hosts = %+v, want ties sorted by host from ha.example through hi.example", hosts)
	}
}

// A record's hash passes only when a crawl page of the task produced it; a
// fabricated value is counted unverified and stripped before curation.
func TestReport_AggregateRecords_VerifiesContentHashAgainstCrawlPages(t *testing.T) {
	t.Parallel()

	const realContentHash = "sha256:100a90ec4b68d97bbf124e59777598c14ef1712431150946b4f3f3c41d0e71b3"
	const reportedHash = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const fabricatedHash = "sha256:2f1b6ad4ee4a2f0f2b0d9e6c5d8f3e0c1a9b7d6c5e4f3a2b1c0d9e8f7a6b5c4d"

	const taskID int64 = 7
	crawlTask := taskID
	crawlResult, err := json.Marshal(map[string]any{
		"pages": []map[string]any{{
			"url":          "https://a.example/page",
			"content":      "page body",
			"content_hash": reportedHash,
		}},
	})
	if err != nil {
		t.Fatalf("marshalling crawl result: %v", err)
	}
	records := []map[string]any{
		{"id": "real", "record_type": "article", "source_url": "https://a.example/page", "content_hash": realContentHash},
		{"id": "reported", "record_type": "article", "source_url": "https://a.example/page", "content_hash": reportedHash},
		{"id": "fabricated", "record_type": "article", "source_url": "https://a.example/page", "content_hash": fabricatedHash},
		{"id": "fingerprinted", "record_type": "article", "source_url": "https://a.example/page", "record_fingerprint": realContentHash},
	}
	calls := []database.Toolcall{
		{Name: CrawlToolName, TaskID: database.Int64ToNullInt64(&crawlTask), Status: database.ToolcallStatusFinished, Result: string(crawlResult)},
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://a.example/page",
			PagesCollected: 1,
			Records:        records,
		}),
	}

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: calls}, 45, taskID)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}
	if agg.Records.ContentHashesVerified != 2 || agg.Records.ContentHashesUnverified != 1 {
		t.Errorf("content hashes = verified:%d unverified:%d, want 2 verified and 1 unverified", agg.Records.ContentHashesVerified, agg.Records.ContentHashesUnverified)
	}
	if block := agg.GroundTruthBlock(); !strings.Contains(block, "content hashes: verified=2 unverified=1") {
		t.Errorf("ground truth does not report the content-hash check:\n%s", block)
	}

	toCurate := []map[string]any{
		{"id": "real", "content_hash": realContentHash},
		{"id": "fabricated", "content_hash": fabricatedHash},
	}
	if removed := StripUnverifiedContentHashes(toCurate, CrawlPageContentHashes(calls, taskID)); removed != 1 {
		t.Errorf("removed = %d, want the one fabricated hash removed", removed)
	}
	if got, ok := toCurate[0]["content_hash"]; !ok || got != realContentHash {
		t.Errorf("the verified hash was removed or changed: %v", got)
	}
	if _, ok := toCurate[1]["content_hash"]; ok {
		t.Error("the fabricated hash survived curation input stripping")
	}

	fingerprinted := map[string]any{"id": "fingerprinted", "record_fingerprint": realContentHash}
	if removed := StripUnverifiedContentHashes([]map[string]any{fingerprinted}, map[string]struct{}{}); removed != 0 {
		t.Errorf("removed = %d, want 0: record_fingerprint is not a content hash", removed)
	}
	if got := fingerprinted["record_fingerprint"]; got != realContentHash {
		t.Errorf("record_fingerprint = %v, want it untouched", got)
	}
}

// The reporter quotes weights it can see: every recorded signal weight must
// appear in the ground truth, and keyword-only terms are counted as unknown.
func TestReport_CoverageAggregate_RendersHotSignalWeights(t *testing.T) {
	t.Parallel()

	const taskID int64 = 7
	calls := []database.Toolcall{
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://a.example/x",
			PagesCollected: 1,
			Keywords:       []string{"ai chip", "hype"},
			HotSignals: []HotSignal{{
				Term: "ai chip", Weight: 0.8, Source: "title", SourceURL: "https://a.example/x",
			}},
		}),
		reportCollectCall(t, taskID, CollectResult{
			URL:            "https://b.example/y",
			PagesCollected: 1,
			Keywords:       []string{"ai chip"},
			HotSignals: []HotSignal{{
				Term: "ai chip", Weight: 0.2, Source: "body", SourceURL: "https://b.example/y",
			}},
		}),
	}

	agg, err := ComputeCoverage(t.Context(), fakeReportStore{calls: calls}, 45, taskID)
	if err != nil {
		t.Fatalf("ComputeCoverage returned an error: %v", err)
	}
	if agg.Keywords != 2 {
		t.Errorf("Keywords = %d, want 2 distinct terms", agg.Keywords)
	}
	if agg.HotSignals.Signals != 2 || agg.HotSignals.UnknownWeights != 1 {
		t.Errorf("hot signals = signals:%d unknown:%d, want 2 signals and 1 unknown term", agg.HotSignals.Signals, agg.HotSignals.UnknownWeights)
	}

	block := agg.GroundTruthBlock()
	for _, want := range []string{
		"hot signals: terms=2 signals=2 weights_unknown=1",
		"hot signal weights: term | weight | placements | source_urls",
		"ai chip | 1 | body; title | https://a.example/x, https://b.example/y",
		"hype | unknown | none | none",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("ground truth block missing %q:\n%s", want, block)
		}
	}

	section := agg.ComputedSection()
	for _, want := range []string{
		"## Hot signals (computed)",
		"weights_unknown=1",
		"| ai chip | 1 | body; title | https://a.example/x, https://b.example/y |",
		"| hype | unknown | none | none |",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("computed hot signals section missing %q:\n%s", want, section)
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
