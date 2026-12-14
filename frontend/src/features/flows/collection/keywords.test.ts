import { describe, expect, it } from 'vitest';

import { ToolCallStatus } from '@/graphql/types';

import type { ToolCallLog } from './keywords';

import { aggregateKeywords, crawlStats, parseCollectArgs } from './keywords';

const call = (overrides: Partial<ToolCallLog> & Pick<ToolCallLog, 'args' | 'name' | 'result'>): ToolCallLog => ({
    createdAt: '2026-01-01T00:00:00Z',
    durationSeconds: 1,
    id: 'call-1',
    status: ToolCallStatus.Finished,
    ...overrides,
});

const collectCall = (id: string, payload: unknown): ToolCallLog =>
    call({ args: JSON.stringify(payload), id, name: 'collect_result', result: '' });

describe('parseCollectArgs', () => {
    it.each([
        {
            args: JSON.stringify({
                excerpt: 'excerpt text',
                hot_signals: [{ source: 'title', term: 'ai chip', weight: 0.82 }],
                keywords: ['ai chip', 'semiconductor'],
                pages_collected: 3,
                pages_skipped: 1,
                summary: 'summary text',
                title: 'AI chip shipments',
                url: 'https://example.test/a',
            }),
            expected: {
                excerpt: 'excerpt text',
                hot_signals: [{ source: 'title', term: 'ai chip', weight: 0.82 }],
                keywords: ['ai chip', 'semiconductor'],
                pages_collected: 3,
                pages_skipped: 1,
                summary: 'summary text',
                title: 'AI chip shipments',
                url: 'https://example.test/a',
            },
            name: 'decodes and normalises a full payload',
        },
        { args: '{not json', expected: null, name: 'returns null on invalid JSON' },
        { args: 'null', expected: null, name: 'returns null on a JSON null' },
        {
            args: JSON.stringify({ keywords: [], url: '' }),
            expected: null,
            name: 'returns null when there is neither a keyword nor a url',
        },
        {
            args: JSON.stringify({ keywords: [], url: 'https://example.test/empty' }),
            expected: {
                excerpt: '',
                hot_signals: [],
                keywords: [],
                pages_collected: 0,
                pages_skipped: 0,
                summary: '',
                title: '',
                url: 'https://example.test/empty',
            },
            name: 'keeps a url-only payload with empty keywords',
        },
    ])('$name', ({ args, expected }) => {
        expect(parseCollectArgs(args)).toEqual(expected);
    });
});

describe('aggregateKeywords', () => {
    it('merges a shared term case-insensitively, keeping its max weight and counting both sources', () => {
        const calls = [
            collectCall('a', {
                hot_signals: [
                    { source: 'title', term: 'ai chip', weight: 0.5 },
                    { source: 'lead', term: 'semiconductor', weight: 0.3 },
                ],
                keywords: ['ai chip', 'semiconductor'],
                pages_collected: 4,
                url: 'https://a.test/',
            }),
            collectCall('b', {
                hot_signals: [
                    { source: 'lead', term: 'ai chip', weight: 0.9 },
                    { source: 'title', term: 'battery', weight: 0.7 },
                ],
                keywords: ['AI Chip', 'battery'],
                pages_collected: 2,
                url: 'https://b.test/',
            }),
            // No keywords and no hot signal: parsed, then contributes nothing.
            collectCall('empty', { keywords: [], url: 'https://empty.test/' }),
        ];

        expect(aggregateKeywords(calls)).toEqual([
            {
                bestSource: 'lead',
                pages: 6,
                sources: 2,
                term: 'ai chip',
                urls: ['https://a.test/', 'https://b.test/'],
                weight: 0.9,
            },
            {
                bestSource: 'title',
                pages: 2,
                sources: 1,
                term: 'battery',
                urls: ['https://b.test/'],
                weight: 0.7,
            },
            {
                bestSource: 'lead',
                pages: 4,
                sources: 1,
                term: 'semiconductor',
                urls: ['https://a.test/'],
                weight: 0.3,
            },
        ]);
    });

    it('ignores calls that are not collect_result', () => {
        expect(aggregateKeywords([call({ args: '{"keywords":["x"],"url":"u"}', name: 'crawl', result: '' })])).toEqual(
            [],
        );
    });

    it.each([
        { args: '{not json', name: 'invalid JSON' },
        { args: JSON.stringify({ keywords: [], url: '' }), name: 'no keywords and no url' },
    ])('skips a payload with $name', ({ args }) => {
        expect(aggregateKeywords([call({ args, name: 'collect_result', result: '' })])).toEqual([]);
    });
});

describe('crawlStats', () => {
    it('counts skipped reasons per kind and propagates clamped and truncated', () => {
        const calls = [
            call({
                args: JSON.stringify({ max_pages: 5, seed_urls: ['https://x.test/', 'https://y.test/'] }),
                durationSeconds: 2.5,
                name: 'crawl',
                result: JSON.stringify({
                    clamped: true,
                    fetched: 1,
                    links_seen: 7,
                    pages: [
                        { skipped_reason: 'robots', url: 'https://x.test/secret' },
                        { skipped_reason: 'duplicate', url: 'https://x.test/a' },
                        { url: 'https://x.test/b' },
                    ],
                    skipped: 2,
                    truncated: true,
                }),
            }),
        ];

        expect(crawlStats(calls)).toEqual([
            {
                at: '2026-01-01T00:00:00Z',
                clamped: true,
                durationSeconds: 2.5,
                fetched: 1,
                id: 'call-1',
                linksSeen: 7,
                maxPages: 5,
                seeds: ['https://x.test/', 'https://y.test/'],
                skipped: 2,
                skipReasons: { duplicate: 1, robots: 1 },
                status: ToolCallStatus.Finished,
                truncated: true,
            },
        ]);
    });

    it('yields a zero row carrying the log status when args and result are invalid JSON', () => {
        const calls = [
            call({
                args: 'not json',
                durationSeconds: 0,
                name: 'crawl',
                result: 'also not json',
                status: ToolCallStatus.Failed,
            }),
        ];

        expect(crawlStats(calls)).toEqual([
            {
                at: '2026-01-01T00:00:00Z',
                clamped: false,
                durationSeconds: 0,
                fetched: 0,
                id: 'call-1',
                linksSeen: 0,
                maxPages: 0,
                seeds: [],
                skipped: 0,
                skipReasons: {},
                status: ToolCallStatus.Failed,
                truncated: false,
            },
        ]);
    });

    it('keeps one row per crawl call and ignores other calls', () => {
        const calls = [
            call({ args: '{}', id: 'c1', name: 'crawl', result: '{"fetched":2}' }),
            call({ args: '{}', id: 'c2', name: 'collect_result', result: '' }),
            call({ args: '{}', id: 'c3', name: 'crawl', result: '{"fetched":4}' }),
        ];

        expect(crawlStats(calls).map((stat) => [stat.id, stat.fetched])).toEqual([
            ['c1', 2],
            ['c3', 4],
        ]);
    });
});
