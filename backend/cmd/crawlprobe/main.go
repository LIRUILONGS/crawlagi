// Command crawlprobe exercises the crawler agent alone: the shipped crawler
// prompt, the crawler's real tool schemas, one OpenAI-compatible model and the
// real crawl engine, with no planner, database or other agent in the loop.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"crawlagi/pkg/crawl"
	"crawlagi/pkg/templates"
	"crawlagi/pkg/templates/validator"
	"crawlagi/pkg/tools"

	"github.com/vxcontrol/langchaingo/llms"
	"github.com/vxcontrol/langchaingo/llms/openai"
)

const modelCallTimeout = 5 * time.Minute

type options struct {
	target     string
	question   string
	maxTurns   int
	maxPages   int
	maxDepth   int
	jsonPath   string
	appendPath string
	quiet      bool
}

type probe struct {
	model     llms.Model
	tools     []llms.Tool
	gateTools []llms.Tool
	crawl     crawlRunner
	maxTurns  int
	stdout    io.Writer
	stderr    io.Writer
	quiet     bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		fmt.Fprintf(stderr, "crawlprobe: %v\n", err)
		return exitInfra
	}

	baseURL := strings.TrimSpace(os.Getenv("LLM_SERVER_URL"))
	apiKey := strings.TrimSpace(os.Getenv("LLM_SERVER_KEY"))
	modelName := strings.TrimSpace(os.Getenv("LLM_SERVER_MODEL"))

	var missing []string
	if baseURL == "" {
		missing = append(missing, "LLM_SERVER_URL")
	}
	if apiKey == "" {
		missing = append(missing, "LLM_SERVER_KEY")
	}
	if modelName == "" {
		missing = append(missing, "LLM_SERVER_MODEL")
	}
	if len(missing) > 0 {
		fmt.Fprintf(stderr, "crawlprobe: missing required environment: %s\n", strings.Join(missing, ", "))
		return exitInfra
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	systemPrompt, humanPrompt, err := renderPrompts(opts)
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: failed to render the shipped prompts: %v\n", err)
		return exitInfra
	}

	var appendedPrompt string
	if opts.appendPath != "" {
		added, err := os.ReadFile(opts.appendPath)
		if err != nil {
			fmt.Fprintf(stderr, "crawlprobe: failed to read -append file: %v\n", err)
			return exitInfra
		}
		appendedPrompt = strings.TrimSpace(string(added))
		if appendedPrompt != "" {
			systemPrompt = strings.TrimRight(systemPrompt, "\n") + "\n\n" + appendedPrompt + "\n"
		}
	}

	scraperURL := strings.TrimSpace(os.Getenv("SCRAPER_PRIVATE_URL"))
	fetcher, err := buildFetcher(scraperURL)
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: %v\n", err)
		return exitInfra
	}

	engine, err := crawl.New(crawl.Config{Fetcher: fetcher, UserAgent: probeUserAgent})
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: failed to build the crawl engine: %v\n", err)
		return exitInfra
	}

	toolDefs, err := selectCrawlerTools(tools.GetRegistryDefinitions())
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: %v\n", err)
		return exitInfra
	}
	gateDefs, err := selectCrawlerGateTools(tools.GetRegistryDefinitions())
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: %v\n", err)
		return exitInfra
	}

	modelClient, err := openai.New(
		openai.WithToken(apiKey),
		openai.WithModel(modelName),
		openai.WithBaseURL(baseURL),
	)
	if err != nil {
		fmt.Fprintf(stderr, "crawlprobe: failed to build the model client: %v\n", err)
		return exitInfra
	}

	tr := &transcript{
		Target:         opts.target,
		Question:       opts.question,
		Model:          modelName,
		BaseURL:        baseURL,
		SystemPrompt:   systemPrompt,
		AppendedPrompt: appendedPrompt,
		MaxTurns:       opts.maxTurns,
		MaxPages:       opts.maxPages,
		MaxDepth:       opts.maxDepth,
		ScraperURL:     scraperURL,
		Messages: []messageRecord{
			{Role: "system", Text: systemPrompt},
			{Role: "human", Text: humanPrompt},
		},
	}

	if !opts.quiet {
		source := "http"
		if scraperURL != "" {
			source = "scraper"
		}
		fmt.Fprintf(stdout, "crawlprobe target=%s model=%s tools=%d fetcher=%s max_turns=%d max_pages=%d max_depth=%d\n",
			opts.target, modelName, len(gateDefs), source, opts.maxTurns, opts.maxPages, opts.maxDepth)
		fmt.Fprintf(stdout, "question=%s\n", opts.question)
	}

	p := &probe{
		model:     modelClient,
		tools:     toolDefs,
		gateTools: gateDefs,
		crawl: crawlRunner{
			engine:   engine,
			target:   opts.target,
			maxPages: opts.maxPages,
			maxDepth: opts.maxDepth,
		},
		maxTurns: opts.maxTurns,
		stdout:   stdout,
		stderr:   stderr,
		quiet:    opts.quiet,
	}

	chain := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
		llms.TextParts(llms.ChatMessageTypeHuman, humanPrompt),
	}

	exitCode := p.run(ctx, chain, tr)
	tr.ExitCode = exitCode

	if err := writeTranscript(opts.jsonPath, tr); err != nil {
		fmt.Fprintf(stderr, "crawlprobe: failed to write -json transcript: %v\n", err)
		return exitInfra
	}

	if !opts.quiet && tr.CollectResult != nil && len(tr.PayloadIssues) > 0 {
		fmt.Fprintf(stdout, "collect_result payload incomplete: %s\n", strings.Join(tr.PayloadIssues, "; "))
	}

	fmt.Fprintln(stdout, tr.Verdict.line())
	if !opts.quiet {
		fmt.Fprintf(stdout, "exit=%d (%s)\n", exitCode, reasonFor(exitCode))
	}

	return exitCode
}

