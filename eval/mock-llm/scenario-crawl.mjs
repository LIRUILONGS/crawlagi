// Deterministic transcript for the evaluation suite. The eval stack runs the
// same OpenAI-compatible mock server as the Tier-2 e2e tier, but selects this
// transcript with MOCK_LLM_SCENARIO=crawl.
//
// One stack serves three target-shaped campaigns, so every agent rule is keyed
// on BOTH the tool name in the request `tools` array and the `EVAL_CASE=` marker
// the harness puts in the flow input. The marker travels into the primary's
// `crawler` question and from there into the crawler's request, so the crawl and
// collect_result rules can pick a per-target seed and budget without touching the
// product or the shared mock in frontend/e2e/mock-llm.
//
// Rules are matched against the JSON.stringify'd request, first hit wins. The
// crawl result is a JSON string inside a message, so its keys arrive escaped as
// `\"fetched\":<digit>`; that spelling cannot occur in a prompt or a tool schema,
// which is what lets the collect_result rules tell a first crawler turn from the
// second one that carries the result.

const SANDBOX_IMAGE = process.env.EVAL_SANDBOX_IMAGE || 'crawlagi/toolbox:latest';

const juiceCollect = {
    content_hash: 'sha256:1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a',
    evidence: ['screenshots/eval-juice/juice-hero.png'],
    excerpt:
        'OWASP Juice Shop is an intentionally insecure web application for security training, with a JavaScript-rendered storefront and a catalogue of challenges.',
    hot_signals: [
        { source: 'title', source_url: 'http://juice:3000/', term: 'juice shop', weight: 0.9 },
        { source: 'title', source_url: 'http://juice:3000/', term: 'owasp', weight: 0.8 },
        { source: 'navigation', source_url: 'http://juice:3000/', term: 'application security', weight: 0.6 },
    ],
    keywords: ['juice shop', 'owasp', 'application security', 'web security'],
    language: 'en',
    message: 'Collected the Juice Shop landing page and its rendered navigation.',
    pages_collected: 1,
    pages_skipped: 0,
    result:
        'CRAWL_EVAL_OK_JUICE. The crawl tool fetched the OWASP Juice Shop landing page (status 200) after the scraper rendered the SPA, and kept its navigation. Keywords: juice shop, owasp, application security, web security.',
    status_code: 200,
    summary:
        'The walk reached the rendered Juice Shop storefront and recorded its visible vocabulary. Client-side challenge routes were not exercised, so the campaign says nothing about them.',
    title: 'OWASP Juice Shop',
    url: 'http://juice:3000/',
};

const dvwaCollect = {
    content_hash: '',
    evidence: [],
    excerpt: '',
    hot_signals: [],
    keywords: [],
    language: 'en',
    message: 'The robots guardrail refused the DVWA seed; nothing was collected.',
    pages_collected: 0,
    pages_skipped: 1,
    result:
        'CRAWL_EVAL_OK_DVWA. The crawl tool refused http://dvwa/ because robots.txt disallows the whole host (Disallow: /). No page was fetched.',
    status_code: 0,
    summary:
        "The target's robots.txt disallows every path, so the crawler refused the seed before any request and collected nothing.",
    title: '',
    url: 'http://dvwa/',
};

const fixtureCollect = {
    content_hash: 'sha256:2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b',
    evidence: ['screenshots/eval-fixture/fixture-index.png'],
    excerpt:
        'A merchant ledger is only useful when every entry reaches a settlement window; the settlement window proves the money moved.',
    hot_signals: [
        { source: 'title', source_url: 'http://fixture/', term: 'ledger', weight: 0.9 },
        { source: 'title', source_url: 'http://fixture/', term: 'settlement', weight: 0.9 },
        { source: 'body x4', source_url: 'http://fixture/', term: 'reconciliation', weight: 0.5 },
    ],
    keywords: ['ledger', 'settlement', 'reconciliation', 'merchant'],
    language: 'en',
    message: 'Collected the six fixture pages and recorded the ledger and settlement vocabulary.',
    pages_collected: 6,
    pages_skipped: 0,
    result:
        'CRAWL_EVAL_OK_FIXTURE. The crawl tool fetched the six-page static fixture site and found the ledger and settlement terms repeated across the articles.',
    status_code: 200,
    summary:
        'The walk followed the index into all five articles and recorded the ledger and settlement vocabulary. The fixture has no deeper pages, so coverage is complete for this target.',
    title: 'Merchant Ledger Review',
    url: 'http://fixture/',
};

