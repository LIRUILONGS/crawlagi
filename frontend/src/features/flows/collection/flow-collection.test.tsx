import { render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { ToolCallStatus } from '@/graphql/types';

const state = vi.hoisted(() => ({
    flowData: undefined as undefined | { toolCalls?: Array<unknown> },
}));

vi.mock('@/providers/flow-provider', () => ({
    useFlow: () => ({ flowData: state.flowData, flowId: '1' }),
}));

import FlowCollection from './flow-collection';

const crawlCall = (overrides: Record<string, unknown> = {}) => ({
    args: JSON.stringify({ max_pages: 5, seed_urls: ['https://example.com/news'] }),
    callId: 'call-1',
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 2.5,
    id: 'tc-1',
    name: 'crawl',
    result: JSON.stringify({
        budget: { max_pages: 5 },
        clamped: false,
        fetched: 2,
        links_seen: 9,
        pages: [
            { url: 'https://example.com/a' },
            { url: 'https://example.com/b' },
            { skipped_reason: 'robots', url: 'https://example.com/private' },
        ],
        skipped: 1,
        truncated: false,
    }),
    status: ToolCallStatus.Finished,
    subtaskId: null,
    taskId: null,
    ...overrides,
});

const renderCollection = (toolCalls?: Array<unknown>) => {
    state.flowData = toolCalls === undefined ? undefined : { toolCalls };

    return render(<FlowCollection />);
};

describe('FlowCollection', () => {
    it('says no crawl has run when the flow carries no tool calls', () => {
        renderCollection(undefined);

        expect(screen.getByText('No crawl has run yet')).toBeInTheDocument();
        expect(screen.getByText('Crawl calls')).toBeInTheDocument();
    });

    it('renders one crawl row with its robots skip and budget', () => {
        renderCollection([crawlCall()]);

        const row = screen.getByRole('listitem');

        expect(within(row).getByText('Finished')).toBeInTheDocument();
        expect(within(row).getByText('https://example.com/news')).toBeInTheDocument();
        expect(within(row).getByText('2')).toBeInTheDocument();
        expect(within(row).getByText('1')).toBeInTheDocument();
        expect(within(row).getByText('5')).toBeInTheDocument();
        expect(within(row).getByText(/robots/)).toBeInTheDocument();
        expect(within(row).getByText('2.5s')).toBeInTheDocument();
    });

    it('renders the robots skip chip count without opacity-based dimming', () => {
        renderCollection([crawlCall()]);

        const row = screen.getByRole('listitem');
        const chip = within(row).getByText(/robots/);
        const count = within(chip).getByText('×1');

        expect(count).toBeInTheDocument();
        expect(count).toHaveTextContent('×1');
        expect(count.className).not.toMatch(/\bopacity-\d+/);
    });

    it('still renders a crawl call whose payloads are empty', () => {
        renderCollection([crawlCall({ args: '', result: '' })]);

        expect(screen.getByRole('listitem')).toBeInTheDocument();
        expect(screen.queryByText('No crawl has run yet')).not.toBeInTheDocument();
    });
});