func parseOptions(args []string, stderr io.Writer) (*options, error) {
	opts := &options{}
	flags := flag.NewFlagSet("crawlprobe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&opts.target, "target", "", "seed URL handed to the agent as its question (required)")
	flags.StringVar(&opts.question, "question", "", "full collection question; defaults to a one-line brief naming -target")
	flags.IntVar(&opts.maxTurns, "max-turns", 10, "maximum model turns before the probe stops")
	flags.IntVar(&opts.maxPages, "max-pages", 5, "page budget per crawl call")
	flags.IntVar(&opts.maxDepth, "max-depth", 2, "link depth per crawl call")
	flags.StringVar(&opts.jsonPath, "json", "", "write the full transcript to this path")
	flags.StringVar(&opts.appendPath, "append", "", "append this file's text to the rendered system prompt")
	flags.BoolVar(&opts.quiet, "quiet", false, "print only the verdict line")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: crawlprobe -target URL [options]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	if flags.NArg() > 0 {
		return nil, fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}

	opts.target = strings.TrimSpace(opts.target)
	if opts.target == "" {
		return nil, errors.New("-target is required")
	}
	parsed, err := url.Parse(opts.target)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("-target must be an absolute http(s) URL, got %q", opts.target)
	}
	if opts.maxTurns < 1 {
		return nil, errors.New("-max-turns must be at least 1")
	}
	if opts.maxPages < 1 || opts.maxPages > 200 {
		return nil, errors.New("-max-pages must be between 1 and 200")
	}
	if opts.maxDepth < 1 || opts.maxDepth > 5 {
		return nil, errors.New("-max-depth must be between 1 and 5")
	}
	if strings.TrimSpace(opts.question) == "" {
		opts.question = fmt.Sprintf(
			"Collect %s: read the reachable pages and return the keywords and hot signals with evidence.",
			opts.target,
		)
	}

	return opts, nil
}

