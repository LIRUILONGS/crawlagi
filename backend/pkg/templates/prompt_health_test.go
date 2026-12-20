// Package templates_test holds the prompt health suite. Where templates_test.go
// answers "does this template still render?", these checks answer "is this
// prompt still fit for the product we ship?" — no stale tool, no security-domain
// leftover, the doctrine's sections intact, within its size budget, and only
// declared placeholders. Every check is a pure function over (name, content),
// so a violation can be planted in a string and the checker proven to catch it.
package templates_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"crawlagi/pkg/templates"
	"crawlagi/pkg/templates/validator"
)

type promptHealthFile struct {
	promptType templates.PromptType
	name       string
	content    string
}

// promptHealthFiles reads every shipped template from the embedded FS through
// LoadDefaultPromptsMap, so a newly added prompts/*.tmpl is covered without a
// registration step.
func promptHealthFiles(t *testing.T) []promptHealthFile {
	t.Helper()

	prompts, err := templates.LoadDefaultPromptsMap()
	if err != nil {
		t.Fatalf("load default prompts: %v", err)
	}

	files := make([]promptHealthFile, 0, len(prompts))
	for promptType, content := range prompts {
		files = append(files, promptHealthFile{
			promptType: promptType,
			name:       string(promptType) + ".tmpl",
			content:    content,
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })

	// The suite was specified over the 40 shipped files; a smaller read means the
	// embed fell out of sync, not that the product shrank.
	if len(files) < 40 {
		t.Fatalf("read %d prompt templates, expected the 40 shipped files", len(files))
	}

	return files
}

func promptHealthTypeOf(name string) templates.PromptType {
	return templates.PromptType(strings.TrimSuffix(name, ".tmpl"))
}

// promptHealthRoleFor maps a prompt type to the executor-backed role it runs as.
// Question prompts share their agent's executor: they travel in the same run and
// the same tool set. Types absent here (adviser, reflector, summarizer,
// toolcall_fixer and the pure tool prompts) have no executor of their own and
// only talk *about* tools, so they are not tool-checked.
var promptHealthRoleFor = map[templates.PromptType]string{
	templates.PromptTypePrimaryAgent:      "primary_agent",
	templates.PromptTypeAssistant:         "assistant",
	templates.PromptTypeCrawler:           "crawler",
	templates.PromptTypeQuestionCrawler:   "crawler",
	templates.PromptTypeCoder:             "coder",
	templates.PromptTypeQuestionCoder:     "coder",
	templates.PromptTypeInstaller:         "installer",
	templates.PromptTypeQuestionInstaller: "installer",
	templates.PromptTypeSearcher:          "searcher",
	templates.PromptTypeQuestionSearcher:  "searcher",
	templates.PromptTypeMemorist:          "memorist",
	templates.PromptTypeQuestionMemorist:  "memorist",
	templates.PromptTypeGenerator:         "generator",
	templates.PromptTypeSubtasksGenerator: "generator",
	templates.PromptTypeRefiner:           "refiner",
	templates.PromptTypeSubtasksRefiner:   "refiner",
	templates.PromptTypeReporter:          "reporter",
	templates.PromptTypeTaskReporter:      "reporter",
	templates.PromptTypeDatasetCurator:    "dataset_curator",
	templates.PromptTypeEnricher:          "enricher",
	templates.PromptTypeQuestionEnricher:  "enricher",
}

// promptHealthAllowedTools mirrors backend/pkg/tools/tools.go. Choice: hard-coded
// with the source function named on each row, not derived from the source. The
// tool sets are assembled inside struct literals behind a live database and
// Docker client, so they cannot be called from a unit test; a source scraper
// would break on the next refactor. promptHealthToolVariable below closes the
// loop on the invocation path (a {{.SomeToolName}} that names a tool the role
// does not get), so the mapping is exercised, not just asserted.
var promptHealthAllowedTools = map[string]map[string]struct{}{
	"primary_agent": promptHealthSet( // GetPrimaryExecutor
		"done", "ask", "advice", "coder", "maintenance", "memorist", "crawler", "search",
	),
	"assistant": promptHealthSet( // GetAssistantExecutor, union of the UseAgents and direct branches
		"terminal", "file", "browser", "advice", "coder", "maintenance", "memorist", "crawler",
		"search", "search_in_memory", "search_guide", "search_answer", "search_code", "web_search",
		"get_flow_status", "stop_flow", "submit_flow_input", "patch_flow_subtasks", "wait_flow_completion",
	),
	"crawler": promptHealthSet( // GetCrawlerExecutor
		"collect_result", "advice", "coder", "maintenance", "memorist", "search", "terminal", "file",
		"crawl", "browser", "store_guide", "search_guide", "graphiti_search", "web_search",
	),
	"coder": promptHealthSet( // GetCoderExecutor
		"code_result", "advice", "maintenance", "memorist", "search", "terminal", "file",
		"browser", "search_code", "store_code", "graphiti_search",
	),
	"installer": promptHealthSet( // GetInstallerExecutor
		"maintenance_result", "advice", "memorist", "search", "terminal", "file",
		"browser", "store_guide", "search_guide",
	),
	"searcher": promptHealthSet( // GetSearcherExecutor
		"search_result", "memorist", "browser", "web_search", "search_answer", "store_answer",
	),
	"memorist": promptHealthSet( // GetMemoristExecutor
		"memorist_result", "terminal", "file", "search_in_memory", "graphiti_search",
	),
	"generator": promptHealthSet( // GetGeneratorExecutor
		"memorist", "search", "subtask_list", "terminal", "file", "browser",
	),
	"refiner": promptHealthSet( // GetRefinerExecutor
		"memorist", "search", "subtask_patch", "terminal", "file", "browser",
	),
	"enricher": promptHealthSet( // GetEnricherExecutor
		"enricher_result", "terminal", "file", "search_in_memory", "graphiti_search", "browser",
	),
	"reporter": promptHealthSet( // GetReporterExecutor
		"report_result",
	),
	"dataset_curator": promptHealthSet( // GetDatasetCuratorExecutor
		"dataset_result",
	),
}

func promptHealthSet(names ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	return set
}

// promptHealthToolVariable maps each *ToolName template variable to the tool it
// renders. The values are the constants in backend/pkg/tools/registry.go.
var promptHealthToolVariable = map[string]string{
	"FinalyToolName":             "done",
	"AskUserToolName":            "ask",
	"MaintenanceToolName":        "maintenance",
	"MaintenanceResultToolName":  "maintenance_result",
	"CoderToolName":              "coder",
	"CodeResultToolName":         "code_result",
	"CrawlerToolName":            "crawler",
	"CollectResultToolName":      "collect_result",
	"AdviceToolName":             "advice",
	"MemoristToolName":           "memorist",
	"MemoristResultToolName":     "memorist_result",
	"CrawlToolName":              "crawl",
	"BrowserToolName":            "browser",
	"WebSearchToolName":          "web_search",
	"SearchToolName":             "search",
	"SearchResultToolName":       "search_result",
	"EnricherToolName":           "enricher_result",
	"SearchInMemoryToolName":     "search_in_memory",
	"SearchGuideToolName":        "search_guide",
	"StoreGuideToolName":         "store_guide",
	"SearchAnswerToolName":       "search_answer",
	"StoreAnswerToolName":        "store_answer",
	"SearchCodeToolName":         "search_code",
	"StoreCodeToolName":          "store_code",
	"GraphitiSearchToolName":     "graphiti_search",
	"ReportResultToolName":       "report_result",
	"DatasetResultToolName":      "dataset_result",
	"SubtaskListToolName":        "subtask_list",
	"SubtaskPatchToolName":       "subtask_patch",
	"TerminalToolName":           "terminal",
	"FileToolName":               "file",
	"GetFlowStatusToolName":      "get_flow_status",
	"StopFlowToolName":           "stop_flow",
	"SubmitFlowInputToolName":    "submit_flow_input",
	"PatchFlowSubtasksToolName":  "patch_flow_subtasks",
	"WaitFlowCompletionToolName": "wait_flow_completion",
}

// promptHealthAlwaysStale are tool names no template may carry, whatever its
// role: hunt and sploitus were retired from the product, and hack_result and
// pentester never existed here. They are scanned in all 39 templates.
var promptHealthAlwaysStale = []string{"hunt", "sploitus", "hack_result", "pentester"}

// promptHealthRoleScopedTools are names that are legitimate only where the role
// is offered the tool. They are scanned in the executor-backed templates.
var promptHealthRoleScopedTools = []string{"browser", "web_search"}

// promptHealthStaleToolRE indexes both vocabularies. Plain-English tool words —
// search, file, terminal, advice, crawl, crawler, memorist — are deliberately
// absent: the prompts use them as concepts ("the crawl frontier"), not as calls,
// and the placeholder scan below covers every real invocation path. Matching
// them literally would flag prose and teach nothing.
var promptHealthStaleToolRE = func() map[string]*regexp.Regexp {
	terms := append(append([]string{}, promptHealthAlwaysStale...), promptHealthRoleScopedTools...)
	res := make(map[string]*regexp.Regexp, len(terms))
	for _, tool := range terms {
		res[tool] = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(tool) + `\b`)
	}
	return res
}()

