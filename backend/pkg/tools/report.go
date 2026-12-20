package tools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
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
	HotSignals  HotSignalAggregate
}

// RecordsAggregate counts the task's collect_result.records without relying on
// the reporter: duplicate detection uses the same canonical JSON as validation.
type RecordsAggregate struct {
	TotalRows               int
	DistinctRows            int
	UntypedRows             int
	RecordTypes             []RecordTypeCount
	SourceURLs              int
	DistinctHosts           int
	Hosts                   []RecordHostCount
	ContentHashesVerified   int
	ContentHashesUnverified int
}

type RecordTypeCount struct {
	Type  string
	Count int
}

type RecordHostCount struct {
	Host  string
	Count int
}

// HotSignalAggregate renders the recorded heat judgements by term so the reporter
// quotes the weights the payloads carry instead of inventing or omitting them.
type HotSignalAggregate struct {
	Terms          []HotSignalTerm
	Signals        int
	UnknownWeights int
}

type HotSignalTerm struct {
	Term       string
	Weight     float64
	HasWeight  bool
	Placements []string
	SourceURLs []string
}

const maxRecordHosts = 10

type crawlResultPayload struct {
	Pages []struct {
		URL           string `json:"url"`
		Content       string `json:"content"`
		ContentHash   string `json:"content_hash"`
		SkippedReason string `json:"skipped_reason"`
	} `json:"pages"`
}

