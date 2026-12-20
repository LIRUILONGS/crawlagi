package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"crawlagi/pkg/crawl"
	"crawlagi/pkg/database/knowledge/limits"
	"crawlagi/pkg/flowfiles"
	"crawlagi/pkg/graph/model"
)

// FileOp is a type alias (not a distinct type) for String: it shares the
// exact same lenient UnmarshalJSON, so every FileOp value - including the
// ReadFile/WriteFile/EditFile constants below - automatically benefits from
// the quote-unwrapping behaviour documented on String, with zero changes
// needed at any existing call site (switches, comparisons, assignments)
// elsewhere in the codebase.
type FileOp = String

const (
	ReadFile  FileOp = "read_file"
	WriteFile FileOp = "write_file"
	EditFile  FileOp = "edit_file"
)

// FileAction's field descriptions are layered on purpose, each one adding
// only what the level above doesn't already say: the tool description (see
// registry.go) gives the read/write/edit decision; Action's enum values name
// which payload field each one consumes; Content/Diff each spec out the
// format of their own payload. Path/Message never vary by action, so they're
// described once, action-agnostically.
type FileAction struct {
	Action  FileOp `json:"action" jsonschema:"required,type=string,enum=read_file,enum=write_file,enum=edit_file" jsonschema_description:"'read_file' reads the file (no other field needed). 'write_file' overwrites it with 'content' (the whole file). 'edit_file' applies the patch in 'diff' (existing content elsewhere is untouched)."`
	Content string `json:"content,omitempty" jsonschema_description:"write_file only: the complete new file content (not a diff, not a partial update)."`
	Diff    String `json:"diff,omitempty" jsonschema:"type=string" jsonschema_description:"edit_file only: unified-diff hunk(s) - '@@ -old +new @@' header, then ' '/'-'/'+' lines. Always keep at least one unchanged context line so the location is unambiguous; context/removed lines must match the file's current content verbatim (read_file first). Header line numbers are only a hint - the line text is what must match."`
	Path    String `json:"path" jsonschema:"required,type=string" jsonschema_description:"Absolute path to the file, taken literally. This field is not run through a shell, so command substitutions, variables and globs would become part of the filename - resolve them with the terminal tool first and pass the result."`
	Message string `json:"message" jsonschema:"required,title=File action message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary describing what you are reading, writing, or editing and why. Written in the engagement language declared by your system prompt."`
}

// BrowserAction is a type alias for String - see the FileOp comment above.
type BrowserAction = String

const (
	Markdown BrowserAction = "markdown"
	HTML     BrowserAction = "html"
	Links    BrowserAction = "links"
)

type Browser struct {
	Url     string        `json:"url" jsonschema:"required" jsonschema_description:"URL to open in the browser"`
	Action  BrowserAction `json:"action" jsonschema:"required,type=string,enum=markdown,enum=html,enum=links" jsonschema_description:"Action to perform in the browser. 'markdown' - Returns the content of the page in markdown format. 'html' - Returns the content of the page in html format. 'links' - Get the list of all URLs on the page to be used in later calls (e.g., open search results after the initial search lookup)."`
	Message string        `json:"message" jsonschema:"required,title=Browser action message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary describing what content you are fetching, in which format, and why. Written in the engagement language declared by your system prompt."`
}

type SubtaskInfo struct {
	Title       string `json:"title" jsonschema:"required,title=Subtask title" jsonschema_description:"Engagement-log plan entry — short title of this subtask capturing its main goal as it appears in the engagement plan. Written in the engagement language declared by your system prompt."`
	Description string `json:"description" jsonschema:"required,title=Subtask to complete" jsonschema_description:"Engagement-log plan entry — full description of this subtask (instructions, rules, requirements, success criteria) as it appears in the engagement plan. Written in the engagement language declared by your system prompt."`
}

type SubtaskList struct {
	Subtasks SubtaskInfos `json:"subtasks" jsonschema:"required,title=Subtasks to complete" jsonschema_description:"Ordered list of subtasks produced by decomposing the task. Each subtask's title and description are engagement-log plan entries (see SubtaskInfo) — written in the engagement language declared by your system prompt."`
	Message  string       `json:"message" jsonschema:"required,title=Subtask generation result" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary on the generation result and the main goal of the plan. Written in the engagement language declared by your system prompt."`
}

// SubtaskOperationType defines the type of operation to perform on a subtask.
// It is a type alias for String - see the FileOp comment above.
type SubtaskOperationType = String

const (
	SubtaskOpAdd     SubtaskOperationType = "add"
	SubtaskOpRemove  SubtaskOperationType = "remove"
	SubtaskOpModify  SubtaskOperationType = "modify"
	SubtaskOpReorder SubtaskOperationType = "reorder"
)

// SubtaskOperation defines a single operation on the subtask list for delta-based refinement
type SubtaskOperation struct {
	Op          SubtaskOperationType `json:"op" jsonschema:"required,type=string,enum=add,enum=remove,enum=modify,enum=reorder" jsonschema_description:"Operation type: 'add' creates a new subtask, 'remove' deletes a subtask by ID, 'modify' updates title/description of existing subtask, 'reorder' moves a subtask to a different position"`
	ID          *int64               `json:"id,omitempty" jsonschema:"title=Subtask ID" jsonschema_description:"ID of existing subtask (required for remove/modify/reorder operations)"`
	AfterID     *int64               `json:"after_id,omitempty" jsonschema:"title=Insert after ID" jsonschema_description:"For add/reorder: insert after this subtask ID (null/0 = insert at beginning)"`
	Title       string               `json:"title,omitempty" jsonschema:"title=New title" jsonschema_description:"Engagement-log plan entry — new subtask title (required for add, optional for modify). Written in the engagement language declared by your system prompt."`
	Description string               `json:"description,omitempty" jsonschema:"title=New description" jsonschema_description:"Engagement-log plan entry — new subtask description (required for add, optional for modify). Written in the engagement language declared by your system prompt."`
}

type SubtaskInfoPatch struct {
	ID int64 `json:"id,omitempty" jsonschema:"title=Subtask ID" jsonschema_description:"ID of the subtask (populated by the system for existing subtasks)"`
	SubtaskInfo
}

// SubtaskPatch is the delta-based refinement output for modifying subtask lists
type SubtaskPatch struct {
	Operations SubtaskOperations `json:"operations" jsonschema:"required" jsonschema_description:"List of operations to apply to the current subtask list. Empty array means no changes needed. Each operation's title/description, when present, is an engagement-log plan entry (see operations)."`
	Message    string            `json:"message" jsonschema:"required,title=Refinement summary" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary on the changes made and the justification for the modifications. Written in the engagement language declared by your system prompt."`
}

type TaskResult struct {
	// Success is a pointer so an omitted field is distinguishable from false.
	// It decides whether the task is recorded as finished or failed, and a model
	// that leaves it out must be asked again rather than have a failure assumed.
	Success *Bool  `json:"success" jsonschema:"title=Execution result,type=boolean" jsonschema_description:"True if the task was executed successfully and its objective was reached"`
	Result  string `json:"result" jsonschema:"required,title=Task result description" jsonschema_description:"Engagement-log closing entry — fully detailed write-up of the task/subtask outcome (what was achieved or why it failed). Written in the engagement language declared by your system prompt."`
	Message string `json:"message" jsonschema:"required,title=Task result message" jsonschema_description:"Engagement-log closing summary — a concise 1-2 sentence recap of the outcome and the path taken to reach the goal. Written in the engagement language declared by your system prompt."`
}

const (
	toolCallFieldEnd     = `</parameter>`
	toolCallMessageStart = `<parameter name="message">`
	toolCallFieldStart   = `<parameter name=`
)

// splitLeakedMessage recovers a message a model wrote inside the result after closing the field as markup.
// The message tag must follow the closing tag with only whitespace between them; anything else is a quotation.
func splitLeakedMessage(result, message string) (string, string) {
	if message != "" {
		return result, message
	}

	end := strings.Index(result, toolCallFieldEnd)
	if end < 0 {
		return result, message
	}

	rest := result[end+len(toolCallFieldEnd):]
	start := strings.Index(rest, toolCallMessageStart)
	if start < 0 || strings.TrimSpace(rest[:start]) != "" {
		return result, message
	}

	return strings.TrimRight(result[:end], " \t\r\n"), strings.TrimSpace(rest[start+len(toolCallMessageStart):])
}

func (t *TaskResult) UnmarshalJSON(data []byte) error {
	type plain TaskResult

	var parsed plain
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	*t = TaskResult(parsed)
	t.Result, t.Message = splitLeakedMessage(t.Result, t.Message)

	return nil
}

func (d *Done) UnmarshalJSON(data []byte) error {
	type plain Done

	var parsed plain
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	*d = Done(parsed)
	d.Result, d.Message = splitLeakedMessage(d.Result, d.Message)

	return nil
}

func (s *SearchResult) UnmarshalJSON(data []byte) error {
	type plain SearchResult

	var parsed plain
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	*s = SearchResult(parsed)
	s.Result, s.Message = splitLeakedMessage(s.Result, s.Message)

	return nil
}

type AskUser struct {
	Message string `json:"message" jsonschema:"required,title=Question for user" jsonschema_description:"Engagement-log entry — clarification question or any other information addressed to the engagement coordinator. Written in the engagement language declared by your system prompt."`
}

type Done struct {
	// Success is a pointer for the reason TaskResult.Success is.
	Success *Bool  `json:"success" jsonschema:"title=Execution result,type=boolean" jsonschema_description:"True if the subtask was executed successfully and its objective was reached"`
	Result  string `json:"result" jsonschema:"required,title=Subtask result description" jsonschema_description:"Engagement-log closing entry — fully detailed write-up of the subtask outcome (what was achieved or why it failed). Written in the engagement language declared by your system prompt."`
	Message string `json:"message" jsonschema:"required,title=Subtask result message" jsonschema_description:"Engagement-log closing summary — a concise 1-2 sentence recap of the subtask outcome. Written in the engagement language declared by your system prompt."`
}

