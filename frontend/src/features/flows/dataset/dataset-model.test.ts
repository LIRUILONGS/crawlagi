import { describe, expect, it } from 'vitest';

import type { ToolCallLog } from '@/features/flows/collection/keywords';

import { ToolCallStatus } from '@/graphql/types';

import { buildChartData, collectRecords, type DatasetResult, formatRecordsCsv, latestDataset } from './dataset-model';

let nextId = 0;

const toolCall = (name: string, args: unknown, result: unknown = {}): ToolCallLog => {
    nextId += 1;

    return {
        args: typeof args === 'string' ? args : JSON.stringify(args),
        createdAt: '2026-01-15T11:30:00Z',
        durationSeconds: 1,
        id: `call-${nextId}`,
        name,
        result: typeof result === 'string' ? result : JSON.stringify(result),
        status: ToolCallStatus.Finished,
    };
};

const datasetArgs = (overrides: Partial<DatasetResult> = {}): DatasetResult => ({
    fields: [
        { description: 'Item title', name: 'title', type: 'string' },
        { description: 'Where the item came from', name: 'source_url', type: 'string' },
    ],
    groups: [
        { count: 1, field: 'out_of_scope', value: 'false' },
        { count: 1, field: 'out_of_scope', value: 'true' },
    ],
    items: [
        { out_of_scope: false, source_url: 'https://a.example/1', title: 'Alpha' },
        { out_of_scope: true, source_url: 'https://b.example/2', title: 'Beta' },
    ],
    message: 'Curator finished',
    notes: ['One item is out of scope.'],
    stats: { records: 3 },
    summary: 'Two curated items',
    ...overrides,
});

const keywordCall = (terms: Array<string>, records: Array<Record<string, unknown>> = []) =>
    toolCall(
        'collect_result',
        {
            hot_signals: terms.map((term, index) => ({
                source: 'title',
                term,
                weight: (terms.length - index) / 100,
            })),
            keywords: terms,
            pages_collected: 2,
            records,
            url: 'https://a.example/docs',
        },
        {},
    );

const crawlCall = (fetched: number, skipped: number, reasons: Array<string>) =>
    toolCall(
        'crawl',
        { max_pages: 10, seed_urls: ['https://a.example/docs'] },
        {
            fetched,
            pages: [
                { url: 'https://a.example/docs' },
                ...reasons.map((reason) => ({ skipped_reason: reason, url: 'https://a.example/skip' })),
            ],
            skipped,
        },
    );

describe('latestDataset', () => {
    it('returns null when no dataset_result was recorded', () => {
        expect(latestDataset([toolCall('collect_result', { records: [] })])).toBeNull();
    });

    it('parses the latest dataset_result and defaults every optional section', () => {
        const parsed = latestDataset([
            toolCall('dataset_result', datasetArgs({ summary: 'Old summary' })),
            toolCall('dataset_result', datasetArgs()),
        ]);

        expect(parsed).toEqual({
            fields: [
                { description: 'Item title', name: 'title', type: 'string' },
                { description: 'Where the item came from', name: 'source_url', type: 'string' },
            ],
            groups: [
                { count: 1, field: 'out_of_scope', value: 'false' },
                { count: 1, field: 'out_of_scope', value: 'true' },
            ],
            items: [
                { out_of_scope: false, source_url: 'https://a.example/1', title: 'Alpha' },
                { out_of_scope: true, source_url: 'https://b.example/2', title: 'Beta' },
            ],
            message: 'Curator finished',
            notes: ['One item is out of scope.'],
            stats: { records: 3 },
            summary: 'Two curated items',
        });

        expect(
            latestDataset([toolCall('dataset_result', { fields: 'not an array', items: [null, 'text', {}] })]),
        ).toEqual({
            fields: [],
            groups: [],
            items: [{}],
            message: '',
            notes: [],
            stats: {},
            summary: '',
        });
    });

    it('returns null when the latest dataset_result is not a JSON object', () => {
        expect(latestDataset([toolCall('dataset_result', '{not valid json')])).toBeNull();
        expect(latestDataset([toolCall('dataset_result', '[]')])).toBeNull();
        expect(latestDataset([toolCall('dataset_result', 'null')])).toBeNull();
    });

    it('stringifies non-string group values', () => {
        const parsed = latestDataset([
            toolCall('dataset_result', {
                groups: [{ count: 2, field: 'out_of_scope', value: false }],
            }),
        ]);

        expect(parsed?.groups).toEqual([{ count: 2, field: 'out_of_scope', value: 'false' }]);
    });
});

