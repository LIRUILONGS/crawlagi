package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"
)

// runSummary is the machine-readable contract the prompt matrix aggregates.
// Keep these keys stable: eval/prompt-ab.sh reads them field by field.
type runSummary struct {
	Model          string   `json:"model"`
	Prompt         string   `json:"prompt"`
	PromptSHA256   string   `json:"prompt_sha256"`
	Target         string   `json:"target"`
	Exit           int      `json:"exit"`
	FirstTool      string   `json:"first_tool"`
	CrawlCalls     int      `json:"crawl_calls"`
	Turns          int      `json:"turns"`
	Deviations     int      `json:"deviations"`
	GateRefusals   int      `json:"gate_refusals"`
	Keywords       int      `json:"keywords"`
	PayloadIssues  []string `json:"payload_issues"`
	PagesCollected int      `json:"pages_collected"`
	DurationS      float64  `json:"duration_s"`
	StartedAt      string   `json:"started_at"`
}

type runMeta struct {
	model        string
	prompt       string
	promptSHA256 string
	target       string
	started      time.Time
	duration     time.Duration
}

func newRunSummary(tr *transcript, meta runMeta) runSummary {
	issues := tr.PayloadIssues
	if issues == nil {
		issues = []string{}
	}

	pages := 0
	if tr.CollectResult != nil {
		pages = tr.CollectResult.PagesCollected
	}

	return runSummary{
		Model:          meta.model,
		Prompt:         meta.prompt,
		PromptSHA256:   meta.promptSHA256,
		Target:         meta.target,
		Exit:           tr.ExitCode,
		FirstTool:      tr.Verdict.FirstTool,
		CrawlCalls:     tr.Verdict.CrawlCalls,
		Turns:          tr.Verdict.Turns,
		Deviations:     tr.Verdict.Deviations,
		GateRefusals:   tr.Verdict.GateRefusals,
		Keywords:       tr.Verdict.Keywords,
		PayloadIssues:  issues,
		PagesCollected: pages,
		DurationS:      meta.duration.Seconds(),
		StartedAt:      meta.started.UTC().Format(time.RFC3339),
	}
}

// writeSummary emits one object for a single run and an array for repeats, so a
// reader can always decode either shape without guessing from the file name.
// The shape follows -repeat, not the number of runs that actually completed.
func writeSummary(path string, summaries []runSummary, repeat int) error {
	if path == "" {
		return nil
	}

	var payload any = summaries
	if repeat == 1 && len(summaries) == 1 {
		payload = summaries[0]
	}

	blob, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(blob, '\n'), 0o644)
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)

	return hex.EncodeToString(sum[:])
}
