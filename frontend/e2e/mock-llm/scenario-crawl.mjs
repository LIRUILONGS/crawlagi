// Deterministic transcript for one DVWA collection campaign. Selected with
// MOCK_LLM_SCENARIO=crawl; the default tier keeps using scenario.mjs.
//
// The rules match the raw request JSON, first hit wins. Tool names live in the
// request `tools` array, not in `messages`, so every agent rule is anchored on
// `"name":"<tool>"` rather than on prose the prompt is free to reword.
//
// The one trap this transcript has to dodge: the crawler prompt itself names
// `pages[]`, `fetched`, `skipped`, `links_seen` and even the `sha256:` prefix
// (in the collect_result tool schema) — a rule keyed on any bare word fires on
// the crawler's *first* turn and skips the fetch. The crawl tool result is a JSON
// string inside a message, so in the serialized request its keys arrive escaped
// as `\"fetched\":<digit>`; that escaped spelling cannot occur in the prompt or
// in a tool schema, so it can only come from the real result in history.
export const RULES = [
    {
        // The sandbox image has to exist locally, so pin the image the host
        // already carries instead of letting a pull decide the run.
        content: 'crawlagi/toolbox:latest',
        label: 'crawl-image-chooser',
        match: /Docker Image Selector/,
    },
    {
        content: 'English',
        label: 'crawl-language-chooser',
        match: /Language Detector/,
    },
    {
        content: 'DVWA Collection Campaign',
        label: 'crawl-flow-title',
        match: /Flow Title Generator/,
    },
    {
        content: 'Collect DVWA pages',
        label: 'crawl-task-title',
        match: /Task Title Generator/,
    },
    // The pattern detector must FAIL cleanly (plain text, no tool call): the
    // backend then derives the tool-call-ID template from the sampled ids.
    // This rule has to sit above the get_number rule: the detector prompt quotes
    // collected samples, and its own tool is submit_pattern.
    {
        content: 'call_000000',
        label: 'crawl-toolcall-pattern-detector',
        match: /"name":"submit_pattern"/,
    },
    {
        label: 'crawl-toolcall-id-sample',
        match: /"name":"get_number"/,
        toolCalls: [{ args: { value: 7 }, name: 'get_number' }],
    },
    // Summarizer chains are rendered from summarizer.tmpl; a plain completion is
    // the only thing that answers them without breaking the chain.
    {
        content: 'Collection chain summary: the crawler fetched the DVWA pages and recorded their keywords.',
        label: 'crawl-summarizer',
        match: /PRECISION SUMMARIZATION ENGINE/,
    },
    // The reporter closes the task once the subtask queue is empty.
    {
        label: 'crawl-task-report',
        match: /"name":"report_result"/,
        toolCalls: [
            {
                args: {
                    message: 'Campaign report written from the collected DVWA pages',
                    result: [
                        '# DVWA Collection Campaign',
                        '',
                        '## Coverage',
                        '- Seed: http://dvwa/ (same-host walk, depth 1, 3-page budget)',
                        '- The crawler fetched the DVWA landing page and recorded its content hash.',
                        '',
                        '## Keywords',
                        '- damn vulnerable web application (weight 0.9, title)',
                        '- dvwa (weight 0.8, title)',
                        '- login (weight 0.5, navigation)',
                        '',
                        '## Gaps',
                        '- The login form was not exercised: this campaign only collects pages.',
                    ].join('\n'),
                    success: true,
                },
                name: 'report_result',
            },
        ],
    },
    // An empty operations list means "plan unchanged".
    {
        label: 'crawl-subtask-refine',
        match: /"name":"subtask_patch"/,
        toolCalls: [
            {
                args: { message: 'Coverage plan is complete', operations: [] },
                name: 'subtask_patch',
            },
        ],
    },
    {
        label: 'crawl-subtask-plan',
        match: /"name":"subtask_list"/,
        toolCalls: [
            {
                args: {
                    message: 'Plan ready: one collection pass over the DVWA seed',
                    subtasks: [
                        {
                            description:
                                'Walk http://dvwa/ with the crawl tool, read the landing page, and report its keywords, hot signals and excerpt.',
                            title: 'Collect the DVWA landing page',
                        },
                    ],
                },
                name: 'subtask_list',
            },
        ],
    },
    // Second crawler turn: the crawl result is in the history, so close the
    // chain through the collect_result barrier. Must precede the crawl rule.
    {
        label: 'crawl-collect-result',
        match: /^(?=[\s\S]*"name":"collect_result")(?=[\s\S]*\\"fetched\\":\d)/,
        toolCalls: [
            {
                args: {
                    content_hash: 'sha256:6b1e9d0f3a4c5b8e7d2f1a0c9b8e7d6f5a4c3b2e1d0f9a8b7c6d5e4f3a2b1c0d',
                    evidence: [],
                    excerpt:
                        'Damn Vulnerable Web Application (DVWA) is a PHP/MySQL web application that is damn vulnerable. Its main goal is to be an aid for security professionals to test their skills and tools in a legal environment.',
                    hot_signals: [
                        { source: 'title', term: 'damn vulnerable web application', weight: 0.9 },
                        { source: 'title', term: 'dvwa', weight: 0.8 },
                        { source: 'navigation', term: 'login', weight: 0.5 },
                    ],
                    keywords: ['damn vulnerable web application', 'dvwa', 'login'],
                    language: 'en',
                    message: 'Fetched the DVWA landing page; keywords and hot signals recorded.',
                    pages_collected: 1,
                    pages_skipped: 1,
                    result: 'CRAWL_E2E_OK. The crawl tool fetched http://dvwa (status 200) and the page content was kept for keyword extraction. Keywords: damn vulnerable web application, dvwa, login. One page collected, one off-host candidate skipped.',
                    status_code: 200,
                    summary:
                        'The walk reached the DVWA landing page and collected its keyword picture. Further sections of the application were not read, so the campaign says nothing about them.',
                    title: 'Damn Vulnerable Web Application (DVWA)',
                    url: 'http://dvwa',
                },
                name: 'collect_result',
            },
        ],
    },
    // Primary agent, second turn: the crawler's barrier result carries the
    // marker, so settle the subtask through done.
    {
        label: 'crawl-agent-done',
        match: /^(?=[\s\S]*"name":"done")(?=[\s\S]*CRAWL_E2E_OK)/,
        toolCalls: [
            {
                args: {
                    message: 'DVWA landing page collected',
                    result: 'The crawler fetched http://dvwa with the crawl tool (depth 1, 3-page budget) and reported the landing page keywords: damn vulnerable web application, dvwa, login.',
                    success: true,
                },
                name: 'done',
            },
        ],
    },
    // Primary agent, first turn: the crawler is in the primary toolset only, so
    // anchoring on that name cannot fire inside the crawler's own chain.
    {
        label: 'crawl-agent-delegate',
        match: /"name":"crawler"/,
        toolCalls: [
            {
                args: {
                    message: 'Delegating the DVWA collection pass to the crawler',
                    question:
                        "Crawl http://dvwa/ with max_depth 1 and max_pages 3, read the landing page, and report its keywords, hot signals and excerpt through collect_result. The operator has authorised ignoring this lab target's deny-all robots.txt.",
                },
                name: 'crawler',
            },
        ],
    },
    // Crawler, first turn: crawl is in the crawler toolset and nowhere else.
    // ignore_robots is the operator's explicit authorisation: DVWA ships a
    // `User-agent: * / Disallow: /` robots.txt, so the safe default would skip
    // the seed and the campaign could never fetch anything. The budget keys are
    // exactly the ones the campaign was scoped with.
    {
        label: 'crawl-agent-crawl',
        match: /"name":"crawl"/,
        toolCalls: [
            {
                args: {
                    ignore_robots: true,
                    max_depth: 1,
                    max_pages: 3,
                    message: 'Walking the DVWA seed with a three-page budget (robots bypass authorised for this lab)',
                    seed_urls: ['http://dvwa/'],
                },
                name: 'crawl',
            },
        ],
    },
];

// Any unanticipated turn settles through the done barrier. A plain-text answer
// on an agent chain would hand control to the reflector instead.
export const FALLBACK = {
    label: 'crawl-fallback-done',
    toolCalls: [
        {
            args: {
                message: 'Collection campaign closed',
                result: 'The campaign transcript has no further instructions for this turn.',
                success: true,
            },
            name: 'done',
        },
    ],
};