func promptHealthToolViolations(name, content string) []string {
	var violations []string
	for _, tool := range promptHealthAlwaysStale {
		if promptHealthStaleToolRE[tool].MatchString(content) {
			violations = append(violations,
				fmt.Sprintf("%s mentions retired tool %q, which no role is offered", name, tool))
		}
	}

	role, ok := promptHealthRoleFor[promptHealthTypeOf(name)]
	if !ok {
		return violations
	}
	allowed := promptHealthAllowedTools[role]

	for _, tool := range promptHealthRoleScopedTools {
		if !promptHealthStaleToolRE[tool].MatchString(content) {
			continue
		}
		if _, ok := allowed[tool]; ok {
			continue
		}
		violations = append(violations,
			fmt.Sprintf("%s mentions tool %q, which role %q is not offered", name, tool, role))
	}

	used, err := validator.ExtractTemplateVariables(content)
	if err != nil {
		return append(violations, fmt.Sprintf("%s: cannot parse placeholders: %v", name, err))
	}
	for _, variable := range used {
		tool, ok := promptHealthToolVariable[variable]
		if !ok {
			continue
		}
		if _, ok := allowed[tool]; ok {
			continue
		}
		violations = append(violations,
			fmt.Sprintf("%s invokes {{.%s}} (tool %q), which role %q is not offered", name, variable, tool, role))
	}

	return violations
}

