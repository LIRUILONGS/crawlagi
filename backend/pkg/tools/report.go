package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"crawlagi/pkg/database"
)

// ToolcallLister is the slice of database.Querier the coverage aggregate needs.
// Keeping it narrow lets the report tests exercise the arithmetic without a
// database.
type ToolcallLister interface {
	GetFlowToolcalls(ctx context.Context, flowID int64) ([]database.Toolcall, error)
}

// CoverageRow is one URL's contribution to the campaign coverage.
type CoverageRow struct {
	URL       string
	Collected int
	Skipped   int
	Keywords  int
}

// CoverageAggregate is the deterministic count of what the crawl actually
// collected. It is derived only from collect_result payloads (and crawl results
// for skip reasons), never from the reporter's prose.
type CoverageAggregate struct {
	Payloads    int
	Collected   int
	Skipped     int
	Keywords    int
	Rows        []CoverageRow
	SkipReasons map[string]int
}

type crawlResultPayload struct {
	Pages []struct {
		SkippedReason string `json:"skipped_reason"`
	} `json:"pages"`
}

// ComputeCoverage loads the flow's tool calls and aggregates the ones that
// belong to taskID.
func ComputeCoverage(ctx context.Context, lister ToolcallLister, flowID, taskID int64) (*CoverageAggregate, error) {
	calls, err := lister.GetFlowToolcalls(ctx, flowID)
	if err != nil {
		return nil, fmt.Errorf("failed to load flow toolcalls: %w", err)
	}
	return AggregateCoverage(calls, taskID), nil
}

// AggregateCoverage sums a task's collect_result payloads into one table. A URL
// seen in more than one payload is summed because each payload describes a batch
// for that page; keywords are counted distinctly so a repeated term does not
// inflate the total.
func AggregateCoverage(calls []database.Toolcall, taskID int64) *CoverageAggregate {
	agg := &CoverageAggregate{SkipReasons: map[string]int{}}

	type rowAcc struct {
		row CoverageRow
		kw  map[string]struct{}
	}

	var rows []*rowAcc
	index := map[string]*rowAcc{}
	allKeywords := map[string]struct{}{}

	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID {
			continue
		}

		switch call.Name {
		case CollectResultToolName:
			var payload CollectResult
			if err := json.Unmarshal(call.Args, &payload); err != nil {
				continue
			}

			agg.Payloads++
			agg.Collected += payload.PagesCollected
			agg.Skipped += payload.PagesSkipped

			url := strings.TrimSpace(payload.URL)
			if url == "" {
				continue
			}

			acc, ok := index[url]
			if !ok {
				acc = &rowAcc{row: CoverageRow{URL: url}, kw: map[string]struct{}{}}
				index[url] = acc
				rows = append(rows, acc)
			}
			acc.row.Collected += payload.PagesCollected
			acc.row.Skipped += payload.PagesSkipped
			for _, keyword := range payload.Keywords {
				term := strings.ToLower(strings.TrimSpace(keyword))
				if term == "" {
					continue
				}
				acc.kw[term] = struct{}{}
				allKeywords[term] = struct{}{}
			}

		case CrawlToolName:
			var payload crawlResultPayload
			if err := json.Unmarshal([]byte(call.Result), &payload); err != nil {
				continue
			}
			for _, page := range payload.Pages {
				reason := strings.TrimSpace(page.SkippedReason)
				if reason == "" {
					continue
				}
				agg.SkipReasons[reason]++
			}
		}
	}

	for _, acc := range rows {
		acc.row.Keywords = len(acc.kw)
		agg.Rows = append(agg.Rows, acc.row)
	}
	agg.Keywords = len(allKeywords)

	return agg
}

// GroundTruthBlock renders the compact block prepended to the reporter's input.
// When nothing was collected it is a single line, so the reporter is told to say
// so rather than invent a table.
func (a *CoverageAggregate) GroundTruthBlock() string {
	if a == nil || a.Payloads == 0 {
		return "GROUND TRUTH (computed from collect_result payloads): no collect_result payloads were recorded for this task; collected=0 skipped=0 keywords=0. Report that nothing was collected; do not invent numbers."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "GROUND TRUTH (computed from collect_result payloads): collected=%d skipped=%d keywords=%d\n", a.Collected, a.Skipped, a.Keywords)
	b.WriteString("rows: url | collected | skipped\n")
	for _, row := range a.Rows {
		fmt.Fprintf(&b, "%s | %d | %d\n", row.URL, row.Collected, row.Skipped)
	}
	b.WriteString("Numbers in the report must be copied from this block; do not estimate, average or invent a figure.")

	return b.String()
}

// ComputedSection renders the authoritative table appended to the reporter's
// markdown. It is added verbatim so the operator always has true numbers even
// when the narrative contradicts them.
func (a *CoverageAggregate) ComputedSection() string {
	var b strings.Builder
	b.WriteString("## Coverage (computed)\n\n")

	if a == nil || a.Payloads == 0 {
		b.WriteString("No `collect_result` payloads were recorded for this task.\n")
		return b.String()
	}

	b.WriteString("Authoritative counts computed from this task's `collect_result` payloads; the narrative above does not override them.\n\n")
	b.WriteString("| URL | Collected | Skipped | Keywords |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, row := range a.Rows {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", row.URL, row.Collected, row.Skipped, row.Keywords)
	}
	fmt.Fprintf(&b, "| **Total** | **%d** | **%d** | **%d** |\n", a.Collected, a.Skipped, a.Keywords)

	if len(a.SkipReasons) > 0 {
		b.WriteString("\nSkip reasons (from crawl results): ")
		b.WriteString(a.skipReasonLine())
		b.WriteString("\n")
	}

	return b.String()
}

func (a *CoverageAggregate) skipReasonLine() string {
	reasons := make([]string, 0, len(a.SkipReasons))
	for reason := range a.SkipReasons {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)

	parts := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		parts = append(parts, fmt.Sprintf("%s=%d", reason, a.SkipReasons[reason]))
	}
	return strings.Join(parts, ", ")
}

// CoverageUnavailableBlock is used when the tool calls cannot be read at all.
// The report still publishes, but the reporter is told not to trust any count.
func CoverageUnavailableBlock() string {
	return "GROUND TRUTH (computed from collect_result payloads): unavailable; the stored tool calls could not be read. Use only numbers you can cite from recorded results and write unknown where none exists."
}

// AppendComputedSection adds the authoritative table after the model's markdown,
// leaving the narrative untouched.
func AppendComputedSection(report, section string) string {
	trimmed := strings.TrimRight(report, " \t\r\n")
	if trimmed == "" {
		return section
	}
	return trimmed + "\n\n" + section
}