describe('collectRecords', () => {
    it('merges records from every collect_result and ignores malformed payloads', () => {
        const records = collectRecords([
            toolCall('collect_result', { records: [{ source_url: 'https://a.example', title: 'A' }] }),
            toolCall('collect_result', '{not valid json'),
            toolCall('collect_result', { records: 'not an array' }),
            toolCall('collect_result', {
                records: [null, 'text', 5, { source_url: 'https://b.example', title: 'B' }],
            }),
            toolCall('crawl', { records: [{ title: 'Not a collected record' }] }),
        ]);

        expect(records).toEqual([
            { source_url: 'https://a.example', title: 'A' },
            { source_url: 'https://b.example', title: 'B' },
        ]);
    });
});

describe('buildChartData', () => {
    const terms = Array.from({ length: 14 }, (_, index) => `term-${String(index + 1).padStart(2, '0')}`);
    const calls = [
        crawlCall(3, 2, ['robots', 'duplicate']),
        crawlCall(1, 1, ['budget']),
        keywordCall(terms, [
            { source_url: 'https://a.example/1', title: 'Alpha' },
            { source_url: 'https://b.example/2', title: 'Beta' },
        ]),
        toolCall(
            'collect_result',
            {
                pages_collected: 1,
                records: [{ source_url: 'https://c.example/3', title: 'Gamma' }],
                url: 'https://c.example/docs',
            },
            {},
        ),
        toolCall('dataset_result', datasetArgs()),
    ];
    const dataset = latestDataset(calls);

    it('builds per-crawl volume, skip reasons, top keyword weights, groups and totals', () => {
        const data = buildChartData(calls, dataset);

        expect(data.crawlVolume).toEqual({
            categories: ['Crawl 1', 'Crawl 2'],
            fetched: [3, 1],
            skipped: [2, 1],
        });
        expect(data.skipReasons).toEqual({
            names: ['budget', 'duplicate', 'robots'],
            values: [1, 1, 1],
        });
        expect(data.keywordWeights.names).toEqual(terms.slice(0, 12));
        expect(data.keywordWeights.names).toHaveLength(12);
        expect(data.keywordWeights.values[0]).toBeCloseTo(0.14);
        expect(data.itemGroups).toEqual({
            names: ['out_of_scope: false', 'out_of_scope: true'],
            values: [1, 1],
        });
        expect(data.totals).toEqual({
            crawls: 2,
            datasetItems: 2,
            keywords: 14,
            pagesFetched: 4,
            pagesSkipped: 3,
            records: 3,
            sources: 3,
        });
    });

    it('groups items by scope or source host when the dataset has no groups', () => {
        const withoutGroups = dataset && { ...dataset, groups: [] };
        const data = buildChartData(calls, withoutGroups);

        expect(data.itemGroups).toEqual({
            names: ['in_scope', 'out_of_scope'],
            values: [1, 1],
        });

        const hosts = buildChartData(calls, {
            ...datasetArgs(),
            groups: [],
            items: [
                { source_url: 'https://docs.example/a' },
                { source_url: 'https://docs.example/b' },
                { source_url: 'https://blog.example/c' },
            ],
        });

        expect(hosts.itemGroups).toEqual({
            names: ['docs.example', 'blog.example'],
            values: [2, 1],
        });
    });

    it('falls back to raw collect records for the item group chart', () => {
        const data = buildChartData(calls, null);

        expect(data.itemGroups).toEqual({
            names: ['a.example', 'b.example', 'c.example'],
            values: [1, 1, 1],
        });
        expect(data.totals.datasetItems).toBe(0);
    });

    it('keeps the series empty when the run has no crawl or dataset data', () => {
        const data = buildChartData([], null);

        expect(data.crawlVolume).toEqual({ categories: [], fetched: [], skipped: [] });
        expect(data.skipReasons).toEqual({ names: [], values: [] });
        expect(data.keywordWeights).toEqual({ names: [], values: [] });
        expect(data.itemGroups).toEqual({ names: [], values: [] });
        expect(data.totals).toEqual({
            crawls: 0,
            datasetItems: 0,
            keywords: 0,
            pagesFetched: 0,
            pagesSkipped: 0,
            records: 0,
            sources: 0,
        });
    });
});

describe('formatRecordsCsv', () => {
    it('quotes cells with commas, quotes or line breaks', () => {
        const csv = formatRecordsCsv(
            ['source_url', 'title', 'note'],
            [
                {
                    note: 'say "hi"',
                    source_url: 'https://a.example/item',
                    title: 'a, b',
                },
                { note: 'line one\nline two', source_url: 'https://b.example/item', title: 'plain' },
            ],
        );

        expect(csv).toBe(
            'source_url,title,note\n' +
                'https://a.example/item,"a, b","say ""hi"""\n' +
                'https://b.example/item,plain,"line one\nline two"',
        );
    });
});