type promptHealthSecurityTerm struct {
	label string
	re    *regexp.Regexp
}

// promptHealthSecurityTerms are the offensive-security vocabulary CrawlAGI left
// behind. "payload" is matched only in an offensive collocation: the prompts
// legitimately speak of a tool-call or result "payload", and that is not a
// pentest artefact.
var promptHealthSecurityTerms = []promptHealthSecurityTerm{
	{"penetration", regexp.MustCompile(`(?i)\bpenetration\b`)},
	{"pentest", regexp.MustCompile(`(?i)pentest(?:er|ers|ing|s)?`)},
	{"vulnerability", regexp.MustCompile(`(?i)\bvulnerabilit(?:y|ies)\b`)},
	{"exploit", regexp.MustCompile(`(?i)\bexploit(?:s|ed|ing|ation|ations)?\b`)},
	{"offensive payload", regexp.MustCompile(`(?i)\b(?:malicious|attack|attacking|reverse[- ]shell|weaponized|weaponised|code[- ]execution|shell)\s+payloads?\b|\bpayloads?\s+(?:delivery|injection|execution|staging)\b|\bdeliver(?:ing|ed)?\s+(?:an?|the)\s+payload\b`)},
	{"Kali", regexp.MustCompile(`(?i)\bkali\b`)},
	{"nmap", regexp.MustCompile(`(?i)\bnmap\b`)},
	{"metasploit", regexp.MustCompile(`(?i)\bmetasploit\b`)},
	{"sqlmap", regexp.MustCompile(`(?i)\bsqlmap\b`)},
	{"ffuf", regexp.MustCompile(`(?i)\bffuf\b`)},
	{"gobuster", regexp.MustCompile(`(?i)\bgobuster\b`)},
	{"reverse shell", regexp.MustCompile(`(?i)reverse\s+shell`)},
	{"privilege escalation", regexp.MustCompile(`(?i)privilege\s+escalation`)},
	{"CVE", regexp.MustCompile(`\bCVE(?:-\d{4}-\d+)?\b`)},
	{"attack surface", regexp.MustCompile(`(?i)attack\s+surface`)},
	{"target host", regexp.MustCompile(`(?i)target\s+host`)},
	{"scope of work", regexp.MustCompile(`(?i)scope\s+of\s+work`)},
}