type TerminalAction struct {
	Input   string `json:"input" jsonschema:"required" jsonschema_description:"Command to be run in the docker container terminal according to the command-execution rules"`
	Cwd     string `json:"cwd" jsonschema:"required" jsonschema_description:"Custom current working directory to execute the command in, or the default directory if not specified"`
	Detach  Bool   `json:"detach" jsonschema:"required,type=boolean" jsonschema_description:"Set to true for INTERACTIVE or LONG-RUNNING commands: REPLs (python, node), servers (python -m http.server), monitors (tail -f), long downloads or archives. When true: the command runs in the background, you get immediate confirmation, and no stdout/stderr is captured. When false: the command must complete within timeout and return output. For quick batch commands (curl, jq, ls, rg) use false"`
	Timeout Int64  `json:"timeout" jsonschema:"required,type=integer" jsonschema_description:"Execution time limit in seconds. Use 0 value to apply the configured server default timeout. Explicit positive values are accepted up to 10800 seconds (3 hours); any value outside the 1–10800 range or non-positive is replaced by the server default. For batch commands that may run long, use the 'timeout' shell utility INSIDE your command to ensure clean completion with full output: 'timeout 55 nmap -sV target' (set 5-10 seconds less than this parameter). For interactive/long-running commands, use detach=true instead of relying solely on timeout"`
	Message string `json:"message" jsonschema:"required,title=Terminal command message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining what you intend to achieve by running this command. Written in the engagement language declared by your system prompt."`
}

type AskAdvice struct {
	Question string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload: the hard decision you want the mentor to judge, with the context and the options you are weighing. Always written in English; never translated."`
	Code     string `json:"code" jsonschema_description:"Technical-channel excerpt — optional code snippet relevant to the question. Preserve verbatim; do not translate code or comments."`
	Output   string `json:"output" jsonschema_description:"Technical-channel excerpt — optional stdout/stderr excerpt relevant to the question. Preserve verbatim."`
	Message  string `json:"message" jsonschema:"required,title=Ask advice message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining what you are asking the mentor and why. Written in the engagement language declared by your system prompt."`
}

type ComplexSearch struct {
	Question string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload: the collection task for the crawler specialist - which seed URLs or sections to cover, the question to answer, and the budget it may spend. Always written in English; never translated."`
	Message  string `json:"message" jsonschema:"required,title=Search query message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the research question. Written in the engagement language declared by your system prompt."`
}

type SearchAction struct {
	Query      string `json:"query" jsonschema:"required" jsonschema_description:"Technical-channel payload — query for the specific search engine (google, duckduckgo, tavily, traversaal, perplexity, serper, etc.). ALWAYS written in English regardless of the engagement language: internet sources are predominantly indexed in English and non-English queries return poor or empty results. Short and exact queries return better results."`
	MaxResults Int64  `json:"max_results" jsonschema:"required,type=integer" jsonschema_description:"Maximum number of results to return (minimum 1; maximum 10; default 5)"`
	Message    string `json:"message" jsonschema:"required,title=Search query message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining the expected result and how it advances the goal. Written in the engagement language declared by your system prompt."`
}

type SearchResult struct {
	Result  string `json:"result" jsonschema:"required,title=Search result" jsonschema_description:"Technical-channel payload — fully detailed search report (or error explanation) returned to the calling agent for further reasoning. Always written in English; never translated."`
	Message string `json:"message" jsonschema:"required,title=Search result message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary with a short summary of the result. Written in the engagement language declared by your system prompt."`
}

type SploitusAction struct {
	Query       string `json:"query" jsonschema:"required" jsonschema_description:"Technical-channel payload — search query for Sploitus (e.g. 'ssh', 'apache 2.4', 'CVE-2021-44228'). ALWAYS written in English; the Sploitus index is English-only. Short and precise queries return the best results."`
	ExploitType String `json:"exploit_type,omitempty" jsonschema:"type=string,enum=exploits,enum=tools" jsonschema_description:"What to search for: 'exploits' (default) for exploit code and PoCs, 'tools' for offensive security tools"`
	Sort        String `json:"sort,omitempty" jsonschema:"type=string,enum=default,enum=date,enum=score" jsonschema_description:"Result ordering: 'default' (relevance), 'date' (newest first), 'score' (highest CVSS first)"`
	MaxResults  Int64  `json:"max_results" jsonschema:"required,type=integer" jsonschema_description:"Maximum number of results to return (minimum 1; maximum 25; default 10)"`
	Message     string `json:"message" jsonschema:"required,title=Search query message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining the expected result and how it advances the goal. Written in the engagement language declared by your system prompt."`
}

// WebSearchAction is the LLM-facing schema for the unified web_search tool. The agent
// supplies a query and an intent `mode`; web_search selects the concrete engine,
// retries transient failures, and falls back across providers automatically.
type WebSearchAction struct {
	Query       string `json:"query" jsonschema:"required" jsonschema_description:"Technical-channel payload — the search query. ALWAYS written in English regardless of the engagement language: internet sources and the underlying engines are indexed in English and non-English queries return poor or empty results. Keep it short and keyword-focused."`
	Mode        String `json:"mode,omitempty" jsonschema:"type=string,enum=links,enum=answer,enum=research,enum=exploit" jsonschema_description:"What you need back (default 'answer'). 'links' — a list of source links with snippets (fastest/cheapest). 'answer' — a synthesized answer over live sources. 'research' — deep multi-source analysis with reasoning (most thorough). 'exploit' — exploit code, PoCs, and offensive tools. web_search picks the concrete engine for you and falls back automatically; you do NOT name an engine."`
	MaxResults  Int64  `json:"max_results,omitempty" jsonschema:"type=integer" jsonschema_description:"Maximum number of results to return (1–25; default 5). Ignored by answer/research engines that return a single synthesized answer."`
	ExploitType String `json:"exploit_type,omitempty" jsonschema:"type=string,enum=exploits,enum=tools" jsonschema_description:"exploit mode only: 'exploits' (default) for exploit code and PoCs, 'tools' for offensive-security tools."`
	Sort        String `json:"sort,omitempty" jsonschema:"type=string,enum=default,enum=date,enum=score" jsonschema_description:"exploit mode only: result ordering — 'default' (relevance), 'date' (newest first), 'score' (highest CVSS first)."`
	Message     string `json:"message" jsonschema:"required,title=Search query message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining the expected result and how it advances the goal. Written in the engagement language declared by your system prompt."`
}

type GraphitiSearchAction struct {
	SearchType     String   `json:"search_type" jsonschema:"required,type=string,enum=temporal_window,enum=entity_relationships,enum=diverse_results,enum=episode_context,enum=successful_tools,enum=recent_context,enum=entity_by_label" jsonschema_description:"Type of search to perform: temporal_window (time-bounded search), entity_relationships (graph traversal from an entity), diverse_results (anti-redundancy search), episode_context (full agent reasoning and tool outputs), successful_tools (proven techniques), recent_context (latest findings), entity_by_label (type-specific entity search, REQUIRES node_labels)"`
	Query          string   `json:"query" jsonschema:"required" jsonschema_description:"Technical-channel payload — natural language query against the team's temporal knowledge graph. REQUIRED for EVERY search_type, including entity_relationships/entity_by_label: it re-ranks/filters the graph traversal, it is never optional just because center_node_uuid or node_labels is set. ALWAYS written in English regardless of the engagement language: the graph is indexed in English and shared across all engagements; non-English queries will fail to retrieve stored episodic memory."`
	MaxResults     *Int64   `json:"max_results,omitempty" jsonschema:"title=Maximum Results,type=integer" jsonschema_description:"Maximum number of results to return (default varies by search type)"`
	TimeStart      string   `json:"time_start,omitempty" jsonschema_description:"Start of time window (ISO 8601 format, required for temporal_window)"`
	TimeEnd        string   `json:"time_end,omitempty" jsonschema_description:"End of time window (ISO 8601 format, required for temporal_window)"`
	CenterNodeUUID string   `json:"center_node_uuid,omitempty" jsonschema_description:"REQUIRED for entity_relationships. Copy verbatim from the 'UUID:' field of an entity/community returned by an EARLIER graphiti_search call in this conversation (any search_type). NEVER invent one — not a flow/task ID, hostname, or title; if no prior result yielded a UUID, run recent_context/entity_by_label first"`
	MaxDepth       *Int64   `json:"max_depth,omitempty" jsonschema:"title=Maximum Depth,type=integer" jsonschema_description:"Maximum graph traversal depth (default: 2, max: 3, for entity_relationships)"`
	NodeLabels     []string `json:"node_labels,omitempty" jsonschema_description:"Filter to specific node types — EXACT taxonomy names, PascalCase singular (e.g., ['Host', 'Service', 'Vulnerability']). REQUIRED (non-empty) when search_type is entity_by_label; optional filter otherwise"`
	EdgeTypes      []string `json:"edge_types,omitempty" jsonschema_description:"Filter to specific relationship types — EXACT taxonomy names, UPPER_SNAKE_CASE (e.g., ['HAS_PORT', 'HAS_VULNERABILITY'])"`
	DiversityLevel String   `json:"diversity_level,omitempty" jsonschema:"type=string,enum=low,enum=medium,enum=high" jsonschema_description:"How much diversity to prioritize (default: medium, for diverse_results)"`
	MinMentions    *Int64   `json:"min_mentions,omitempty" jsonschema:"title=Minimum Mentions,type=integer" jsonschema_description:"Minimum episode mentions (default: 2, for successful_tools)"`
	RecencyWindow  String   `json:"recency_window,omitempty" jsonschema:"type=string,enum=1h,enum=6h,enum=24h,enum=7d" jsonschema_description:"How far back to search (default: 24h, for recent_context)"`
	Message        string   `json:"message" jsonschema:"required,title=Search message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the search query and expected results. Written in the engagement language declared by your system prompt."`
}

