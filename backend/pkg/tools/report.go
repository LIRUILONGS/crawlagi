package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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
	// Rows join crawl skips by host: crawl pages name skipped URLs while these rows name collected ones.
	SkipReasons map[string]int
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
	Records     RecordsAggregate
}

// RecordsAggregate counts the task's collect_result.records without relying on
// the reporter: duplicate detection uses the same canonical JSON as validation.
type RecordsAggregate struct {
	TotalRows     int
	DistinctRows  int
	RecordTypes   []RecordTypeCount
	SourceURLs    int
	DistinctHosts int
	Hosts         []RecordHostCount
}

type RecordTypeCount struct {
	Type  string
	Count int
}

type RecordHostCount struct {
	Host  string
	Count int
}

const maxRecordHosts = 10

type crawlResultPayload struct {
	Pages []struct {
		URL           string `json:"url"`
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
	hostReasons := map[string]map[string]int{}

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
				if host := coverageHost(page.URL); host != "" {
					if hostReasons[host] == nil {
						hostReasons[host] = map[string]int{}
					}
					hostReasons[host][reason]++
				}
			}
		}
	}

	for _, acc := range rows {
		acc.row.Keywords = len(acc.kw)
		if reasons := hostReasons[coverageHost(acc.row.URL)]; len(reasons) > 0 {
			acc.row.SkipReasons = make(map[string]int, len(reasons))
			for reason, count := range reasons {
				acc.row.SkipReasons[reason] = count
			}
		}
		agg.Rows = append(agg.Rows, acc.row)
	}
	agg.Keywords = len(allKeywords)
	agg.Records = AggregateRecords(calls, taskID)

	return agg
}

// AggregateRecords sums the structured rows of one task into counts the reporter
// can copy instead of recalling its own numbers.
func AggregateRecords(calls []database.Toolcall, taskID int64) RecordsAggregate {
	agg := RecordsAggregate{}
	typeCounts := map[string]int{}
	hostCounts := map[string]int{}
	sourceURLs := map[string]struct{}{}
	seen := map[string]struct{}{}

	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Name != CollectResultToolName {
			continue
		}

		var payload CollectResult
		if err := json.Unmarshal(call.Args, &payload); err != nil {
			continue
		}

		for _, record := range payload.Records {
			agg.TotalRows++
			canonical, err := json.Marshal(record)
			if err != nil {
				continue
			}
			if _, ok := seen[string(canonical)]; !ok {
				seen[string(canonical)] = struct{}{}
				agg.DistinctRows++
			}

			if recordType, ok := record["record_type"].(string); ok {
				if trimmed := strings.TrimSpace(recordType); trimmed != "" {
					typeCounts[trimmed]++
				}
			}
			if sourceURL, ok := record["source_url"].(string); ok {
				if trimmed := strings.TrimSpace(sourceURL); trimmed != "" {
					sourceURLs[trimmed] = struct{}{}
					if host := coverageHost(trimmed); host != "" {
						hostCounts[host]++
					}
				}
			}
		}
	}

	agg.SourceURLs = len(sourceURLs)
	agg.DistinctHosts = len(hostCounts)
	agg.RecordTypes = sortedRecordTypes(typeCounts)
	agg.Hosts = topRecordHosts(hostCounts)

	return agg
}

func sortedRecordTypes(counts map[string]int) []RecordTypeCount {
	types := make([]RecordTypeCount, 0, len(counts))
	for recordType, count := range counts {
		types = append(types, RecordTypeCount{Type: recordType, Count: count})
	}
	sort.Slice(types, func(i, j int) bool {
		if types[i].Count != types[j].Count {
			return types[i].Count > types[j].Count
		}
		return types[i].Type < types[j].Type
	})
	return types
}

func topRecordHosts(counts map[string]int) []RecordHostCount {
	hosts := make([]RecordHostCount, 0, len(counts))
	for host, count := range counts {
		hosts = append(hosts, RecordHostCount{Host: host, Count: count})
	}
	sort.Slice(hosts, func(i, j int) bool {
		if hosts[i].Count != hosts[j].Count {
			return hosts[i].Count > hosts[j].Count
		}
		return hosts[i].Host < hosts[j].Host
	})
	if len(hosts) > maxRecordHosts {
		hosts = hosts[:maxRecordHosts]
	}
	return hosts
}

func coverageHost(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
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
	if a.Records.TotalRows > 0 {
		b.WriteString(a.recordsGroundTruthBlock())
	}
	b.WriteString("rows: url | collected | skipped | skip reasons\n")
	for _, row := range a.Rows {
		fmt.Fprintf(&b, "%s | %d | %d | %s\n", row.URL, row.Collected, row.Skipped, formatSkipReasons(row.SkipReasons))
	}
	b.WriteString("Numbers in the report must be copied from this block; do not estimate, average or invent a figure.")

	return b.String()
}

func (a *CoverageAggregate) recordsGroundTruthBlock() string {
	var b strings.Builder
	fmt.Fprintf(&b, "records: total=%d distinct=%d source_urls=%d hosts=%d\n", a.Records.TotalRows, a.Records.DistinctRows, a.Records.SourceURLs, a.Records.DistinctHosts)
	if len(a.Records.RecordTypes) > 0 {
		parts := make([]string, 0, len(a.Records.RecordTypes))
		for _, recordType := range a.Records.RecordTypes {
			parts = append(parts, fmt.Sprintf("%s=%d", recordType.Type, recordType.Count))
		}
		b.WriteString("record types: " + strings.Join(parts, ", ") + "\n")
	} else {
		b.WriteString("record types: none recorded\n")
	}
	if len(a.Records.Hosts) > 0 {
		parts := make([]string, 0, len(a.Records.Hosts))
		for _, host := range a.Records.Hosts {
			parts = append(parts, fmt.Sprintf("%s=%d", host.Host, host.Count))
		}
		fmt.Fprintf(&b, "top source hosts (%d of %d distinct): %s\n", len(a.Records.Hosts), a.Records.DistinctHosts, strings.Join(parts, ", "))
	} else {
		b.WriteString("top source hosts: none recorded\n")
	}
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
	b.WriteString("| URL | Collected | Skipped | Keywords | Skip reasons |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, row := range a.Rows {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %s |\n", row.URL, row.Collected, row.Skipped, row.Keywords, formatSkipReasons(row.SkipReasons))
	}
	fmt.Fprintf(&b, "| **Total** | **%d** | **%d** | **%d** | — |\n", a.Collected, a.Skipped, a.Keywords)

	if len(a.SkipReasons) > 0 {
		b.WriteString("\nSkip reasons (from crawl results): ")
		b.WriteString(a.skipReasonLine())
		b.WriteString("\n")
	}

	return b.String()
}

func (a *CoverageAggregate) skipReasonLine() string {
	return formatSkipReasons(a.SkipReasons)
}

func formatSkipReasons(reasons map[string]int) string {
	if len(reasons) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(reasons))
	for reason := range reasons {
		keys = append(keys, reason)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, reason := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", reason, reasons[reason]))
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