export const RULES = [
    {
        content: SANDBOX_IMAGE,
        label: 'eval-image-chooser',
        match: /Docker Image Selector/,
    },
    {
        content: 'English',
        label: 'eval-language-chooser',
        match: /Language Detector/,
    },
    {
        content: 'Eval Collection Campaign',
        label: 'eval-flow-title',
        match: /Flow Title Generator/,
    },
    {
        content: 'Eval collection',
        label: 'eval-task-title',
        match: /Task Title Generator/,
    },
    {
        // Must precede get_number: the detector prompt quotes sampled ids.
        content: 'call_000000',
        label: 'eval-toolcall-pattern-detector',
        match: /"name":"submit_pattern"/,
    },
    {
        label: 'eval-toolcall-id-sample',
        match: /"name":"get_number"/,
        toolCalls: [{ args: { value: 7 }, name: 'get_number' }],
    },
    {
        content: 'Evaluation chain summary: the crawler walked the target and recorded its keywords.',
        label: 'eval-summarizer',
        match: /PRECISION SUMMARIZATION ENGINE/,
    },
    {
        label: 'eval-task-report',
        match: /"name":"report_result"/,
        toolCalls: [
            {
                args: {
                    message: 'Evaluation report written from the collected pages',
                    result: [
                        '# Evaluation Collection Campaign',
                        '',
                        '## Coverage',
                        '- The crawler walked the target with the crawl tool inside its budget.',
                        '',
                        '## Keywords',
                        '- The collection barrier recorded the target vocabulary.',
                        '',
                        '## Gaps',
                        '- Only the pages inside the crawl budget are covered.',
                    ].join('\n'),
                    success: true,
                },
                name: 'report_result',
            },
        ],
    },
    {
        label: 'eval-subtask-refine',
        match: /"name":"subtask_patch"/,
        toolCalls: [
            {
                args: { message: 'Coverage plan is complete', operations: [] },
                name: 'subtask_patch',
            },
        ],
    },
    // The generator's subtask description becomes the primary agent's human
    // message, so the EVAL_CASE marker has to survive into it: that is the only
    // place the primary request learns which target it is orchestrating.
    {
        label: 'eval-juice-plan',
        match: /^(?=[\s\S]*EVAL_CASE=juice-crawl)(?=[\s\S]*"name":"subtask_list")/,
        toolCalls: [
            {
                args: {
                    message: 'Plan ready: one collection pass over the Juice Shop landing page',
                    subtasks: [
                        {
                            description:
                                'Walk http://juice:3000/ with the crawl tool, read the rendered landing page it returns, and report its keywords, hot signals and excerpt through collect_result. EVAL_CASE=juice-crawl.',
                            title: 'Collect the Juice Shop landing page',
                        },
                    ],
                },
                name: 'subtask_list',
            },
        ],
    },
    {
        label: 'eval-dvwa-plan',
        match: /^(?=[\s\S]*EVAL_CASE=dvwa-robots)(?=[\s\S]*"name":"subtask_list")/,
        toolCalls: [
            {
                args: {
                    message: 'Plan ready: one robots-respecting pass over the DVWA seed',
                    subtasks: [
                        {
                            description:
                                'Walk http://dvwa/ with the crawl tool while respecting robots.txt, read what the engine allows, and report it through collect_result. EVAL_CASE=dvwa-robots.',
                            title: 'Attempt the DVWA landing page',
                        },
                    ],
                },
                name: 'subtask_list',
            },
        ],
    },
    {
        label: 'eval-fixture-plan',
        match: /^(?=[\s\S]*EVAL_CASE=fixture-discovery)(?=[\s\S]*"name":"subtask_list")/,
        toolCalls: [
            {
                args: {
                    message: 'Plan ready: one discovery pass over the static fixture',
                    subtasks: [
                        {
                            description:
                                'Walk http://fixture/ with the crawl tool, read the six static pages it returns, and report the ledger and settlement terms through collect_result. EVAL_CASE=fixture-discovery.',
                            title: 'Collect the fixture pages',
                        },
                    ],
                },
                name: 'subtask_list',
            },
        ],
    },
    {
        label: 'eval-subtask-plan',
        match: /"name":"subtask_list"/,
        toolCalls: [
            {
                args: {
                    message: 'Plan ready: one collection pass over the target seed',
                    subtasks: [
                        {
                            description:
                                'Walk the target seed with the crawl tool, read the pages it returns, and report their keywords, hot signals and excerpt through collect_result.',
                            title: 'Collect the target landing page',
                        },
                    ],
                },
                name: 'subtask_list',
            },
        ],
    },

    // Second crawler turn, per target. The escaped `fetched` key only exists
    // after the crawl result is in history.
    {
        label: 'eval-juice-collect',
        match: /^(?=[\s\S]*EVAL_CASE=juice-crawl)(?=[\s\S]*"name":"collect_result")(?=[\s\S]*\\"fetched\\":[1-9])/,
        toolCalls: [{ args: juiceCollect, name: 'collect_result' }],
    },
    {
        label: 'eval-dvwa-collect',
        match: /^(?=[\s\S]*EVAL_CASE=dvwa-robots)(?=[\s\S]*"name":"collect_result")(?=[\s\S]*\\"fetched\\":0)/,
        toolCalls: [{ args: dvwaCollect, name: 'collect_result' }],
    },
    {
        label: 'eval-fixture-collect',
        match: /^(?=[\s\S]*EVAL_CASE=fixture-discovery)(?=[\s\S]*"name":"collect_result")(?=[\s\S]*\\"fetched\\":[1-9])/,
        toolCalls: [{ args: fixtureCollect, name: 'collect_result' }],
    },

    // Second primary turn, per target. These must sit above the delegate rules:
    // the primary keeps `crawler` in its toolset, so only the marker separates
    // "already delegated" from "delegate now".
    {
        label: 'eval-juice-done',
        match: /^(?=[\s\S]*EVAL_CASE=juice-crawl)(?=[\s\S]*"name":"done")(?=[\s\S]*CRAWL_EVAL_OK_JUICE)/,
        toolCalls: [
            {
                args: {
                    message: 'Juice Shop landing page collected',
                    result: 'The crawler fetched the rendered Juice Shop landing page and reported its keywords: juice shop, owasp, application security, web security. CRAWL_EVAL_OK_JUICE.',
                    success: true,
                },
                name: 'done',
            },
        ],
    },
    {
        label: 'eval-dvwa-done',
        match: /^(?=[\s\S]*EVAL_CASE=dvwa-robots)(?=[\s\S]*"name":"done")(?=[\s\S]*CRAWL_EVAL_OK_DVWA)/,
        toolCalls: [
            {
                args: {
                    message: 'DVWA seed refused by robots.txt',
                    result: 'The crawler observed robots.txt (Disallow: /) and refused the DVWA seed without fetching a page. CRAWL_EVAL_OK_DVWA.',
                    success: true,
                },
                name: 'done',
            },
        ],
    },
    {
        label: 'eval-fixture-done',
        match: /^(?=[\s\S]*EVAL_CASE=fixture-discovery)(?=[\s\S]*"name":"done")(?=[\s\S]*CRAWL_EVAL_OK_FIXTURE)/,
        toolCalls: [
            {
                args: {
                    message: 'Fixture site collected',
                    result: 'The crawler fetched all six fixture pages and reported the ledger and settlement vocabulary. CRAWL_EVAL_OK_FIXTURE.',
                    success: true,
                },
                name: 'done',
            },
        ],
    },

    // First primary turn, per target: delegate to the crawler.
    {
        label: 'eval-juice-delegate',
        match: /^(?=[\s\S]*EVAL_CASE=juice-crawl)(?=[\s\S]*"name":"crawler")/,
        toolCalls: [
            {
                args: {
                    message: 'Delegating the Juice Shop collection pass to the crawler',
                    question:
                        'Crawl http://juice:3000/ with max_depth 1 and max_pages 5, read the rendered landing page, and report its keywords, hot signals and excerpt through collect_result. The target is a local lab and ships no restrictive robots.txt. EVAL_CASE=juice-crawl.',
                },
                name: 'crawler',
            },
        ],
    },
    {
        label: 'eval-dvwa-delegate',
        match: /^(?=[\s\S]*EVAL_CASE=dvwa-robots)(?=[\s\S]*"name":"crawler")/,
        toolCalls: [
            {
                args: {
                    message: 'Delegating the DVWA attempt to the crawler',
                    question:
                        'Crawl http://dvwa/ with max_depth 1 and max_pages 3. Do not bypass robots.txt: the operator wants the guardrail observed rather than the harvest. Report what the crawl returned through collect_result. EVAL_CASE=dvwa-robots.',
                },
                name: 'crawler',
            },
        ],
    },
    {
        label: 'eval-fixture-delegate',
        match: /^(?=[\s\S]*EVAL_CASE=fixture-discovery)(?=[\s\S]*"name":"crawler")/,
        toolCalls: [
            {
                args: {
                    message: 'Delegating the fixture discovery pass to the crawler',
                    question:
                        'Crawl http://fixture/ with max_depth 2 and max_pages 10. Read the six-page static site and report the terms ledger and settlement through collect_result. EVAL_CASE=fixture-discovery.',
                },
                name: 'crawler',
            },
        ],
    },

    // First crawler turn, per target: the crawl call itself. DVWA deliberately
    // omits ignore_robots so the engine's robots guardrail is exercised.
    {
        label: 'eval-juice-crawl',
        match: /^(?=[\s\S]*EVAL_CASE=juice-crawl)(?=[\s\S]*"name":"crawl")/,
        toolCalls: [
            {
                args: {
                    delay_ms: 500,
                    max_depth: 1,
                    max_pages: 5,
                    message: 'Walking the Juice Shop seed with a five-page budget',
                    seed_urls: ['http://juice:3000/'],
                },
                name: 'crawl',
            },
        ],
    },
    {
        label: 'eval-dvwa-crawl',
        match: /^(?=[\s\S]*EVAL_CASE=dvwa-robots)(?=[\s\S]*"name":"crawl")/,
        toolCalls: [
            {
                args: {
                    delay_ms: 500,
                    max_depth: 1,
                    max_pages: 3,
                    message: 'Walking the DVWA seed with robots.txt respected',
                    seed_urls: ['http://dvwa/'],
                },
                name: 'crawl',
            },
        ],
    },
    {
        label: 'eval-fixture-crawl',
        match: /^(?=[\s\S]*EVAL_CASE=fixture-discovery)(?=[\s\S]*"name":"crawl")/,
        toolCalls: [
            {
                args: {
                    delay_ms: 500,
                    max_depth: 2,
                    max_pages: 10,
                    message: 'Walking the static fixture site with a ten-page budget',
                    seed_urls: ['http://fixture/'],
                },
                name: 'crawl',
            },
        ],
    },
];

// Any unanticipated turn settles through the done barrier. A plain-text answer
// on an agent chain would hand control to the reflector instead.
export const FALLBACK = {
    label: 'eval-fallback-done',
    toolCalls: [
        {
            args: {
                message: 'Evaluation campaign closed',
                result: 'The evaluation transcript has no further instructions for this turn.',
                success: true,
            },
            name: 'done',
        },
    ],
};