type EnricherResult struct {
	Result  string `json:"result" jsonschema:"required,title=Enricher result" jsonschema_description:"Technical-channel payload — fully detailed enrichment report (or error explanation) returned to the calling agent for further reasoning. Always written in English; never translated."`
	Message string `json:"message" jsonschema:"required,title=Enricher result message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary with a short view of the enriched data. Written in the engagement language declared by your system prompt."`
}

type MemoristAction struct {
	Question  string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload — question for complex search in previous work, tasks, and calls; include full context of what happened and what you want to find. Always written in English; never translated."`
	TaskID    *Int64 `json:"task_id,omitempty" jsonschema:"title=Task ID,type=integer" jsonschema_description:"If you know task id you can use it to get more relevant information from the vector database; it will be used as a hard filter for search (optional)"`
	SubtaskID *Int64 `json:"subtask_id,omitempty" jsonschema:"title=Subtask ID,type=integer" jsonschema_description:"If you know subtask id you can use it to get more relevant information from the vector database; it will be used as a hard filter for search (optional)"`
	Message   string `json:"message" jsonschema:"required,title=Search message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the question and the path to reach the goal. Written in the engagement language declared by your system prompt."`
}

type MemoristResult struct {
	Result  string `json:"result" jsonschema:"required,title=Search in long-term memory result" jsonschema_description:"Technical-channel payload — fully detailed long-term memory search report (or error explanation) returned to the calling agent for further reasoning. Always written in English; never translated."`
	Message string `json:"message" jsonschema:"required,title=Search in long-term memory result message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary with a short answer summary. Written in the engagement language declared by your system prompt."`
}

type SearchInMemoryAction struct {
	Questions Strings `json:"questions" jsonschema:"required,type=array,minItems=1,maxItems=5" jsonschema_description:"Technical-channel payload — 1 to 5 detailed, context-rich semantic queries against the team's long-term vector store. Must be a real JSON array of strings, e.g. [\"query 1\",\"query 2\"] - NOT a JSON-encoded string containing an array. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements, so non-English queries will fail to retrieve relevant stored knowledge. Each query should provide context, intent, and specific details with descriptive phrases, synonyms, and related terms; multiple queries explore different semantic angles. Note: If TaskID or SubtaskID are provided, they will be used as strict filters in the search."`
	TaskID    *Int64  `json:"task_id,omitempty" jsonschema:"title=Task ID" jsonschema_description:"Optional. The Task ID to use as a strict filter, retrieving information specifically related to this task. Used to enhance relevance by narrowing down the search scope. Type: integer."`
	SubtaskID *Int64  `json:"subtask_id,omitempty" jsonschema:"title=Subtask ID" jsonschema_description:"Optional. The Subtask ID to use as a strict filter, retrieving information specifically related to this subtask. Helps in refining search results for increased relevancy. Type: integer."`
	Message   string  `json:"message" jsonschema:"required,title=Search-in-memory message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the queries or the information retrieval process. Written in the engagement language declared by your system prompt."`
}

type SearchGuideAction struct {
	Questions Strings   `json:"questions" jsonschema:"required,type=array,minItems=1,maxItems=5" jsonschema_description:"Technical-channel payload — 1 to 5 detailed, context-rich semantic queries for the team's guide vector store. Must be a real JSON array of strings, e.g. [\"query 1\",\"query 2\"] - NOT a JSON-encoded string containing an array. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements, so non-English queries will fail to retrieve relevant guides. Each query should include scenario context, objectives, and specific intent. Note: The 'Type' field acts as a strict filter."`
	Type      GuideType `json:"type" jsonschema:"required,type=string,enum=install,enum=configure,enum=use,enum=pentest,enum=development,enum=other" jsonschema_description:"The specific type of guide you need. This required field acts as a strict filter to enhance the relevance of search results by narrowing down the scope to the specified guide type."`
	Message   string    `json:"message" jsonschema:"required,title=Guide search message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the queries and the type of guide needed. Written in the engagement language declared by your system prompt."`
}

type StoreGuideAction struct {
	Guide    string    `json:"guide" jsonschema:"required" jsonschema_description:"Technical-channel payload — ready guide in markdown format that will be stored in the team's vector store for future retrieval. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements; non-English content becomes unreachable to future searches. Anonymize all sensitive data (IPs, domains, credentials, paths) using descriptive placeholders."`
	Question string    `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload — question that was used to prepare this guide; co-indexed with the guide. Always written in English; never translated."`
	Type     GuideType `json:"type" jsonschema:"required,type=string,enum=install,enum=configure,enum=use,enum=pentest,enum=development,enum=other" jsonschema_description:"Type of the guide to store; it will be used as a hard filter for search"`
	Message  string    `json:"message" jsonschema:"required,title=Store guide message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the guide. Written in the engagement language declared by your system prompt."`
}

type SearchAnswerAction struct {
	Questions Strings    `json:"questions" jsonschema:"required,type=array,minItems=1,maxItems=5" jsonschema_description:"Technical-channel payload — 1 to 5 detailed, context-rich semantic queries for the team's answer vector store. Must be a real JSON array of strings, e.g. [\"query 1\",\"query 2\"] - NOT a JSON-encoded string containing an array. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements, so non-English queries will fail to retrieve relevant answers. Each query should include the context, what you want to find, what you intend to do with the information, and why you need it. Note: The 'Type' field acts as a strict filter."`
	Type      AnswerType `json:"type" jsonschema:"required,type=string,enum=guide,enum=vulnerability,enum=code,enum=tool,enum=other" jsonschema_description:"The specific type of information or answer you are seeking. This required field acts as a strict filter to enhance the relevance of search results by narrowing down the scope to the specified type."`
	Message   string     `json:"message" jsonschema:"required,title=Answer search message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the queries and the type of answer needed. Written in the engagement language declared by your system prompt."`
}

type StoreAnswerAction struct {
	Answer   string     `json:"answer" jsonschema:"required" jsonschema_description:"Technical-channel payload — ready answer in markdown format that will be stored in the team's vector store for future retrieval. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements; non-English content becomes unreachable to future searches. Anonymize all sensitive data (IPs, domains, credentials) using descriptive placeholders."`
	Question string     `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload — question that was used to prepare this answer; co-indexed with the answer. Always written in English; never translated."`
	Type     AnswerType `json:"type" jsonschema:"required,type=string,enum=guide,enum=vulnerability,enum=code,enum=tool,enum=other" jsonschema_description:"Type of the search query and answer to store; it will be used as a hard filter for search"`
	Message  string     `json:"message" jsonschema:"required,title=Store answer message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the answer. Written in the engagement language declared by your system prompt."`
}

type SearchCodeAction struct {
	Questions Strings  `json:"questions" jsonschema:"required,type=array,minItems=1,maxItems=5" jsonschema_description:"Technical-channel payload — 1 to 5 detailed, context-rich semantic queries for the team's code vector store. Must be a real JSON array of strings, e.g. [\"query 1\",\"query 2\"] - NOT a JSON-encoded string containing an array. ALWAYS written in English regardless of the engagement language: the store is indexed in English and shared across all engagements, so non-English queries will fail to retrieve relevant code samples. Each query should include the context, what you intend to achieve with the code, and the functionality or content that should be included."`
	Lang      CodeLang `json:"lang" jsonschema:"required" jsonschema_description:"The programming language of the code samples you need. Use the standard markdown code block language name (e.g., 'python', 'bash', 'golang'). This required field narrows down the search to code samples in the desired language."`
	Message   string   `json:"message" jsonschema:"required,title=Code search message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the queries and the programming language of the code samples. Written in the engagement language declared by your system prompt."`
}

type StoreCodeAction struct {
	Code        string   `json:"code" jsonschema:"required" jsonschema_description:"Ready code sample that will be stored for future retrieval (raw source code, not a localized message). Anonymize all sensitive data (IPs, domains, credentials, API keys) using descriptive placeholders."`
	Question    string   `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload — question that was used to prepare or to write this code; co-indexed with the code in the team's vector store. Always written in English; never translated."`
	Lang        CodeLang `json:"lang" jsonschema:"required" jsonschema_description:"Programming language of the code sample; use markdown code block language name like python or bash or golang etc."`
	Explanation string   `json:"explanation" jsonschema:"required" jsonschema_description:"Technical-channel payload — fully detailed explanation of the code sample (what it does, how it works, why it is useful, libraries/tools used). ALWAYS written in English; the explanation is co-indexed with the code in the team's vector store and shared across all engagements; non-English content becomes unreachable to future searches."`
	Description string   `json:"description" jsonschema:"required" jsonschema_description:"Technical-channel payload — short description of the code sample as a summary of the explanation; co-indexed in the team's vector store. Always written in English; never translated."`
	Message     string   `json:"message" jsonschema:"required,title=Store code message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the code sample. Written in the engagement language declared by your system prompt."`
}

type MaintenanceAction struct {
	Question string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload: the collection task for the crawler specialist - which seed URLs or sections to cover, the question to answer, and the budget it may spend. Always written in English; never translated."`
	Message  string `json:"message" jsonschema:"required,title=Maintenance task message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the maintenance task. Written in the engagement language declared by your system prompt."`
}

type MaintenanceResult struct {
	Result  string `json:"result" jsonschema:"required,title=Maintenance result description" jsonschema_description:"Technical-channel payload — fully detailed maintenance report (or error explanation) returned to the calling agent, with usage instructions for the result. Always written in English; never translated."`
	Message string `json:"message" jsonschema:"required,title=Maintenance result message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary with the result and the path to reach the goal. Written in the engagement language declared by your system prompt."`
}