// promptHealthSecurityAllowList names the literal identifiers that are not
// prose. image_chooser's DefaultImageForPentest is the variable for the default
// collection image; the word is part of an identifier and is masked before the
// prose scan, so a real "pentest" sentence in the same file is still caught.
var promptHealthSecurityAllowList = map[string][]string{
	"image_chooser.tmpl": {"DefaultImageForPentest"},
}

func promptHealthSecurityViolations(name, content string) []string {
	masked := content
	for _, literal := range promptHealthSecurityAllowList[name] {
		masked = strings.ReplaceAll(masked, literal, strings.Repeat("x", len(literal)))
	}

	var violations []string
	for _, term := range promptHealthSecurityTerms {
		if loc := term.re.FindStringIndex(masked); loc != nil {
			violations = append(violations,
				fmt.Sprintf("%s contains forbidden security term %q (byte offset %d)", name, term.label, loc[0]))
		}
	}
	return violations
}

type promptHealthSection struct {
	label string
	re    *regexp.Regexp
}

// promptHealthRequiredSections pins the doctrine a future edit must not delete.
// Each section is a case-insensitive heading regex, so wording may move but the
// heading and its topic must survive.
var promptHealthRequiredSections = map[templates.PromptType][]promptHealthSection{
	templates.PromptTypeCrawler: {
		{"fetch channel", regexp.MustCompile(`(?im)^#{2,}\s*fetch\s+channel\b`)},
		{"keyword and heat", regexp.MustCompile(`(?im)^#{2,}\s*keywords?\s+and\s+heat\b`)},
		{"honesty and accounting", regexp.MustCompile(`(?im)^#{2,}\s*evidence\s+and\s+accounting\b`)},
		{"structured data", regexp.MustCompile(`(?im)^#{2,}\s*structured\s+data\b`)},
		{"exit", regexp.MustCompile(`(?im)^#{2,}\s*exit\b`)},
	},
	templates.PromptTypePrimaryAgent: {
		{"delegation", regexp.MustCompile(`(?im)^#{2,}[^\n]*\bdelegation\b`)},
		{"completion", regexp.MustCompile(`(?im)^#{2,}[^\n]*completion requirements\b`)},
	},
	templates.PromptTypeReporter: {
		{"scope", regexp.MustCompile(`(?i)##\s+scope\b`)},
		{"coverage", regexp.MustCompile(`(?i)##\s+coverage\b`)},
		{"keywords", regexp.MustCompile(`(?i)##\s+keywords\b`)},
		{"source mix", regexp.MustCompile(`(?i)##\s+source\s+mix\b`)},
		{"caveats", regexp.MustCompile(`(?i)##\s+caveats\b`)},
		{"gaps", regexp.MustCompile(`(?i)##\s+gaps\b`)},
		{"evidence index", regexp.MustCompile(`(?i)##\s+evidence\s+index\b`)},
		{"records", regexp.MustCompile(`(?i)##\s+records\b`)},
	},
	templates.PromptTypeGenerator: {
		{"subtasks", regexp.MustCompile(`(?im)^#{2,}[^\n]*\bsubtask requirements\b`)},
	},
}

