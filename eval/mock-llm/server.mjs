// OpenAI-compatible mock LLM for the evaluation stack. It is the same protocol
// shape as frontend/e2e/mock-llm/server.mjs — streaming and non-streaming
// chat completions, tool calls, embeddings — with one eval-owned transcript so
// the shared Tier-2 mock and its DVWA transcript stay untouched.
//
// MOCK_LLM_SCENARIO must be `crawl` for this server; the eval stack sets it so a
// reader can see which transcript a run used.
import { createServer } from 'node:http';

import { FALLBACK, RULES } from './scenario-crawl.mjs';

const SCENARIO = { fallback: FALLBACK, name: 'crawl', rules: RULES };
const PORT = 8080;

const readBody = (request) =>
    new Promise((resolve) => {
        let body = '';

        request.on('data', (chunk) => {
            body += chunk;
        });
        request.on('end', () => resolve(body));
    });

const pickAnswer = (payload) => {
    const text = JSON.stringify(payload);

    for (const rule of SCENARIO.rules) {
        if (rule.match.test(text)) {
            return rule;
        }
    }

    return SCENARIO.fallback;
};

let completionCounter = 0;

const completionMessage = (rule) => {
    const message = { content: rule.content ?? null, role: 'assistant' };

    if (rule.toolCalls) {
        message.tool_calls = rule.toolCalls.map((call, index) => ({
            function: { arguments: JSON.stringify(call.args ?? {}), name: call.name },
            id: `call_${String(completionCounter * 10 + index).padStart(6, '0')}`,
            type: 'function',
        }));
    }

    return message;
};

const respondJson = (response, status, payload) => {
    response.writeHead(status, { 'content-type': 'application/json' });
    response.end(JSON.stringify(payload));
};

const respondError = (response, status, message) =>
    respondJson(response, status, { error: { code: null, message, param: null, type: 'invalid_request_error' } });

const respondCompletion = (response, payload, rule) => {
    completionCounter += 1;
    const id = `chatcmpl-eval-${completionCounter}`;
    const message = completionMessage(rule);
    const finishReason = rule.toolCalls ? 'tool_calls' : 'stop';
    const usage = { completion_tokens: 7, prompt_tokens: 11, total_tokens: 18 };

    if (!payload.stream) {
        respondJson(response, 200, {
            choices: [{ finish_reason: finishReason, index: 0, message }],
            created: 1767225600,
            id,
            model: payload.model ?? 'eval-mock',
            object: 'chat.completion',
            usage,
        });

        return;
    }

    response.writeHead(200, {
        'cache-control': 'no-cache',
        connection: 'keep-alive',
        'content-type': 'text/event-stream',
    });

    const chunk = (delta, finish = null) =>
        response.write(
            `data: ${JSON.stringify({
                choices: [{ delta, finish_reason: finish, index: 0 }],
                created: 1767225600,
                id,
                model: payload.model ?? 'eval-mock',
                object: 'chat.completion.chunk',
            })}\n\n`,
        );

    chunk({ role: 'assistant' });

    if (message.tool_calls) {
        chunk({
            tool_calls: message.tool_calls.map((call, index) => ({ index, ...call })),
        });
    } else {
        for (const piece of String(message.content ?? '').match(/.{1,24}/gs) ?? []) {
            chunk({ content: piece });
        }
    }

    chunk({}, finishReason);
    response.write(`data: [DONE]\n\n`);
    response.end();
};

// Same text in, same vector out, so a knowledge document's chunks keep stable
// coordinates across runs. Copied from the Tier-2 mock so the evaluation stack
// answers /embeddings too.
const EMBEDDING_DIMENSIONS = 1536;

const embed = (text) => {
    const vector = new Array(EMBEDDING_DIMENSIONS).fill(0);
    let hash = 0;

    for (let index = 0; index < text.length; index += 1) {
        hash = (hash * 31 + text.charCodeAt(index)) % 2147483647;
        vector[index % EMBEDDING_DIMENSIONS] += ((hash % 2000) - 1000) / 1000;
    }

    const length = Math.sqrt(vector.reduce((total, value) => total + value * value, 0)) || 1;

    return vector.map((value) => value / length);
};

createServer(async (request, response) => {
    const { url = '' } = request;

    if (request.method === 'POST' && url.endsWith('/embeddings')) {
        let payload;

        try {
            payload = JSON.parse((await readBody(request)) || '{}');
        } catch (error) {
            respondError(response, 400, `eval-mock: invalid JSON body: ${error}`);

            return;
        }

        const input = Array.isArray(payload?.input) ? payload.input : [payload?.input ?? ''];

        console.log(`[eval-mock] embeddings: ${input.length} input(s)`);
        respondJson(response, 200, {
            data: input.map((text, index) => ({
                embedding: embed(String(text)),
                index,
                object: 'embedding',
            })),
            model: payload?.model ?? 'eval-mock-embed',
            object: 'list',
            usage: { prompt_tokens: input.length, total_tokens: input.length },
        });

        return;
    }

    if (request.method === 'POST' && url.endsWith('/chat/completions')) {
        let payload;

        try {
            payload = JSON.parse((await readBody(request)) || '{}');

            if (typeof payload !== 'object' || payload === null || Array.isArray(payload)) {
                throw new Error('body must be a JSON object');
            }
        } catch (error) {
            respondError(response, 400, `eval-mock: invalid JSON body: ${error}`);

            return;
        }

        const rule = pickAnswer(payload);
        const toolList = Array.isArray(payload.tools) ? payload.tools : [];
        const toolNames = toolList.map((tool) => tool?.function?.name ?? tool?.type ?? '?').join(',');

        console.log(`[eval-mock] ${rule.label}: ${payload.stream ? 'stream' : 'plain'} tools=[${toolNames}]`);

        respondCompletion(response, payload, rule);

        return;
    }

    if (request.method === 'GET' && url.endsWith('/models')) {
        respondJson(response, 200, {
            data: [{ id: 'eval-mock', object: 'model', owned_by: 'eval' }],
            object: 'list',
        });

        return;
    }

    respondError(response, 404, `eval-mock: unhandled ${request.method} ${url}`);
}).listen(PORT, () =>
    console.log(`[eval-mock] listening on :${PORT} scenario=${SCENARIO.name} rules=${SCENARIO.rules.length}`),
);