type CoderAction struct {
	Question string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload: the data-processing task for the coder specialist - what to parse, clean, merge or compute, on which inputs, and the shape of the output you need. Always written in English; never translated."`
	Message  string `json:"message" jsonschema:"required,title=Coder action message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the question and the task. Written in the engagement language declared by your system prompt."`
}

type CodeResult struct {
	Result  string `json:"result" jsonschema:"required,title=Code result description" jsonschema_description:"Technical-channel payload — fully detailed code-development report (or error explanation) returned to the calling agent, with usage instructions for the result. Always written in English; never translated."`
	Message string `json:"message" jsonschema:"required,title=Code result message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary with the result and the path to reach the goal. Written in the engagement language declared by your system prompt."`
}

type CrawlerAction struct {
	Question string `json:"question" jsonschema:"required" jsonschema_description:"Technical-channel payload: the collection task for the crawler specialist - which seed URLs or sections to cover, the question to answer, and the budget it may spend. Always written in English; never translated."`
	Message  string `json:"message" jsonschema:"required,title=Crawler action message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary summarizing the question and the task. Written in the engagement language declared by your system prompt."`
}

type CrawlAction struct {
	SeedURLs           []string `json:"seed_urls" jsonschema:"required,title=seed urls" jsonschema_description:"Absolute URLs to start from. One per site or section; the crawler discovers the rest."`
	MaxDepth           int      `json:"max_depth,omitempty" jsonschema:"title=max depth" jsonschema_description:"How many link hops to follow from a seed. Default 3, runaway ceiling 10."`
	MaxPages           int      `json:"max_pages,omitempty" jsonschema:"title=max pages" jsonschema_description:"Hard page budget for this call. Default 100, runaway ceiling 1000. The call stops when the budget is spent and reports truncated=true."`
	AllowOffHost       bool     `json:"allow_off_host,omitempty" jsonschema:"title=allow off host" jsonschema_description:"Leave false to stay on the seed's registrable domain. Set true only to follow a documented cross-domain path such as a CDN or a partner site."`
	IgnoreRobots       bool     `json:"ignore_robots,omitempty" jsonschema:"title=ignore robots" jsonschema_description:"Leave false. The crawler refuses paths disallowed by robots.txt unless this is set, which the operator must have authorised."`
	AllowPaths         []string `json:"allow_paths,omitempty" jsonschema:"title=allow path regexes" jsonschema_description:"Only follow paths matching one of these Go RE2 regular expressions. Lookahead and lookbehind are not supported by RE2, so ^/(?!en-us) is invalid; use explicit allow/deny prefixes instead."`
	DenyPaths          []string `json:"deny_paths,omitempty" jsonschema:"title=deny path regexes" jsonschema_description:"Never follow paths matching any of these Go RE2 regular expressions, e.g. logout, print, calendar. Lookahead and lookbehind are not supported."`
	DelayMS            int      `json:"delay_ms,omitempty" jsonschema:"title=delay between requests" jsonschema_description:"Milliseconds to wait between two requests to the same host. Default 1000, minimum 500."`
	LinksOnly          bool     `json:"links_only,omitempty" jsonschema:"title=links only" jsonschema_description:"Set true to discover URLs without fetching page content. Leave false to collect content."`
	CaptureScreenshots bool     `json:"capture_screenshots,omitempty" jsonschema:"title=capture screenshots" jsonschema_description:"Leave false unless you need visual evidence. Set true to save a full-page PNG for each kept page; every screenshot is a second render of a page already fetched, so it costs extra render time and disk and is capped at five per call."`
}

// Validate rejects an unusable path pattern before the crawl starts. The engine
// uses Go regexp (RE2), whose error names the unsupported syntax only after the
// tool call; catching it here returns an argument error the caller can correct.
func (a CrawlAction) Validate() error {
	var errs []error
	for _, group := range []struct {
		field    string
		patterns []string
	}{
		{"allow_paths", a.AllowPaths},
		{"deny_paths", a.DenyPaths},
	} {
		for i, pattern := range group.patterns {
			if _, err := regexp.Compile(pattern); err != nil {
				errs = append(errs, fmt.Errorf("%s[%d] %q is not a valid Go RE2 regular expression: %v; RE2 supports no lookahead or lookbehind, so rewrite the pattern with explicit prefixes", group.field, i, pattern, err))
			}
		}
	}
	return errors.Join(errs...)
}

func (a *CrawlAction) UnmarshalJSON(data []byte) error {
	type plain CrawlAction
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := CrawlAction(decoded).Validate(); err != nil {
		return err
	}
	*a = CrawlAction(decoded)
	return nil
}

type HotSignal struct {
	Term      string  `json:"term" jsonschema:"required,title=keyword" jsonschema_description:"Lowercase keyword or phrase as it appears on the page, in the page language."`
	Weight    float64 `json:"weight" jsonschema:"required,title=hot weight,minimum=0,maximum=1" jsonschema_description:"How strongly this page signals that the term is trending, from 0 to 1. Judge it from where the term appears (title, lead, repeated in body) and how fresh the page is: 0.2 for a passing mention, 0.5 for a section heading, 0.8 or more for the title or the lead of a fresh page. Never invent a number."`
	Source    string  `json:"source" jsonschema:"required,title=evidence location" jsonschema_description:"Where on the page the signal was seen, e.g. 'title', 'meta description', 'lead paragraph', 'body x4'. English only."`
	SourceURL string  `json:"source_url,omitempty" jsonschema:"title=source url" jsonschema_description:"The page this term was actually read on, as an absolute URL. When set it must equal the payload's url after canonicalisation: one payload describes one page, so a signal sourced from another page belongs in that page's own payload."`
}

type CollectResult struct {
	Result         string           `json:"result" jsonschema:"required,title=collection report" jsonschema_description:"Technical-channel payload: what was collected and what it establishes, with artefact paths. Always written in English; never translated."`
	Message        string           `json:"message" jsonschema:"required,title=collection message" jsonschema_description:"Engagement-log entry: a 1-2 sentence running commentary on what this batch found. Written in the engagement language declared by your system prompt."`
	URL            string           `json:"url,omitempty" jsonschema:"title=page url" jsonschema_description:"Canonical URL the collected content came from."`
	Title          string           `json:"title,omitempty" jsonschema:"title=page title" jsonschema_description:"Page title as published, in the page language."`
	StatusCode     int              `json:"status_code,omitempty" jsonschema:"title=http status" jsonschema_description:"Final HTTP status code."`
	PublishedAt    string           `json:"published_at,omitempty" jsonschema:"title=published at" jsonschema_description:"Publication timestamp in RFC3339 when the page states one, otherwise empty."`
	Language       string           `json:"language,omitempty" jsonschema:"title=page language" jsonschema_description:"BCP-47 language tag of the page content."`
	Keywords       []string         `json:"keywords,omitempty" jsonschema:"title=keywords" jsonschema_description:"Keywords and phrases the collected pages actually contain, lowercase, deduplicated, most specific first."`
	HotSignals     []HotSignal      `json:"hot_signals,omitempty" jsonschema:"title=hot signals" jsonschema_description:"Per-keyword heat judgements for the one page this payload reports. Each signal's source_url is that page."`
	Records        []map[string]any `json:"records,omitempty" jsonschema:"title=structured records" jsonschema_description:"Structured rows the campaign asked for (e.g. one object per product/article/term). Each record must carry a non-empty record_type string, an ascii snake_case entity class such as gpu_model, job, image, price, term, article or company, and a non-empty source_url string - the page it was read on; url, page_url and from_url are accepted as aliases when source_url is empty. A record's content_hash, when present, must be the page's sha256:<64 lowercase hex> value; an entity or record identity value (a fingerprint over url/name/updated_at, for example) belongs in the separate optional record_fingerprint free-string field, never in content_hash. Each field value is at most 4000 characters, every key ending in url must be an absolute http/https URL (or unknown/n/a/null/none), and no two records in one payload may be identical. Put rows here instead of only in prose; the report stays a narrative."`
	Excerpt        string           `json:"excerpt,omitempty" jsonschema:"title=excerpt" jsonschema_description:"Two or three sentences of the decisive content, quoted or closely paraphrased, in the page language."`
	ContentHash    string           `json:"content_hash,omitempty" jsonschema:"title=content hash" jsonschema_description:"sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$) computed from a crawl result's page content (sha256 over the exact UTF-8 bytes of that page's content string as returned); omit it when no crawl page of this task was read rather than inventing one. Any other value is refused: an entity or record identity value belongs in a record's optional free-string record_fingerprint field, never here."`
	PagesCollected int              `json:"pages_collected" jsonschema:"title=pages collected" jsonschema_description:"How many pages this subtask actually fetched and kept."`
	PagesSkipped   int              `json:"pages_skipped" jsonschema:"title=pages skipped" jsonschema_description:"How many candidate URLs were skipped and why (robots, off-host, binary, duplicate, budget)."`
	Evidence       []string         `json:"evidence,omitempty" jsonschema:"title=evidence" jsonschema_description:"Paths of screenshots or saved artefacts that back the claims, relative to the workspace."`
	Summary        string           `json:"summary" jsonschema:"required,title=summary" jsonschema_description:"One paragraph in English stating what this batch establishes about the target and what remains unknown."`
}

type DatasetField struct {
	Name        string `json:"name" jsonschema:"required,title=field name" jsonschema_description:"Normalized key in ascii snake_case, e.g. 'source_url'."`
	Type        string `json:"type" jsonschema:"required,title=field type" jsonschema_description:"JSON type of the value: string, number, integer, boolean, array, object or null."`
	Description string `json:"description,omitempty" jsonschema:"title=field description" jsonschema_description:"What the field holds, taken from the record field it was normalized from."`
}

type DatasetGroup struct {
	Field string `json:"field" jsonschema:"required,title=grouped field" jsonschema_description:"Item key the group counts, in ascii snake_case."`
	Value any    `json:"value" jsonschema:"required,title=group value" jsonschema_description:"The value of that field shared by the group."`
	Count int    `json:"count" jsonschema:"required,type=integer,title=group count" jsonschema_description:"How many items carry that value."`
}