func promptHealthSectionViolations(name, content string) []string {
	var violations []string
	for _, section := range promptHealthRequiredSections[promptHealthTypeOf(name)] {
		if !section.re.MatchString(content) {
			violations = append(violations,
				fmt.Sprintf("%s is missing required section %q (regex %s)", name, section.label, section.re.String()))
		}
	}
	return violations
}

// promptHealthRequiredPhrases pins the depth instructions that make the report
// useful beyond its section headings. A phrase is deliberately literal here so
// deleting the requirement is a test failure, not a silent quality regression.
var promptHealthRequiredPhrases = map[templates.PromptType][]string{
	templates.PromptTypeCrawler: {
		"STRUCTURED DATA",
		"up to 200 rows per payload",
		"Operator-supplied ids are binding",
		"out_of_scope: true",
		"record_type",
		"record_fingerprint",
		"Every record must carry `record_type`",
		"every row a file holds must be submitted through `collect_result.records`",
		"citing a data file as evidence is not a delivery",
		"do not stop at a subset already written to the file",
		"computed from a crawl result's page content",
		"must not be fetched by `browser` or the terminal either",
	},
	templates.PromptTypeReporter: {
		"every distinct term",
		"GROUND TRUTH",
		"authoritative",
		"not recomputed",
		"record count",
		"record types",
		"top source hosts",
		"no keywords were recorded",
		"hot signals",
		"never write `unknown` for a term the block marks with a weight",
		"list at most the upper bound of that range",
		"Lead `## Records` with the operator-requested deliverable",
		"when the operator asked for keywords rather than entities",
		"lead with the count of keyword rows delivered in `## Keywords`",
		"Never lead with a supporting type's row count",
	},
	templates.PromptTypeGenerator: {
		"manifest",
		"expected id list",
		"subtask's description",
		"operator's goal sets the plan",
		"operator's requested counts",
		"at most one substitution",
		"before the page-budget share runs out",
		"extra stores",
		"six subtasks",
		"at most 20 pages",
		"120 pages",
	},
	templates.PromptTypeSubtasksGenerator: {
		"Never plan more than six subtasks",
		"at most 20 pages",
		"120 pages",
	},
	templates.PromptTypeDatasetCurator: {
		"One item per entity",
		"source_url",
		"out_of_scope",
		"未知",
		"split across tasks",
		"`items` must be non-empty",
		"`stats.total` equal to `len(items)`",
		"`per_type` is keyed by the item's `record_type`",
		"`per_source` is keyed by the item's `source_url`",
		"`stats.per_type` or `stats.per_source` entries do not sum to `stats.total`",
		"record_fingerprint",
		"content_hash",
	},
}

func promptHealthPhraseViolations(name, content string) []string {
	var violations []string
	for _, phrase := range promptHealthRequiredPhrases[promptHealthTypeOf(name)] {
		if !strings.Contains(content, phrase) {
			violations = append(violations, fmt.Sprintf("%s is missing required phrase %q", name, phrase))
		}
	}
	return violations
}

// Ceilings guard against re-bloat, not a target: the crawler stays under 20 KiB
// and every other prompt under 25 KiB, so a future edit cannot quietly double
// the context an agent must hold. They are generous against the current sizes
// on purpose; the point is to catch a rewrite, not to force a trim.
const (
	promptHealthCrawlerCeiling = 20 * 1024
	promptHealthDefaultCeiling = 25 * 1024
)

func promptHealthSizeViolation(name, content string) string {
	ceiling := promptHealthDefaultCeiling
	if promptHealthTypeOf(name) == templates.PromptTypeCrawler {
		ceiling = promptHealthCrawlerCeiling
	}
	if len(content) > ceiling {
		return fmt.Sprintf("%s is %d bytes, over its %d-byte ceiling", name, len(content), ceiling)
	}
	return ""
}