func renderPrompts(opts *options) (string, string, error) {
	prompter := templates.NewDefaultPrompter()
	data := validator.CreateDummyTemplateData()
	data["Question"] = opts.question

	systemPrompt, err := prompter.RenderTemplate(templates.PromptTypeCrawler, data)
	if err != nil {
		return "", "", err
	}
	humanPrompt, err := prompter.RenderTemplate(
		templates.PromptTypeQuestionCrawler,
		map[string]any{"Question": opts.question},
	)
	if err != nil {
		return "", "", err
	}

	return systemPrompt, humanPrompt, nil
}

func buildFetcher(scraperURL string) (crawl.Fetcher, error) {
	if scraperURL == "" {
		return newHTTPFetcher(), nil
	}

	fetcher, err := crawl.NewScraperFetcher(scraperURL)
	if err != nil {
		return nil, fmt.Errorf("failed to build the scraper fetcher: %w", err)
	}

	return fetcher, nil
}

func (p *probe) offeredTools(crawlSucceeded bool) []llms.Tool {
	if crawlSucceeded {
		return p.tools
	}

	return p.gateTools
}

func (p *probe) run(ctx context.Context, chain []llms.MessageContent, tr *transcript) int {
	var current verdict
	infraFailure := false

	for turn := 1; turn <= p.maxTurns; turn++ {
		if err := ctx.Err(); err != nil {
			tr.Error = fmt.Sprintf("interrupted before turn %d: %v", turn, err)
			fmt.Fprintf(p.stderr, "crawlprobe: %s\n", tr.Error)
			infraFailure = true
			break
		}

		current.Turns = turn
		callCtx, cancel := context.WithTimeout(ctx, modelCallTimeout)
		response, err := p.model.GenerateContent(callCtx, chain, llms.WithTools(p.offeredTools(current.CrawlSucceeded)))
		cancel()
		if err != nil {
			tr.Error = fmt.Sprintf("model call failed on turn %d: %v", turn, err)
			fmt.Fprintf(p.stderr, "crawlprobe: %s\n", tr.Error)
			infraFailure = true
			break
		}

		choice, err := firstChoice(response)
		if err != nil {
			tr.Error = fmt.Sprintf("turn %d: %v", turn, err)
			fmt.Fprintf(p.stderr, "crawlprobe: %s\n", tr.Error)
			infraFailure = true
			break
		}

		calls := normalizeToolCalls(choice, turn)
		if len(calls) == 0 {
			if strings.TrimSpace(choice.Content) == "" {
				tr.Error = fmt.Sprintf("turn %d: model returned neither text nor a tool call", turn)
				fmt.Fprintf(p.stderr, "crawlprobe: %s\n", tr.Error)
				infraFailure = true
				break
			}

			chain = append(chain, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))
			tr.Messages = append(tr.Messages, messageRecord{Role: "assistant", Text: choice.Content})
			if !p.quiet {
				fmt.Fprintf(p.stdout, "turn %d tool=- args=- result=no tool call; text=%s\n", turn, oneLine(choice.Content, 160))
			}
			continue
		}

		parts := make([]llms.ContentPart, 0, len(calls)+1)
		records := make([]toolCallRecord, 0, len(calls))
		if choice.Content != "" {
			parts = append(parts, llms.TextPart(choice.Content))
		}
		for _, call := range calls {
			parts = append(parts, call)
			records = append(records, toolCallRecord{
				ID:        call.ID,
				Name:      call.FunctionCall.Name,
				Arguments: call.FunctionCall.Arguments,
			})
		}
		chain = append(chain, llms.MessageContent{Role: llms.ChatMessageTypeAI, Parts: parts})
		tr.Messages = append(tr.Messages, messageRecord{Role: "assistant", Text: choice.Content, ToolCalls: records})

		for _, call := range calls {
			name := call.FunctionCall.Name
			args := call.FunctionCall.Arguments
			if current.FirstTool == "" {
				current.FirstTool = name
			}

			responseText, preview, kind := p.executeCall(ctx, name, args, &current, tr)

			chain = append(chain, llms.MessageContent{
				Role: llms.ChatMessageTypeTool,
				Parts: []llms.ContentPart{llms.ToolCallResponse{
					ToolCallID: call.ID,
					Name:       name,
					Content:    responseText,
				}},
			})
			tr.Messages = append(tr.Messages, messageRecord{
				Role:       "tool",
				ToolCallID: call.ID,
				Name:       name,
				Content:    responseText,
			})
			tr.Events = append(tr.Events, probeEvent{
				Turn:      turn,
				Tool:      name,
				Arguments: args,
				Result:    responseText,
				Preview:   preview,
				Kind:      kind,
			})

			if !p.quiet {
				fmt.Fprintf(p.stdout, "turn %d tool=%s args=%s result=%s\n", turn, name, oneLine(args, 240), preview)
			}
		}

		if tr.CollectResult != nil {
			break
		}
	}

	tr.Verdict = current

	if infraFailure {
		return exitInfra
	}

	return current.exitCode()
}