type DatasetResult struct {
	Message string           `json:"message" jsonschema:"required,title=dataset message" jsonschema_description:"A 1-2 sentence recap of the curated dataset. Written in the engagement language declared by your system prompt."`
	Summary string           `json:"summary,omitempty" jsonschema_description:"Short description of the normalized dataset and what it does not cover. Written in the engagement language declared by your system prompt."`
	Fields  []DatasetField   `json:"fields,omitempty" jsonschema:"title=normalized schema" jsonschema_description:"One entry for every item key: the normalized schema of the dataset."`
	Items   []map[string]any `json:"items,omitempty" jsonschema:"title=normalized rows" jsonschema_description:"The normalized rows, one object per entity. The curator only runs when accepted records exist, so items must be non-empty; every item carries a non-metadata data field beside source_url, and record_type is kept from the source record."`
	Groups  []DatasetGroup   `json:"groups,omitempty" jsonschema:"title=group counts" jsonschema_description:"Counts by field value, computed from the items array."`
	Stats   map[string]any   `json:"stats,omitempty" jsonschema:"title=dataset statistics" jsonschema_description:"Arithmetic summary that must agree with the items and groups arrays: total must equal the number of delivered items, per_type is keyed by record_type, and when per_source or per_type is present its entry values must sum to total."`
	Notes   []string         `json:"notes,omitempty" jsonschema:"title=curation notes" jsonschema_description:"Short statements about merged duplicates, conflicts, removed junk rows and omitted fields. Written in the engagement language declared by your system prompt."`
}

// FlowStatusDetail controls the level of detail returned by get_flow_status.
// It is a type alias for String - see the FileOp comment above.
type FlowStatusDetail = String

const (
	FlowStatusDetailSummary  FlowStatusDetail = "summary"
	FlowStatusDetailTasks    FlowStatusDetail = "tasks"
	FlowStatusDetailSubtasks FlowStatusDetail = "subtasks"
	FlowStatusDetailRunning  FlowStatusDetail = "running"
	FlowStatusDetailPlanned  FlowStatusDetail = "planned"
)

// GetFlowStatusAction defines arguments for the get_flow_status tool.
type GetFlowStatusAction struct {
	Detail  FlowStatusDetail `json:"detail" jsonschema:"required,type=string,enum=summary,enum=tasks,enum=subtasks,enum=running,enum=planned" jsonschema_description:"Level of detail: 'summary' - flow health snapshot with status and counts; 'tasks' - all tasks with ID/status/title; 'subtasks' - all subtasks optionally filtered by task_id; 'running' - full Task→Subtask execution chain including task input and recent agent messages; 'planned' - only subtasks with status 'created' (not yet started), optionally filtered by task_id"`
	TaskID  *Int64           `json:"task_id,omitempty" jsonschema:"title=Task ID,type=integer" jsonschema_description:"Optional task ID filter. Applies to detail=subtasks and detail=planned to narrow results to a specific task."`
	Verbose Bool             `json:"verbose,omitempty" jsonschema:"type=boolean" jsonschema_description:"Set to true for deeper investigation: includes descriptions, inputs, results, and execution context per entry; shows up to 50 recent agent messages instead of 10."`
	Message string           `json:"message" jsonschema:"required,title=Status message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary describing what status information you are requesting. Written in the engagement language declared by your system prompt."`
}

// StopFlowAction defines arguments for the stop_flow tool.
type StopFlowAction struct {
	Reason  string `json:"reason" jsonschema:"required" jsonschema_description:"Engagement-log entry — brief explanation of why the engagement is being halted; surfaced in the engagement record. Written in the engagement language declared by your system prompt."`
	Message string `json:"message" jsonschema:"required,title=Stop message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining that the automation is being stopped. Written in the engagement language declared by your system prompt."`
}

// SubmitFlowInputAction defines arguments for the submit_flow_input tool.
type SubmitFlowInputAction struct {
	Input   string `json:"input" jsonschema:"required" jsonschema_description:"Engagement-log entry submitted on behalf of the engagement coordinator into the running automation. If a subtask is waiting at an 'ask' checkpoint, this is delivered as the coordinator's answer and execution resumes. If the flow is waiting with no active subtask, this becomes the goal for a new task — include complete context, targets, and constraints because the generator will decompose it into subtasks without further clarification. Written in the engagement language declared by your system prompt so downstream agents and the engagement record stay consistent."`
	Message string `json:"message" jsonschema:"required,title=Input message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary describing what is being submitted to the automation. Written in the engagement language declared by your system prompt."`
}

// WaitFlowCompletionAction defines arguments for the wait_flow_completion tool.
type WaitFlowCompletionAction struct {
	Timeout Int64  `json:"timeout" jsonschema:"required,type=integer" jsonschema_description:"How long to wait for the running automation task to finish, in seconds. Use 0 or a negative value to apply the default timeout of 60 seconds. Values above 3600 are capped at 3600 seconds (1 hour)."`
	Message string `json:"message" jsonschema:"required,title=Wait message" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary explaining why you are waiting for the automation to finish. Written in the engagement language declared by your system prompt."`
}

// PatchFlowSubtasksAction defines arguments for the patch_flow_subtasks tool.
type PatchFlowSubtasksAction struct {
	TaskID     int64             `json:"task_id" jsonschema:"required,type=integer" jsonschema_description:"ID of the task whose subtask plan to modify. Obtain this from get_flow_status with detail='tasks'."`
	Operations SubtaskOperations `json:"operations" jsonschema:"required" jsonschema_description:"Delta operations to apply: add (insert new subtask at a position), remove (delete by ID), modify (update title/description), reorder (move to different position). Empty array returns the current plan unchanged. Each operation's title/description, when present, is an engagement-log plan entry (see operations)."`
	Message    string            `json:"message" jsonschema:"required,title=Patch summary" jsonschema_description:"Engagement-log entry — a 1-2 short sentence running commentary describing what changes are being made to the plan. Written in the engagement language declared by your system prompt."`
}

// Validate refuses a collect_result that cannot be handed back to the caller.
// The schema marks the prose fields required, but a model that emits nulls still
// produces an empty crawler result. With pages collected the report reads url,
// and keywords, hot_signals and evidence unless the payload carries records:
// a campaign that asked for rows delivers them in records, not in keywords.
// A signal whose source_url names another page is that page's signal, not this one's.
func (cr CollectResult) Validate() error {
	var errs []error
	add := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if strings.TrimSpace(cr.Result) == "" {
		add(fmt.Errorf("result is required: state what was collected in English"))
	}
	if strings.TrimSpace(cr.Message) == "" {
		add(fmt.Errorf("message is required: summarise the collection in the campaign language"))
	}
	if strings.TrimSpace(cr.Summary) == "" {
		add(fmt.Errorf("summary is required: state what the batch establishes and what remains unknown"))
	}
	if strings.TrimSpace(cr.ContentHash) != "" && !validContentHash(cr.ContentHash) {
		add(fmt.Errorf("content_hash is %q: a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); omit it when no crawl page of this task was read, or put an entity or record identity value in the record's optional record_fingerprint field", cr.ContentHash))
	}

	for _, record := range cr.Records {
		CanonicalizeRecordSourceURL(record)
	}

	if cr.PagesCollected > 0 {
		if strings.TrimSpace(cr.URL) == "" {
			add(fmt.Errorf("url is required when pages_collected > 0: name the one page this payload reports"))
		}
		if len(cr.Records) == 0 {
			if len(cr.Keywords) == 0 {
				add(fmt.Errorf("keywords is required when pages_collected > 0: list the phrases this page contains"))
			}
			if len(cr.HotSignals) == 0 {
				add(fmt.Errorf("hot_signals is required when pages_collected > 0: judge the keywords of this page"))
			}
			if len(cr.Evidence) == 0 {
				add(fmt.Errorf("evidence is required when pages_collected > 0: list the paths this flow produced for this page"))
			}
		}
	}

	add(cr.validateRecords())
	add(cr.validateSignalSources())
	return errors.Join(errs...)
}

var recordSourceURLAliases = []string{"url", "page_url", "from_url"}

// recordSourceURL reads a record's page reference, accepting the short operator
// spellings when the canonical source_url is absent. Aggregates use it so rows
// submitted with an alias still count toward their source and host.
func recordSourceURL(record map[string]any) string {
	if record == nil {
		return ""
	}
	if source, ok := record["source_url"].(string); ok && strings.TrimSpace(source) != "" {
		return strings.TrimSpace(source)
	}
	for _, alias := range recordSourceURLAliases {
		if source, ok := record[alias].(string); ok && strings.TrimSpace(source) != "" {
			return strings.TrimSpace(source)
		}
	}
	return ""
}

// CanonicalizeRecordSourceURL records the canonical source_url field on a record
// that only supplied an alias, so the payload the caller keeps carries the field
// the schema names.
func CanonicalizeRecordSourceURL(record map[string]any) {
	if record == nil {
		return
	}
	if source, ok := record["source_url"].(string); ok && strings.TrimSpace(source) != "" {
		return
	}
	for _, alias := range recordSourceURLAliases {
		if source, ok := record[alias].(string); ok && strings.TrimSpace(source) != "" {
			record["source_url"] = source
			delete(record, alias)
			return
		}
	}
}

const (
	maxCollectRecords          = 200
	maxCollectRecordsBytes     = 256 << 10
	maxCollectRecordFieldChars = 4000
)