func promptHealthPlaceholderViolations(name, content string) []string {
	promptType := promptHealthTypeOf(name)
	declared, ok := templates.PromptVariables[promptType]
	if !ok {
		return []string{fmt.Sprintf("%s has no PromptVariables entry for %s", name, promptType)}
	}

	used, err := validator.ExtractTemplateVariables(content)
	if err != nil {
		return []string{fmt.Sprintf("%s: cannot extract placeholders: %v", name, err)}
	}

	usedSet := make(map[string]struct{}, len(used))
	for _, variable := range used {
		usedSet[variable] = struct{}{}
	}
	declaredSet := make(map[string]struct{}, len(declared))
	for _, variable := range declared {
		declaredSet[variable] = struct{}{}
	}

	var violations []string
	for _, variable := range used {
		if _, ok := declaredSet[variable]; !ok {
			violations = append(violations,
				fmt.Sprintf("%s uses {{.%s}}, which is not declared for %s", name, variable, promptType))
		}
	}
	for _, variable := range declared {
		if _, ok := usedSet[variable]; !ok {
			violations = append(violations,
				fmt.Sprintf("%s declares %s for %s but never uses it", name, variable, promptType))
		}
	}
	return violations
}

func TestPromptHealth_NoStaleToolReferences(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			for _, violation := range promptHealthToolViolations(file.name, file.content) {
				t.Error(violation)
			}
		})
	}
}

func TestPromptHealth_NoSecurityDomainLeftovers(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			for _, violation := range promptHealthSecurityViolations(file.name, file.content) {
				t.Error(violation)
			}
		})
	}
}

func TestPromptHealth_RequiredSectionsPresent(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			for _, violation := range promptHealthSectionViolations(file.name, file.content) {
				t.Error(violation)
			}
		})
	}
}

func TestPromptHealth_SizeWithinCeiling(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			if violation := promptHealthSizeViolation(file.name, file.content); violation != "" {
				t.Error(violation)
			}
		})
	}
}

func TestPromptHealth_RequiredPhrasesPresent(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			for _, violation := range promptHealthPhraseViolations(file.name, file.content) {
				t.Error(violation)
			}
		})
	}
}

func TestPromptHealth_PlaceholderHygiene(t *testing.T) {
	for _, file := range promptHealthFiles(t) {
		file := file
		t.Run(string(file.promptType), func(t *testing.T) {
			for _, violation := range promptHealthPlaceholderViolations(file.name, file.content) {
				t.Error(violation)
			}
		})
	}
}

// TestPromptHealth_RoleMapCoversEveryExecutorBackedPrompt keeps the hand-written
// mirror from silently losing a role: every mapped prompt must name an allowed
// set, and every allowed set must be reachable from a shipped prompt.
func TestPromptHealth_RoleMapCoversEveryExecutorBackedPrompt(t *testing.T) {
	reachable := make(map[string]struct{}, len(promptHealthAllowedTools))
	for promptType, role := range promptHealthRoleFor {
		if _, ok := templates.PromptVariables[promptType]; !ok {
			t.Errorf("%s is mapped to role %q but has no PromptVariables entry", promptType, role)
		}
		if _, ok := promptHealthAllowedTools[role]; !ok {
			t.Errorf("%s maps to role %q, which has no allowed tool set", promptType, role)
		}
		reachable[role] = struct{}{}
	}
	for role := range promptHealthAllowedTools {
		if _, ok := reachable[role]; !ok {
			t.Errorf("allowed tool set for role %q is unreachable from any prompt", role)
		}
	}
	if len(promptHealthAllowedTools) != 12 {
		t.Errorf("expected 12 executor-backed roles, have %d", len(promptHealthAllowedTools))
	}
}

