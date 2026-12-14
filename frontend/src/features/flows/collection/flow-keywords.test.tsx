import { render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';

import type { KeywordRow } from './keywords';

const state = vi.hoisted(() => ({
    flowData: undefined as undefined | { toolCalls?: Array<unknown> },
    flowId: '1' as null | string,
}));

vi.mock('@/providers/flow-provider', () => ({
    useFlow: () => ({ flowData: state.flowData, flowId: state.flowId }),
}));

import FlowKeywords, { formatKeywordsCsv } from './flow-keywords';

const collectCall = (args: Record<string, unknown>, id: string) => ({
    args: JSON.stringify(args),
    callId: `call-${id}`,
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 1,
    id,
    name: 'collect_result',
    result: '',
    status: 'finished',
    subtaskId: null,
    taskId: null,
});

const renderKeywords = (toolCalls?: Array<unknown>, flowId: null | string = '1') => {
    state.flowData = toolCalls === undefined ? undefined : { toolCalls };
    state.flowId = flowId;

    return render(
        <MemoryRouter>
            <FlowKeywords />
        </MemoryRouter>,
    );
};

describe('FlowKeywords', () => {
    it('states the empty result when nothing has been collected', () => {
        renderKeywords(undefined);

        expect(screen.getByText(/has not returned a collect_result payload/)).toBeInTheDocument();
    });

    it('aggregates a shared term across two payloads with two sources', () => {
        renderKeywords([
            collectCall(
                {
                    hot_signals: [{ source: 'title', term: 'shared', weight: 0.9 }],
                    keywords: ['alpha', 'shared'],
                    pages_collected: 3,
                    pages_skipped: 1,
                    url: 'https://a.example/x',
                },
                '1',
            ),
            collectCall(
                {
                    hot_signals: [{ source: 'body', term: 'shared', weight: 0.6 }],
                    keywords: ['beta', 'shared'],
                    pages_collected: 2,
                    pages_skipped: 4,
                    url: 'https://b.example/y',
                },
                '2',
            ),
        ]);

        const row = screen.getByText('shared').closest('tr');

        expect(row).not.toBeNull();
        expect(within(row as HTMLElement).getByText('2')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText('0.90')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText('title')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText('https://a.example/x')).toBeInTheDocument();

        const coverageLine = screen.getByText(/Pages collected/).closest('p');

        expect(coverageLine).not.toBeNull();
        expect(coverageLine).toHaveTextContent('Pages collected 5');
        expect(coverageLine).toHaveTextContent('skipped 5');
        expect(screen.getByRole('link', { name: /View flow report/i })).toHaveAttribute(
            'href',
            '/flows/1/report',
        );
    });

    it('formats the collected keywords as CSV with the contract header', () => {
        const rows: Array<KeywordRow> = [
            {
                bestSource: 'title',
                pages: 5,
                sources: 2,
                term: 'shared',
                urls: ['https://a.example/x'],
                weight: 0.9,
            },
        ];

        expect(formatKeywordsCsv(rows)).toBe('term,weight,sources,best_source,url\nshared,0.9,2,title,https://a.example/x');
    });

    it('quotes a CSV cell that carries a comma', () => {
        const rows: Array<KeywordRow> = [
            {
                bestSource: 'title, lead',
                pages: 1,
                sources: 1,
                term: 'ai, chips',
                urls: [],
                weight: 0.5,
            },
        ];

        expect(formatKeywordsCsv(rows)).toBe('term,weight,sources,best_source,url\n"ai, chips",0.5,1,"title, lead",');
    });
});