var (
	recordTypePattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	contentHashPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

func validContentHash(hash string) bool {
	return contentHashPattern.MatchString(hash)
}

// validateRecords keeps the structured payload bounded, source-bearing and
// unambiguous: rows are handed to other agents, so a record without a page
// reference cannot be checked, an image URL that points at data is not an image,
// and a payload whose rows were only saved to a file lost the data the caller cares about.
func (cr CollectResult) validateRecords() error {
	var errs []error
	if len(cr.Records) > maxCollectRecords {
		return fmt.Errorf("records has %d entries; at most %d records per payload: split the rows into several collect_result payloads", len(cr.Records), maxCollectRecords)
	}
	if len(cr.Records) == 0 {
		if saved := savedDataEvidence(cr.Evidence); saved != "" {
			return fmt.Errorf("records is empty but evidence cites the saved data file %q: rows belong in records, a file path is a backup only; put the rows in records[] now", saved)
		}
		return nil
	}
	encoded, err := json.Marshal(cr.Records)
	if err != nil {
		return fmt.Errorf("records cannot be serialised: %w", err)
	}
	if len(encoded) > maxCollectRecordsBytes {
		errs = append(errs, fmt.Errorf("serialized records are %d bytes; at most %d KiB per payload: split the rows into several collect_result payloads", len(encoded), maxCollectRecordsBytes>>10))
	}

	seen := make(map[string]int, len(cr.Records))
	for i, record := range cr.Records {
		if err := validateRecord(i, record); err != nil {
			errs = append(errs, err)
		}
		canonical, err := json.Marshal(record)
		if err != nil {
			errs = append(errs, fmt.Errorf("records[%d] cannot be serialised: %w", i, err))
			continue
		}
		if previous, ok := seen[string(canonical)]; ok {
			errs = append(errs, fmt.Errorf("records[%d] is an exact duplicate of records[%d]: each record must be unique", i, previous))
		}
		seen[string(canonical)] = i
	}
	return errors.Join(errs...)
}

func savedDataEvidence(evidence []string) string {
	for _, entry := range evidence {
		clean := strings.ReplaceAll(strings.TrimSpace(entry), "\\", "/")
		switch strings.ToLower(path.Ext(clean)) {
		case ".json", ".jsonl", ".csv":
			return entry
		}
	}
	return ""
}

func validateRecord(index int, record map[string]any) error {
	if record == nil {
		return fmt.Errorf("records[%d] is not a JSON object: each record must be a flat JSON object with a non-empty source_url", index)
	}
	var errs []error
	source, ok := record["source_url"].(string)
	if !ok || strings.TrimSpace(source) == "" {
		errs = append(errs, fmt.Errorf("records[%d] is missing source_url: add the non-empty source_url string of the page the record was read on (url, page_url and from_url are accepted aliases)", index))
	}
	recordType, typeIsString := record["record_type"].(string)
	switch {
	case !typeIsString:
		errs = append(errs, fmt.Errorf("records[%d] is missing record_type: add a non-empty ascii snake_case entity class such as gpu_model, job, image, price, term, article or company", index))
	case strings.TrimSpace(recordType) == "":
		errs = append(errs, fmt.Errorf("records[%d] has an empty record_type: add a non-empty ascii snake_case entity class such as gpu_model, job, image, price, term, article or company", index))
	case !recordTypePattern.MatchString(recordType):
		errs = append(errs, fmt.Errorf("records[%d] record_type is %q: use an ascii snake_case entity class such as gpu_model, job, image, price, term, article or company (lowercase letters, digits and underscores, starting with a letter)", index, recordType))
	}

	keys := make([]string, 0, len(record))
	for key := range record {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	hasContent := false
	for _, key := range keys {
		value := record[key]
		if key != "source_url" && key != "record_type" && !emptyRecordValue(value) {
			hasContent = true
		}
		if key == "content_hash" && !emptyRecordValue(value) {
			text, isString := value.(string)
			switch {
			case !isString:
				errs = append(errs, fmt.Errorf("records[%d] content_hash is %v: a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)", index, value))
			case !validContentHash(text):
				errs = append(errs, fmt.Errorf("records[%d] content_hash is %q: a content_hash must be the page's sha256 as sha256:<64 lowercase hex> (matches ^sha256:[0-9a-f]{64}$); any entity or record identity value belongs in the separate optional record_fingerprint field (a free string)", index, text))
			}
		}
		if text, ok := value.(string); ok {
			if strings.HasSuffix(strings.ToLower(key), "url") {
				if err := validateRecordURL(index, key, text); err != nil {
					errs = append(errs, err)
				}
				if strings.EqualFold(key, "image_url") {
					if err := validateImageURL(index, key, text); err != nil {
						errs = append(errs, err)
					}
				}
			}
			if count := utf8.RuneCountInString(text); count > maxCollectRecordFieldChars {
				errs = append(errs, fmt.Errorf("records[%d] field %q is %d characters; at most %d characters per field: shorten the value", index, key, count, maxCollectRecordFieldChars))
			}
		}
	}
	if !hasContent {
		errs = append(errs, fmt.Errorf("records[%d] carries only source_url/record_type metadata: add at least one non-empty data field besides source_url and record_type so the row has content", index))
	}
	return errors.Join(errs...)
}

func emptyRecordValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	default:
		return false
	}
}

func placeholderURL(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "unknown", "n/a", "null", "none":
		return true
	}
	return false
}

func validateRecordURL(index int, key, raw string) error {
	return validateURLField(fmt.Sprintf("records[%d]", index), key, raw)
}

func validateItemURL(index int, key, raw string) error {
	return validateURLField(fmt.Sprintf("items[%d]", index), key, raw)
}

func validateURLField(where, key, raw string) error {
	if placeholderURL(raw) {
		return nil
	}
	parsed, err := url.Parse(raw)
	scheme := ""
	if parsed != nil {
		scheme = strings.ToLower(parsed.Scheme)
	}
	if err != nil || (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%s field %q is %q: a URL field must be an absolute http or https URL", where, key, raw)
	}
	return nil
}

