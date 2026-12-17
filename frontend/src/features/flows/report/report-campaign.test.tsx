import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import type { FlowFragmentFragment } from '@/graphql/types';

import { StatusType, ToolCallStatus } from '@/graphql/types';

vi.mock('@/components/shared/markdown', () => ({
    default: ({ children }: { children: string }) => <div data-slot="probe-markdown">{children}</div>,
}));

import CampaignReport from './report-campaign';

const flow = {
    createdAt: '2026-12-12T10:00:00Z',
    id: '1',
    provider: { name: 'openai', type: 'openai' },
    status: StatusType.Finished,
    terminals: [],
    title: 'Recon campaign',
    updatedAt: '2026-12-12T11:00:00Z',
    userId: 'u1',
} as unknown as FlowFragmentFragment;

const crawlCall = (id: string, seeds: Array<string>) => ({
    args: JSON.stringify({ max_pages: 10, seed_urls: seeds }),
    callId: `call-${id}`,
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 2,
    flowId: '1',
    id,
    name: 'crawl',
    result: JSON.stringify({ fetched: 2, pages: [], skipped: 0 }),
    status: ToolCallStatus.Finished,
    subtaskId: null,
    taskId: null,
    updatedAt: '2026-12-12T10:00:00Z',
});

const renderReport = (overrides: Partial<React.ComponentProps<typeof CampaignReport>> = {}) =>
    render(
        <CampaignReport
            flow={flow}
            reportContent={'## Heading\n\nRaw content'}
            screenshots={[]}
            tasks={[]}
            toolCalls={[]}
            {...overrides}
        />,
    );

describe('CampaignReport', () => {
    it('shows a single explanatory state when the campaign has nothing at all', () => {
        renderReport();

        expect(screen.getByText('Nothing to report yet')).toBeInTheDocument();
        expect(screen.queryByRole('heading', { name: 'Summary' })).not.toBeInTheDocument();
        expect(screen.queryByRole('heading', { name: 'Coverage' })).not.toBeInTheDocument();
    });

    it('keeps summary and coverage while keywords are still pending', () => {
        renderReport({ toolCalls: [crawlCall('1', ['https://example.com/'])] });

        expect(screen.queryByText('Nothing to report yet')).not.toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'Summary' })).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'Coverage (computed)' })).toBeInTheDocument();
        expect(screen.getByText('No keywords collected yet.')).toBeInTheDocument();
        expect(screen.getByText('No evidence was captured for this campaign.')).toBeInTheDocument();
    });

    it('shows the reporter narrative before the computed tables', () => {
        renderReport({ toolCalls: [crawlCall('1', ['https://example.com/'])] });

        const report = screen.getByRole('heading', { name: 'Report' });
        const coverage = screen.getByRole('heading', { name: 'Coverage (computed)' });
        const keywords = screen.getByRole('heading', { name: 'Keywords (computed)' });

        expect(report.compareDocumentPosition(coverage) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(coverage.compareDocumentPosition(keywords) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(screen.getByText(/Raw content/)).toBeInTheDocument();
    });
});