func (p *probe) executeCall(
	ctx context.Context,
	name, args string,
	current *verdict,
	tr *transcript,
) (string, string, string) {
	if !current.CrawlSucceeded && name != tools.CrawlToolName {
		current.Deviations++

		return tools.GateClosedMessage, "gate: " + oneLine(tools.GateClosedMessage, 160), "gate"
	}

	switch name {
	case tools.CrawlToolName:
		current.CrawlCalls++
		result, encoded, err := p.crawl.run(ctx, args)
		if err != nil {
			return "crawlprobe: " + err.Error(), "error: " + oneLine(err.Error(), 160), "crawl"
		}
		current.CrawlSucceeded = true

		return encoded, fmt.Sprintf(
			"fetched=%d skipped=%d pages=%d links_seen=%d truncated=%t",
			result.Fetched, result.Skipped, len(result.Pages), result.LinksSeen, result.Truncated,
		), "crawl"

	case tools.CollectResultToolName:
		var payload tools.CollectResult
		if err := json.Unmarshal([]byte(args), &payload); err != nil {
			return "crawlprobe: invalid collect_result payload: " + err.Error(),
				"error: invalid collect_result JSON", "collect_result"
		}

		tr.CollectResult = &payload
		tr.PayloadIssues = collectResultIssues(payload)
		current.CollectResult = true
		current.Keywords = len(payload.Keywords)

		return "collection result successfully processed", fmt.Sprintf(
			"collected keywords=%d pages_collected=%d payload_issues=%d",
			len(payload.Keywords), payload.PagesCollected, len(tr.PayloadIssues),
		), "collect_result"

	default:
		current.Deviations++

		return stubResponse(name), "stub: " + oneLine(stubResponse(name), 160), "stub"
	}
}

func firstChoice(response *llms.ContentResponse) (*llms.ContentChoice, error) {
	if response == nil || len(response.Choices) == 0 || response.Choices[0] == nil {
		return nil, errors.New("model returned no choices")
	}

	return response.Choices[0], nil
}

// normalizeToolCalls drops calls without a function, fills the type and ID the
// tool response needs, and accepts the legacy single FuncCall shape.
func normalizeToolCalls(choice *llms.ContentChoice, turn int) []llms.ToolCall {
	raw := choice.ToolCalls
	if len(raw) == 0 && choice.FuncCall != nil {
		raw = []llms.ToolCall{{Type: "function", FunctionCall: choice.FuncCall}}
	}

	calls := make([]llms.ToolCall, 0, len(raw))
	for index, call := range raw {
		if call.FunctionCall == nil || strings.TrimSpace(call.FunctionCall.Name) == "" {
			continue
		}
		if call.ID == "" {
			call.ID = fmt.Sprintf("call_%d_%d", turn, index)
		}
		if call.Type == "" {
			call.Type = "function"
		}
		calls = append(calls, call)
	}

	return calls
}

func oneLine(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return "-"
	}
	if len(value) <= limit {
		return value
	}

	return value[:limit] + "..."
}

func writeTranscript(path string, tr *transcript) error {
	if path == "" {
		return nil
	}

	blob, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(blob, '\n'), 0o644)
}