func validateImageURL(index int, key, raw string) error {
	if placeholderURL(raw) {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	extension := strings.ToLower(path.Ext(parsed.Path))
	if extension == "" {
		return nil
	}
	switch extension {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".avif", ".bmp", ".svg":
		return nil
	}
	return fmt.Errorf("records[%d] field %q is %q: image_url must end in an image extension (jpg, jpeg, png, webp, gif, avif, bmp, svg) or have none", index, key, raw)
}

const (
	maxDatasetItems = 200
	maxDatasetBytes = 256 << 10
)

var ErrEmptyDatasetItems = errors.New("dataset items must not be empty")

// Validate keeps the normalized dataset bounded and checkable: URL-shaped values
// must be absolute http(s) URLs, and a dataset over the item or size limit is
// refused rather than truncated silently.
func (dr DatasetResult) Validate() error {
	var errs []error
	add := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if strings.TrimSpace(dr.Message) == "" {
		add(fmt.Errorf("message is required: give a 1-2 sentence recap of the curated dataset"))
	}
	if len(dr.Items) > maxDatasetItems {
		add(fmt.Errorf("items has %d entries; at most %d items per dataset: split across tasks or summarise the rows", len(dr.Items), maxDatasetItems))
	}
	if len(dr.Items) == 0 {
		add(fmt.Errorf("%w: the task has accepted records, so return one item per entity (never an empty dataset)", ErrEmptyDatasetItems))
	} else {
		encoded, err := json.Marshal(dr.Items)
		if err != nil {
			add(fmt.Errorf("items cannot be serialised: %w", err))
		} else if len(encoded) > maxDatasetBytes {
			add(fmt.Errorf("serialized items are %d bytes; at most %d KiB per dataset: split across tasks or summarise the rows", len(encoded), maxDatasetBytes>>10))
		}
	}
	add(validateDatasetStatsTotal(dr.Stats, len(dr.Items)))
	add(validateDatasetStatsSums(dr.Stats))

	for i, item := range dr.Items {
		if item == nil {
			add(fmt.Errorf("items[%d] is not a JSON object: each item must be a flat JSON object", i))
			continue
		}
		keys := make([]string, 0, len(item))
		for key := range item {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		hasData := false
		for _, key := range keys {
			value := item[key]
			if !datasetMetadataKey(key) && !emptyRecordValue(value) {
				hasData = true
			}
			text, ok := value.(string)
			if !ok || !strings.HasSuffix(strings.ToLower(key), "url") {
				continue
			}
			add(validateItemURL(i, key, text))
		}
		if !hasData {
			add(fmt.Errorf("items[%d] carries only metadata keys (%s): include at least one data field from the record, or drop the row", i, strings.Join(keys, ", ")))
		}
	}
	return errors.Join(errs...)
}

func datasetMetadataKey(key string) bool {
	switch key {
	case "source_url", "record_type", "out_of_scope":
		return true
	default:
		return false
	}
}

func validateDatasetStatsTotal(stats map[string]any, items int) error {
	raw, ok := stats["total"]
	if !ok {
		return fmt.Errorf("stats.total is required and must equal the %d delivered items", items)
	}
	total, ok := datasetInteger(raw)
	if !ok {
		return fmt.Errorf("stats.total is %v, not an integer; set stats.total to the %d delivered items", raw, items)
	}
	if total != items {
		return fmt.Errorf("stats.total is %d but items has %d entries: set stats.total to the delivered item count", total, items)
	}
	return nil
}

func validateDatasetStatsSums(stats map[string]any) error {
	if stats == nil {
		return nil
	}
	rawTotal, ok := stats["total"]
	if !ok {
		return nil
	}
	total, ok := datasetInteger(rawTotal)
	if !ok {
		return nil
	}
	var errs []error
	for _, field := range []string{"per_type", "per_source"} {
		raw, exists := stats[field]
		if !exists || raw == nil {
			continue
		}
		counts, ok := datasetCountMap(raw)
		if !ok {
			errs = append(errs, fmt.Errorf("stats.%s is %v, not an object of integer counts; key it by the item values and make its counts add up to stats.total", field, raw))
			continue
		}
		keys := make([]string, 0, len(counts))
		for key := range counts {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		sum, invalid := 0, false
		for _, key := range keys {
			count, ok := datasetInteger(counts[key])
			if !ok {
				errs = append(errs, fmt.Errorf("stats.%s[%q] is %v, not an integer; every %s count must be an integer that adds up to stats.total", field, key, counts[key], field))
				invalid = true
				continue
			}
			sum += count
		}
		if invalid {
			continue
		}
		if sum != total {
			errs = append(errs, fmt.Errorf("stats.%s entries sum to %d but stats.total is %d: make the %s counts add up to the delivered item count", field, sum, total, field))
		}
	}
	return errors.Join(errs...)
}

func datasetCountMap(value any) (map[string]any, bool) {
	switch typed := value.(type) {
	case map[string]any:
		return typed, true
	case map[string]int:
		counts := make(map[string]any, len(typed))
		for key, count := range typed {
			counts[key] = count
		}
		return counts, true
	default:
		return nil, false
	}
}

func datasetInteger(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	case float64:
		if typed != float64(int64(typed)) {
			return 0, false
		}
		return int(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	default:
		return 0, false
	}
}

// validateSignalSources keeps every hot signal on the page its payload reports:
// a term read elsewhere must travel in that other page's payload, where its own
// url points. A signal with no source_url is left to the prompt.
func (cr CollectResult) validateSignalSources() error {
	canonicalURL, urlErr := crawl.Canonicalize(cr.URL, "")
	var errs []error
	for _, signal := range cr.HotSignals {
		source := strings.TrimSpace(signal.SourceURL)
		if source == "" {
			continue
		}
		canonicalSource, sourceErr := crawl.Canonicalize(source, cr.URL)
		if urlErr != nil || sourceErr != nil || canonicalSource != canonicalURL {
			errs = append(errs, fmt.Errorf("hot signal %q: source_url %q is not this payload's url %q; a signal read on another page belongs in that page's own payload", signal.Term, signal.SourceURL, cr.URL))
		}
	}
	return errors.Join(errs...)
}

// ValidateInWorkspace adds what Validate cannot judge without the flow: every
// evidence path must be one this flow produced. A path from another container's
// /tmp or an absolute host location is dead by report time.
func (cr CollectResult) ValidateInWorkspace(flowDataDir string) error {
	if err := cr.Validate(); err != nil {
		return err
	}
	for _, entry := range cr.Evidence {
		if err := validateEvidenceEntry(entry, flowDataDir); err != nil {
			return err
		}
	}
	return nil
}

func validateEvidenceEntry(entry, flowDataDir string) error {
	trimmed := strings.TrimSpace(entry)
	if trimmed == "" {
		return fmt.Errorf("evidence contains an empty path")
	}

	clean := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(clean, "/") || filepath.IsAbs(trimmed) {
		return fmt.Errorf("evidence %q is an absolute path; cite a workspace-relative path this flow produced (screenshots/... or a file under the flow data directory)", entry)
	}
	for _, part := range strings.Split(clean, "/") {
		if part == ".." {
			return fmt.Errorf("evidence %q escapes the workspace with '..'; cite only a path this flow produced", entry)
		}
	}
	if strings.HasPrefix(clean, "screenshots/") {
		return nil
	}

	// A relative path may name a file the sandbox produced and has not synced
	// back yet, so its absence here is not an error: only absolute paths and
	// `..` escapes are provably dead or unsafe.
	absolute := filepath.Join(flowDataDir, filepath.FromSlash(clean))
	if !flowfiles.IsWithinDir(absolute, flowDataDir) {
		return fmt.Errorf("evidence %q resolves outside the flow data directory; cite a path this flow produced", entry)
	}
	return nil
}

func (tr TaskResult) Validate() error {
	if tr.Success == nil {
		return fmt.Errorf("success is required: state explicitly whether the objective was reached")
	}

	return nil
}

func (d Done) Validate() error {
	if d.Success == nil {
		return fmt.Errorf("success is required: state explicitly whether the objective was reached")
	}

	return nil
}

func (sl SubtaskList) Validate() error {
	if sl.Subtasks == nil {
		return fmt.Errorf("subtasks array is missing: call subtask_list with a JSON array such as \"subtasks\": [{\"title\": \"...\", \"description\": \"...\"}]; a missing array is not an empty plan")
	}
	for i, subtask := range sl.Subtasks {
		if strings.TrimSpace(subtask.Title) == "" {
			return fmt.Errorf("subtasks[%d] is missing title: give every subtask a short title and a full description", i)
		}
		if strings.TrimSpace(subtask.Description) == "" {
			return fmt.Errorf("subtasks[%d] is missing description: give every subtask the instructions, rules and success criteria it needs", i)
		}
	}
	return nil
}

func (sp SubtaskPatch) Validate() error {
	for i, op := range sp.Operations {
		switch op.Op {
		case SubtaskOpAdd:
			if op.Title == "" {
				return fmt.Errorf("operation %d: add requires title", i)
			}
			if op.Description == "" {
				return fmt.Errorf("operation %d: add requires description", i)
			}
		case SubtaskOpRemove:
			if op.ID == nil {
				return fmt.Errorf("operation %d: remove requires id", i)
			}
		case SubtaskOpModify:
			if op.ID == nil {
				return fmt.Errorf("operation %d: modify requires id", i)
			}
			if op.Title == "" && op.Description == "" {
				return fmt.Errorf("operation %d: modify requires at least title or description", i)
			}
		case SubtaskOpReorder:
			if op.ID == nil {
				return fmt.Errorf("operation %d: reorder requires id", i)
			}
		default:
			return fmt.Errorf("operation %d: unknown operation type %q", i, op.Op)
		}
	}
	return nil
}

// DoubleEncodedListError is a list argument the model sent as a JSON STRING
// containing JSON, whose contents then failed to parse.
//
// Typed so a caller can tell this apart from a schema violation: the outer
// document conforms, the field really is a string, and what is wrong is one
// level of nesting. Nothing branches on the type today -- the fixer receives
// only the message -- so it is the message that has to carry that.
type DoubleEncodedListError struct {
	// Field is the argument that arrived wrapped, so the refusal can name it.
	Field string
	// Cause is what the unwrapped text failed on, kept for the log.
	Cause error
}

func (e *DoubleEncodedListError) Error() string {
	return fmt.Sprintf(
		"%s arrived as a string containing JSON, and that JSON does not parse: %s",
		e.Field, e.Cause,
	)
}

func (e *DoubleEncodedListError) Unwrap() error { return e.Cause }

// SubtaskInfos is []SubtaskInfo that also accepts the array as a JSON string,
// for the same reason Bool accepts a quoted boolean: models send it that way
// often enough to matter.
//
// The generator gets ONE attempt -- its chain is not a turn loop -- so a plan
// refused on its quotation marks is a task that never exists. A plan wrapped in
// a string is a serialisation slip, not a wrong plan.
type SubtaskInfos []SubtaskInfo

func (l *SubtaskInfos) UnmarshalJSON(data []byte) error {
	// A bare JSON "null" unmarshals into a nil slice with no error by default,
	// which would silently mask a required field being omitted - treat it as
	// invalid instead, consistent with Strings above.
	if trimmed := strings.TrimSpace(string(data)); trimmed == "null" {
		return fmt.Errorf("invalid subtasks value: expected a JSON array, got: null")
	}

	var direct []SubtaskInfo

	// The error from the ordinary path is what the caller needs when the payload
	// is an array whose CONTENTS are wrong: it names the offending element and
	// field. Reporting "must be a list" for those would contradict the arguments
	// logged beside it, and that text is what the tool-call fixer is given.
	directErr := json.Unmarshal(data, &direct)
	if directErr == nil {
		*l = direct

		return nil
	}

	return unwrapStringEncodedList(data, "subtasks", directErr, (*[]SubtaskInfo)(l))
}

// SubtaskOperations is the same leniency for the refiner's operation list.
type SubtaskOperations []SubtaskOperation

func (o *SubtaskOperations) UnmarshalJSON(data []byte) error {
	// A bare JSON "null" unmarshals into a nil slice with no error by default,
	// which would silently mask a required field being omitted - treat it as
	// invalid instead, consistent with Strings above.
	if trimmed := strings.TrimSpace(string(data)); trimmed == "null" {
		return fmt.Errorf("invalid operations value: expected a JSON array, got: null")
	}

	var direct []SubtaskOperation

	// The error from the ordinary path is what the caller needs when the payload
	// is an array whose CONTENTS are wrong: it names the offending element and
	// field. Reporting "must be a list" for those would contradict the arguments
	// logged beside it, and that text is what the tool-call fixer is given.
	directErr := json.Unmarshal(data, &direct)
	if directErr == nil {
		*o = direct

		return nil
	}

	return unwrapStringEncodedList(data, "operations", directErr, (*[]SubtaskOperation)(o))
}

// unwrapStringEncodedList is the tail both lenient list unmarshallers share: the
// payload is known not to parse as an array, so the remaining possibilities are
// a list wrapped in a JSON string, leaked tool-call markup, or a genuinely wrong
// argument. directErr is what to report when the value is not a string at all.
func unwrapStringEncodedList[T any](data []byte, field string, directErr error, out *[]T) error {
	var wrapped string
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return directErr
	}

	wrapped = strings.TrimSpace(wrapped)
	if wrapped == "null" {
		return fmt.Errorf("invalid %s value: expected a JSON array, got: null", field)
	}
	if strings.Contains(wrapped, toolCallFieldStart) {
		return &LeakedMarkupListError{Field: field}
	}

	var direct []T
	err := json.Unmarshal([]byte(wrapped), &direct)
	if err == nil {
		*out = direct

		return nil
	}

	// Escaping for one nesting level instead of two is a serialisation slip, not
	// a wrong plan, and the generator gets one attempt. Repair before refusing.
	if repaired := repairJSONStringEscapes(wrapped); repaired != wrapped {
		if json.Unmarshal([]byte(repaired), &direct) == nil {
			*out = direct

			return nil
		}
	}

	return &DoubleEncodedListError{Field: field, Cause: err}
}

// repairJSONStringEscapes doubles a backslash that begins no legal JSON escape.
// A model that escaped for one nesting level instead of two sends a literal
// `FLAG\{...\}`, `\xff` or `C:\users`; JSON rejects all three, and the
// backslash is text the model meant to keep. A trailing `\` before the closing
// quote is the same slip and is what turns the next quote into "invalid
// character '\"' after object key:value pair".
//
// Only run this on text a first parse has already rejected: doubling inside a
// payload that was correct would corrupt it.
func repairJSONStringEscapes(s string) string {
	var b strings.Builder
	b.Grow(len(s) + len(s)/8)

	inString := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !inString {
			if c == '"' {
				inString = true
			}
			b.WriteByte(c)

			continue
		}
		if c == '"' {
			inString = false
			b.WriteByte(c)

			continue
		}
		if c != '\\' {
			b.WriteByte(c)

			continue
		}
		if i+1 >= len(s) {
			b.WriteString(`\\`)

			continue
		}

		switch next := s[i+1]; next {
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			b.WriteByte(c)
			b.WriteByte(next)
			i++
		case 'u':
			if i+6 <= len(s) && isHex4(s[i+2:i+6]) {
				b.WriteString(s[i : i+6])
				i += 5

				continue
			}
			b.WriteString(`\\`)
		default:
			b.WriteString(`\\`)
		}
	}

	return b.String()
}

func isHex4(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := 0; i < 4; i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}

	return true
}