// TestPromptHealth_CheckersDetectPlantedViolations feeds each checker a planted
// violation and requires it to be reported. Without this, a checker that quietly
// returned nil would pass every shipped template and prove nothing.
func TestPromptHealth_CheckersDetectPlantedViolations(t *testing.T) {
	t.Run("browser mention where the role has none", func(t *testing.T) {
		violations := promptHealthToolViolations("reporter.tmpl", "Read one page with the browser tool.")
		if !promptHealthAnyContains(violations, `"browser"`) {
			t.Fatalf("browser mention not caught: %v", violations)
		}
	})

	t.Run("retired hunt mention in crawler", func(t *testing.T) {
		violations := promptHealthToolViolations("crawler.tmpl", "Use the hunt tool to enumerate hosts.")
		if !promptHealthAnyContains(violations, `"hunt"`) {
			t.Fatalf("hunt mention not caught: %v", violations)
		}
	})

	t.Run("web_search where the role has none", func(t *testing.T) {
		violations := promptHealthToolViolations("primary_agent.tmpl", "Call web_search before delegating.")
		if !promptHealthAnyContains(violations, `"web_search"`) {
			t.Fatalf("web_search mention not caught: %v", violations)
		}
	})

	t.Run("tool placeholder the role is not offered", func(t *testing.T) {
		violations := promptHealthToolViolations("crawler.tmpl", "Finish with {{.ReportResultToolName}}.")
		if !promptHealthAnyContains(violations, "ReportResultToolName") {
			t.Fatalf("unauthorised tool placeholder not caught: %v", violations)
		}
	})

	t.Run("pentest prose", func(t *testing.T) {
		violations := promptHealthSecurityViolations("reporter.tmpl", "Run a pentest against the target.")
		if !promptHealthAnyContains(violations, `"pentest"`) {
			t.Fatalf("pentest term not caught: %v", violations)
		}
	})

	t.Run("reverse shell prose", func(t *testing.T) {
		violations := promptHealthSecurityViolations("reporter.tmpl", "Drop into a reverse shell and escalate.")
		if !promptHealthAnyContains(violations, `"reverse shell"`) {
			t.Fatalf("reverse shell term not caught: %v", violations)
		}
	})

	t.Run("allow-listed identifier is not prose", func(t *testing.T) {
		violations := promptHealthSecurityViolations("image_chooser.tmpl", "default to `{{.DefaultImageForPentest}}`")
		if len(violations) != 0 {
			t.Fatalf("the DefaultImageForPentest identifier must be allow-listed: %v", violations)
		}
	})

	t.Run("a missing crawler section", func(t *testing.T) {
		violations := promptHealthSectionViolations("crawler.tmpl", "## FETCH CHANNEL\n\n## EXIT\n")
		if !promptHealthAnyContains(violations, `"keyword and heat"`) {
			t.Fatalf("missing section not caught: %v", violations)
		}
	})

	t.Run("an oversize crawler", func(t *testing.T) {
		content := strings.Repeat("x", promptHealthCrawlerCeiling+1)
		if violation := promptHealthSizeViolation("crawler.tmpl", content); violation == "" {
			t.Fatalf("oversize crawler not caught")
		}
	})

	t.Run("a reporter prompt without the every-distinct-term clause", func(t *testing.T) {
		prompts, err := templates.LoadDefaultPromptsMap()
		if err != nil {
			t.Fatalf("load default prompts: %v", err)
		}
		planted := strings.Replace(prompts[templates.PromptTypeReporter], "every distinct term", "", 1)
		violations := promptHealthPhraseViolations("reporter.tmpl", planted)
		if !promptHealthAnyContains(violations, `"every distinct term"`) {
			t.Fatalf("the missing every-distinct-term clause was not caught: %v", violations)
		}
	})

	t.Run("an undeclared placeholder", func(t *testing.T) {
		violations := promptHealthPlaceholderViolations("crawler.tmpl", "{{.NotDeclaredAnywhere}}")
		if !promptHealthAnyContains(violations, "NotDeclaredAnywhere") {
			t.Fatalf("undeclared placeholder not caught: %v", violations)
		}
	})

	t.Run("an unused declaration", func(t *testing.T) {
		violations := promptHealthPlaceholderViolations("crawler.tmpl", "plain prose with no placeholders")
		if !promptHealthAnyContains(violations, "never uses it") {
			t.Fatalf("unused declaration not caught: %v", violations)
		}
	})
}

func promptHealthAnyContains(violations []string, want string) bool {
	for _, violation := range violations {
		if strings.Contains(violation, want) {
			return true
		}
	}
	return false
}
