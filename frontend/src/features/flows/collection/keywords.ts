import type { ToolCallLogFragmentFragment } from '@/graphql/types';

export interface CollectPayload {
    excerpt: string;
    hot_signals: Array<CollectSignal>;
    keywords: Array<string>;
    pages_collected: number;
    pages_skipped: number;
    summary: string;
    title: string;
    url: string;
}

export interface CollectSignal {
    source: string;
    term: string;
    weight: number;
}

export interface CrawlStat {
    at: string;
    clamped: boolean;
    durationSeconds: number;
    fetched: number;
    id: string;
    linksSeen: number;
    maxPages: number;
    seeds: Array<string>;
    skipped: number;
    skipReasons: Record<string, number>;
    status: ToolCallLog['status'];
    truncated: boolean;
}

export interface KeywordRow {
    bestSource: string;
    pages: number;
    sources: number;
    term: string;
    urls: Array<string>;
    weight: number;
}

export type ToolCallLog = Pick<
    ToolCallLogFragmentFragment,
    'args' | 'createdAt' | 'durationSeconds' | 'id' | 'name' | 'result' | 'status'
>;

const isRecord = (value: unknown): value is Record<string, unknown> =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

const asString = (value: unknown): string => (typeof value === 'string' ? value : '');

const asNumber = (value: unknown): number => (typeof value === 'number' && Number.isFinite(value) ? value : 0);

const asStringArray = (value: unknown): Array<string> =>
    Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : [];

const parseJsonObject = (value: string): null | Record<string, unknown> => {
    try {
        const parsed: unknown = JSON.parse(value);

        return isRecord(parsed) ? parsed : null;
    } catch {
        return null;
    }
};

/**
 * `collect_result` args are the crawler's barrier payload, serialized by the backend as-is. A batch
 * that collected nothing may legitimately carry empty keywords, so only a payload with neither a
 * keyword nor a URL is unusable; null tells the caller to skip it rather than render a blank row.
 */
export const parseCollectArgs = (args: string): CollectPayload | null => {
    const parsed = parseJsonObject(args);

    if (!parsed) {
        return null;
    }

    const keywords = asStringArray(parsed.keywords)
        .map((keyword) => keyword.trim())
        .filter((keyword) => keyword.length > 0);
    const url = asString(parsed.url).trim();

    if (keywords.length === 0 && url === '') {
        return null;
    }

    const hotSignals = Array.isArray(parsed.hot_signals)
        ? parsed.hot_signals
              .filter(isRecord)
              .map((signal) => ({
                  source: asString(signal.source).trim(),
                  term: asString(signal.term).trim(),
                  weight: asNumber(signal.weight),
              }))
              .filter((signal) => signal.term.length > 0)
        : [];

    return {
        excerpt: asString(parsed.excerpt),
        hot_signals: hotSignals,
        keywords,
        pages_collected: asNumber(parsed.pages_collected),
        pages_skipped: asNumber(parsed.pages_skipped),
        summary: asString(parsed.summary),
        title: asString(parsed.title),
        url,
    };
};

interface KeywordAccumulator {
    bestSource: string;
    pages: number;
    sources: number;
    // The term as first seen, so mixed casing from different payloads still merges under one row.
    term: string;
    urls: Set<string>;
    weight: number;
}

const signalOfPayload = (payload: CollectPayload): Map<string, { source: string; term: string; weight: number }> => {
    const local = new Map<string, { source: string; term: string; weight: number }>();

    for (const keyword of payload.keywords) {
        const key = keyword.toLowerCase();

        if (!local.has(key)) {
            local.set(key, { source: '', term: keyword, weight: 0 });
        }
    }

    for (const signal of payload.hot_signals) {
        const key = signal.term.toLowerCase();
        const held = local.get(key);

        if (!held) {
            local.set(key, { source: signal.source, term: signal.term, weight: signal.weight });

            continue;
        }

        if (signal.weight > held.weight) {
            held.weight = signal.weight;
            held.source = signal.source;
        } else if (signal.weight === held.weight && held.source === '') {
            held.source = signal.source;
        }
    }

    return local;
};

/**
 * Ranks every term the crawler reported from its `collect_result` batches. `weight` is a maximum
 * rather than a sum: the same term judged twice is still as hot as its strongest evidence, while
 * `sources` counts how many batches independently contained it. `pages` totals the batches' kept
 * pages, so a row's weight and its page support stay separate numbers.
 */
export const aggregateKeywords = (toolCalls: Array<ToolCallLog>): Array<KeywordRow> => {
    const rows = new Map<string, KeywordAccumulator>();

    for (const call of toolCalls) {
        if (call.name !== 'collect_result') {
            continue;
        }

        const payload = parseCollectArgs(call.args);

        if (!payload) {
            continue;
        }

        for (const [key, info] of signalOfPayload(payload)) {
            const held = rows.get(key) ?? {
                bestSource: '',
                pages: 0,
                sources: 0,
                term: info.term,
                urls: new Set<string>(),
                weight: 0,
            };

            if (info.weight > held.weight) {
                held.weight = info.weight;
                held.bestSource = info.source;
            } else if (info.weight === held.weight && held.bestSource === '' && info.source !== '') {
                held.bestSource = info.source;
            }

            held.sources += 1;

            if (payload.url !== '') {
                held.urls.add(payload.url);
            }

            held.pages += payload.pages_collected;

            rows.set(key, held);
        }
    }

    return [...rows.values()]
        .map<KeywordRow>((held) => ({
            bestSource: held.bestSource,
            pages: held.pages,
            sources: held.sources,
            term: held.term,
            urls: [...held.urls],
            weight: held.weight,
        }))
        .sort((left, right) => {
            if (right.weight !== left.weight) {
                return right.weight - left.weight;
            }

            if (right.sources !== left.sources) {
                return right.sources - left.sources;
            }

            return left.term.localeCompare(right.term);
        });
};

/**
 * One row per `crawl` call, decoded from the tool's own args and result JSON. Anything the payload
 * cannot supply stays at zero so a malformed result still renders a row carrying the log's status.
 */
export const crawlStats = (toolCalls: Array<ToolCallLog>): Array<CrawlStat> =>
    toolCalls
        .filter((call) => call.name === 'crawl')
        .map((call) => {
            const args = parseJsonObject(call.args);
            const result = parseJsonObject(call.result);

            const skipReasons: Record<string, number> = {};

            if (result && Array.isArray(result.pages)) {
                for (const page of result.pages) {
                    if (!isRecord(page)) {
                        continue;
                    }

                    const reason = asString(page.skipped_reason).trim();

                    if (reason !== '') {
                        skipReasons[reason] = (skipReasons[reason] ?? 0) + 1;
                    }
                }
            }

            return {
                at: call.createdAt,
                clamped: result?.clamped === true,
                durationSeconds: asNumber(call.durationSeconds),
                fetched: asNumber(result?.fetched),
                id: call.id,
                linksSeen: asNumber(result?.links_seen),
                maxPages: asNumber(args?.max_pages),
                seeds: asStringArray(args?.seed_urls),
                skipped: asNumber(result?.skipped),
                skipReasons,
                status: call.status,
                truncated: result?.truncated === true,
            };
        });