type collectSignalsInput struct {
	Keywords   []string `json:"keywords"`
	HotSignals []struct {
		Term      string   `json:"term"`
		Weight    *float64 `json:"weight"`
		Source    string   `json:"source"`
		SourceURL string   `json:"source_url"`
	} `json:"hot_signals"`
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
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Status != database.ToolcallStatusFinished {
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
	agg.HotSignals = aggregateHotSignals(calls, taskID)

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
	pageHashes := CrawlPageContentHashes(calls, taskID)

	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Name != CollectResultToolName || call.Status != database.ToolcallStatusFinished {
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

			recordType, _ := record["record_type"].(string)
			recordType = strings.TrimSpace(recordType)
			if recordType != "" {
				typeCounts[recordType]++
			} else {
				agg.UntypedRows++
			}
			if sourceURL := recordSourceURL(record); sourceURL != "" {
				sourceURLs[sourceURL] = struct{}{}
				if host := coverageHost(sourceURL); host != "" {
					hostCounts[host]++
				}
			}
			if raw, ok := record["content_hash"]; ok && !emptyRecordValue(raw) {
				value, isString := raw.(string)
				if !isString || !validContentHash(value) {
					continue
				}
				if contentHashVerified(value, pageHashes) {
					agg.ContentHashesVerified++
				} else {
					agg.ContentHashesUnverified++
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

// CrawlPageContentHashes returns the content hashes a task's finished crawl results
// produced. Each hash is either the content_hash the crawl engine reported (over
// the full page markdown up to its 1 MiB body cap) or sha256 of the page's
// content string after JSON decoding: the exact UTF-8 bytes the agent saw, with
// no trimming or re-encoding, after the crawl tool's 16000-byte truncation. Both
// sets are kept because a record may quote either value.
func CrawlPageContentHashes(calls []database.Toolcall, taskID int64) map[string]struct{} {
	hashes := map[string]struct{}{}
	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Name != CrawlToolName || call.Status != database.ToolcallStatusFinished {
			continue
		}
		var payload crawlResultPayload
		if err := json.Unmarshal([]byte(call.Result), &payload); err != nil {
			continue
		}
		for _, page := range payload.Pages {
			if hash := normalizeContentHash(page.ContentHash); hash != "" {
				hashes[hash] = struct{}{}
			}
			if page.Content != "" {
				hashes[contentHashOf(page.Content)] = struct{}{}
			}
		}
	}
	return hashes
}

func contentHashOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return fmt.Sprintf("sha256:%x", sum[:])
}

func normalizeContentHash(hash string) string {
	return strings.ToLower(strings.TrimSpace(hash))
}

func contentHashVerified(hash string, pageHashes map[string]struct{}) bool {
	if !validContentHash(hash) {
		return false
	}
	_, ok := pageHashes[normalizeContentHash(hash)]
	return ok
}

// StripUnverifiedContentHashes removes content_hash values no crawl page of the
// task produced, returning how many were removed.
func StripUnverifiedContentHashes(records []map[string]any, pageHashes map[string]struct{}) int {
	removed := 0
	for _, record := range records {
		if record == nil {
			continue
		}
		value, ok := record["content_hash"]
		if !ok {
			continue
		}
		hash, isString := value.(string)
		if !isString || !contentHashVerified(hash, pageHashes) {
			if emptyRecordValue(value) {
				continue
			}
			delete(record, "content_hash")
			removed++
		}
	}
	return removed
}

func aggregateHotSignals(calls []database.Toolcall, taskID int64) HotSignalAggregate {
	type accumulator struct {
		hasWeight  bool
		weight     float64
		placements map[string]struct{}
		sourceURLs map[string]struct{}
	}
	terms := map[string]*accumulator{}
	termFor := func(raw string) (*accumulator, bool) {
		term := strings.ToLower(strings.TrimSpace(raw))
		if term == "" {
			return nil, false
		}
		acc, ok := terms[term]
		if !ok {
			acc = &accumulator{placements: map[string]struct{}{}, sourceURLs: map[string]struct{}{}}
			terms[term] = acc
		}
		return acc, true
	}

	agg := HotSignalAggregate{}
	for _, call := range calls {
		if !call.TaskID.Valid || call.TaskID.Int64 != taskID || call.Name != CollectResultToolName || call.Status != database.ToolcallStatusFinished {
			continue
		}
		var payload collectSignalsInput
		if err := json.Unmarshal(call.Args, &payload); err != nil {
			continue
		}
		for _, keyword := range payload.Keywords {
			_, _ = termFor(keyword)
		}
		for _, signal := range payload.HotSignals {
			acc, ok := termFor(signal.Term)
			if !ok {
				continue
			}
			agg.Signals++
			if signal.Weight != nil {
				acc.hasWeight = true
				acc.weight += *signal.Weight
			}
			if placement := strings.TrimSpace(signal.Source); placement != "" {
				acc.placements[placement] = struct{}{}
			}
			if sourceURL := strings.TrimSpace(signal.SourceURL); sourceURL != "" {
				acc.sourceURLs[sourceURL] = struct{}{}
			}
		}
	}

	for term, acc := range terms {
		if !acc.hasWeight {
			agg.UnknownWeights++
		}
		agg.Terms = append(agg.Terms, HotSignalTerm{
			Term:       term,
			Weight:     acc.weight,
			HasWeight:  acc.hasWeight,
			Placements: sortedKeys(acc.placements),
			SourceURLs: sortedKeys(acc.sourceURLs),
		})
	}
	sort.Slice(agg.Terms, func(i, j int) bool {
		if agg.Terms[i].HasWeight != agg.Terms[j].HasWeight {
			return agg.Terms[i].HasWeight
		}
		if agg.Terms[i].Weight != agg.Terms[j].Weight {
			return agg.Terms[i].Weight > agg.Terms[j].Weight
		}
		return agg.Terms[i].Term < agg.Terms[j].Term
	})
	return agg
}

func sortedKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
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
	b.WriteString(a.hotSignalsGroundTruthBlock())
	b.WriteString("rows: url | collected | skipped | skip reasons\n")
	for _, row := range a.Rows {
		fmt.Fprintf(&b, "%s | %d | %d | %s\n", row.URL, row.Collected, row.Skipped, formatSkipReasons(row.SkipReasons))
	}
	b.WriteString("Numbers in the report must be copied from this block; do not estimate, average or invent a figure.")

	return b.String()
}

func (a *CoverageAggregate) recordsGroundTruthBlock() string {
	var b strings.Builder
	fmt.Fprintf(&b, "records: total=%d distinct=%d source_urls=%d hosts=%d untyped=%d\n", a.Records.TotalRows, a.Records.DistinctRows, a.Records.SourceURLs, a.Records.DistinctHosts, a.Records.UntypedRows)
	if len(a.Records.RecordTypes) > 0 {
		parts := make([]string, 0, len(a.Records.RecordTypes))
		for _, recordType := range a.Records.RecordTypes {
			parts = append(parts, fmt.Sprintf("%s=%d", recordType.Type, recordType.Count))
		}
		b.WriteString("record types: " + strings.Join(parts, ", ") + "\n")
	} else {
		b.WriteString("record types: none recorded\n")
	}
	fmt.Fprintf(&b, "content hashes: verified=%d unverified=%d\n", a.Records.ContentHashesVerified, a.Records.ContentHashesUnverified)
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

func (a *CoverageAggregate) hotSignalsGroundTruthBlock() string {
	var b strings.Builder
	if len(a.HotSignals.Terms) == 0 {
		b.WriteString("hot signals: none recorded; weights_unknown=0\n")
		return b.String()
	}
	fmt.Fprintf(&b, "hot signals: terms=%d signals=%d weights_unknown=%d\n", len(a.HotSignals.Terms), a.HotSignals.Signals, a.HotSignals.UnknownWeights)
	b.WriteString("hot signal weights: term | weight | placements | source_urls\n")
	for _, term := range a.HotSignals.Terms {
		weight := "unknown"
		if term.HasWeight {
			weight = strconv.FormatFloat(term.Weight, 'g', 6, 64)
		}
		placements := "none"
		if len(term.Placements) > 0 {
			placements = strings.Join(term.Placements, "; ")
		}
		sourceURLs := "none"
		if len(term.SourceURLs) > 0 {
			sourceURLs = strings.Join(term.SourceURLs, ", ")
		}
		fmt.Fprintf(&b, "%s | %s | %s | %s\n", term.Term, weight, placements, sourceURLs)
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

	if a.Records.TotalRows > 0 {
		b.WriteString("\n## Records (computed)\n\n")
		b.WriteString("| record_type | rows |\n")
		b.WriteString("| --- | --- |\n")
		for _, recordType := range a.Records.RecordTypes {
			fmt.Fprintf(&b, "| %s | %d |\n", recordType.Type, recordType.Count)
		}
		if a.Records.UntypedRows > 0 {
			fmt.Fprintf(&b, "| (untyped) | %d |\n", a.Records.UntypedRows)
		}
		fmt.Fprintf(&b, "| **Total** | **%d** |\n", a.Records.TotalRows)
		b.WriteString("\n")
		fmt.Fprintf(&b, "Content hashes verified against this task's crawl pages: verified=%d unverified=%d.\n", a.Records.ContentHashesVerified, a.Records.ContentHashesUnverified)
	}

	if len(a.HotSignals.Terms) > 0 {
		b.WriteString("\n## Hot signals (computed)\n\n")
		fmt.Fprintf(&b, "Weights are summed per term from the finished `collect_result` payloads; weights_unknown=%d.\n\n", a.HotSignals.UnknownWeights)
		b.WriteString("| Term | Weight | Placements | Source URLs |\n")
		b.WriteString("| --- | --- | --- | --- |\n")
		for _, term := range a.HotSignals.Terms {
			weight := "unknown"
			if term.HasWeight {
				weight = strconv.FormatFloat(term.Weight, 'g', 6, 64)
			}
			placements := "none"
			if len(term.Placements) > 0 {
				placements = strings.Join(term.Placements, "; ")
			}
			sourceURLs := "none"
			if len(term.SourceURLs) > 0 {
				sourceURLs = strings.Join(term.SourceURLs, ", ")
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", term.Term, weight, placements, sourceURLs)
		}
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