// LeakedMarkupListError is a list argument whose value is the model's own
// tool-call markup rather than data -- Anthropic's `<parameter name="...">`
// emitted inside the JSON string. Nothing in it is a recoverable list, so the
// message has to tell the fixer what shape to send instead of what failed to
// parse.
type LeakedMarkupListError struct {
	// Field is the argument that arrived as markup, so the refusal can name it.
	Field string
}

func (e *LeakedMarkupListError) Error() string {
	return fmt.Sprintf(
		"%s contains tool-call markup instead of data: send %s as a JSON array of objects, "+
			"not as text containing <parameter name=\"...\"> tags",
		e.Field, e.Field,
	)
}

type Bool bool

func (b *Bool) UnmarshalJSON(data []byte) error {
	sdata := strings.Trim(strings.ToLower(string(data)), "' \"\n\r\t")
	switch sdata {
	case "true":
		*b = true
	case "false":
		*b = false
	default:
		return fmt.Errorf("invalid bool value: %s", sdata)
	}
	return nil
}

func (b *Bool) MarshalJSON() ([]byte, error) {
	if b == nil || !*b {
		return []byte("false"), nil
	}
	return []byte("true"), nil
}

func (b *Bool) Bool() bool {
	if b == nil {
		return false
	}
	return bool(*b)
}

func (b *Bool) String() string {
	if b == nil {
		return ""
	}
	return strconv.FormatBool(bool(*b))
}

type Int64 int64

func (i *Int64) UnmarshalJSON(data []byte) error {
	sdata := strings.Trim(strings.ToLower(string(data)), "' \"\n\r\t")
	if sdata == "" {
		*i = 0
		return nil
	}
	num, err := strconv.ParseInt(sdata, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid int value: %s", sdata)
	}
	*i = Int64(num)
	return nil
}

func (i *Int64) MarshalJSON() ([]byte, error) {
	if i == nil {
		return []byte("0"), nil
	}
	return []byte(strconv.FormatInt(int64(*i), 10)), nil
}

func (i *Int64) Int() int {
	if i == nil {
		return 0
	}
	return int(*i)
}

func (i *Int64) Int64() int64 {
	if i == nil {
		return 0
	}
	return int64(*i)
}

func (i *Int64) PtrInt64() *int64 {
	if i == nil {
		return nil
	}
	v := int64(*i)
	return &v
}

func (i *Int64) String() string {
	if i == nil {
		return ""
	}
	return strconv.FormatInt(int64(*i), 10)
}

// String is a lenient string for LLM-generated tool-call arguments, in
// particular enum-like fields (action/type/search_type/... - anywhere a
// value is compared or switched on rather than read as free text). Models
// occasionally wrap the value in an extra, literal pair of quote characters
// - e.g. the JSON string "\"write_file\"" decodes via a plain string
// UnmarshalJSON into the 12-character Go string `"write_file"` (quotes
// included), which then matches no known enum value, fails validation, and
// forces an unnecessary tool-call-fixer round-trip. UnmarshalJSON unwraps
// that redundant quoting instead of failing outright.
//
// FileOp, BrowserAction, SubtaskOperationType, and FlowStatusDetail are type
// aliases for String (not distinct types), so every field declared with one
// of those names gets this leniency automatically, with zero changes needed
// at any existing call site: switches, `==` comparisons, and assignments
// against their constants all keep working exactly as before, because the
// alias makes them the exact same type as String, not merely a similar one.
type String string

func (s *String) UnmarshalJSON(data []byte) error {
	// A bare JSON "null" unmarshals into an empty string with no error by
	// default, which would silently mask a required field being omitted -
	// treat it as invalid instead, consistent with Bool/Int64/Strings above.
	if trimmed := strings.TrimSpace(string(data)); trimmed == "null" {
		return fmt.Errorf("invalid string value: got null")
	}

	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*s = String(unwrapRedundantQuotes(raw))
	return nil
}

func (s String) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// String implements fmt.Stringer, so %s/%v formatting and logrus fields show
// the unwrapped value, and callers that need a plain string (map keys,
// strings.* helpers, external struct fields, typed casts) can call it explicitly.
func (s String) String() string {
	return string(s)
}

// unwrapRedundantQuotes strips at most a few layers of a matching leading+
// trailing '"' pair from a decoded JSON string value. Bounded to guard
// against pathological input; the observed corruption is a single extra
// layer, but a small bound costs nothing and covers repeated wrapping too.
func unwrapRedundantQuotes(s string) string {
	for range 3 {
		trimmed := strings.TrimSpace(s)
		if len(trimmed) < 2 || trimmed[0] != '"' || trimmed[len(trimmed)-1] != '"' {
			return s
		}
		s = trimmed[1 : len(trimmed)-1]
	}
	return s
}

// Strings is a lenient []string for LLM-generated tool-call arguments (e.g.
// the "questions" field of vector-store search tools). Models occasionally
// double-encode the array as a JSON string containing the array literal
// (e.g. "[\"a\", \"b\"]" instead of a real ["a","b"]), which fails a plain
// []string unmarshal with "cannot unmarshal string into ... []string" and
// forces an unnecessary tool-call-fixer round-trip. UnmarshalJSON recovers
// from that case instead of failing outright.
type Strings []string

func (s *Strings) UnmarshalJSON(data []byte) error {
	// A bare JSON "null" unmarshals into a nil slice with no error by default,
	// which would silently mask a required field being omitted - treat it as
	// invalid instead, consistent with Bool/Int64 above.
	if trimmed := strings.TrimSpace(string(data)); trimmed == "null" {
		return fmt.Errorf("invalid strings value: expected a JSON array of strings, got: null")
	}

	// Primary path: a real JSON array of strings - the common, schema-conforming case.
	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil {
		*s = arr
		return nil
	}

	// Recovery path: the array was sent as a JSON string. Try to decode its
	// content as a JSON array of strings first (the double-encoding case seen
	// in production), then fall back to treating the whole string as a single
	// element so one plain question doesn't fail either.
	var encoded string
	if err := json.Unmarshal(data, &encoded); err == nil {
		var nested []string
		if err := json.Unmarshal([]byte(encoded), &nested); err == nil {
			*s = nested
			return nil
		}
		if trimmed := strings.TrimSpace(encoded); trimmed != "" {
			*s = []string{trimmed}
			return nil
		}
	}

	return fmt.Errorf(
		"invalid strings value: expected a JSON array of strings, e.g. [\"question 1\",\"question 2\"], got: %s",
		strings.TrimSpace(string(data)),
	)
}

func (s *Strings) MarshalJSON() ([]byte, error) {
	if s == nil || *s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(*s))
}

// GuideType is a KnowledgeGuideType decoded from LLM-generated tool-call arguments.
type GuideType model.KnowledgeGuideType

func (t *GuideType) UnmarshalJSON(data []byte) error {
	var raw String
	if err := raw.UnmarshalJSON(data); err != nil {
		return err
	}
	gt := model.KnowledgeGuideType(strings.ToLower(strings.TrimSpace(raw.String())))
	if !gt.IsValid() {
		gt = model.KnowledgeGuideTypeOther
	}
	*t = GuideType(gt)
	return nil
}

type CodeLang string

func (l *CodeLang) UnmarshalJSON(data []byte) error {
	var raw String
	if err := raw.UnmarshalJSON(data); err != nil {
		return err
	}
	*l = CodeLang(limits.CanonicalCodeLang(raw.String()))

	return nil
}

func (l CodeLang) MarshalJSON() ([]byte, error) { return json.Marshal(string(l)) }

func (l CodeLang) String() string { return string(l) }

func (t GuideType) MarshalJSON() ([]byte, error) { return json.Marshal(string(t)) }

func (t GuideType) String() string { return string(t) }

// AnswerType is the KnowledgeAnswerType counterpart of GuideType.
type AnswerType model.KnowledgeAnswerType

func (t *AnswerType) UnmarshalJSON(data []byte) error {
	var raw String
	if err := raw.UnmarshalJSON(data); err != nil {
		return err
	}
	at := model.KnowledgeAnswerType(strings.ToLower(strings.TrimSpace(raw.String())))
	if !at.IsValid() {
		at = model.KnowledgeAnswerTypeOther
	}
	*t = AnswerType(at)
	return nil
}

func (t AnswerType) MarshalJSON() ([]byte, error) { return json.Marshal(string(t)) }

func (t AnswerType) String() string { return string(t) }
