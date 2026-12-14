import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { StatusType, ToolCallStatus } from '@/graphql/types';

import ReportSummary from './report-summary';

const crawlCall = (id: string, seeds: Array<string>, result: Record<string, unknown>) => ({
    args: JSON.stringify({ max_pages: 10, seed_urls: seeds }),
    callId: `call-${id}`,
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 2,
    flowId: '1',
    id,
    name: 'crawl',
    result: JSON.stringify(result),
    status: ToolCallStatus.Finished,
    subtaskId: null,
    taskId: null,
    updatedAt: '2026-12-12T10:00:00Z',
});

const tile = (label: string): HTMLElement => {
    const found = screen.getByText(label).closest('[data-slot="summary-tile"]');

    if (!found) {
        throw new Error(`no summary tile for ${label}`);
    }

    return found as HTMLElement;
};

describe('ReportSummary', () => {
    it('totals two crawl calls from two targets, counting a robots skip', () => {
        render(
            <ReportSummary
                status={StatusType.Finished}
                toolCalls={[
                    crawlCall('1', ['https://a.example/'], {
                        fetched: 3,
                        pages: [{ skipped_reason: 'robots', url: 'https://a.example/private' }],
                        skipped: 1,
                    }),
                    crawlCall('2', ['https://b.example/'], {
                        fetched: 2,
                        pages: [{ skipped_reason: 'duplicate' }, { skipped_reason: 'duplicate' }],
                        skipped: 2,
                    }),
                ]}
            />,
        );

        expect(within(tile('Targets')).getByText('2')).toBeInTheDocument();
        expect(within(tile('Pages fetched')).getByText('5')).toBeInTheDocument();
        expect(within(tile('Pages skipped')).getByText('3')).toBeInTheDocument();
        expect(within(tile('Distinct keywords')).getByText('0')).toBeInTheDocument();
        expect(within(tile('Crawl calls')).getByText('2')).toBeInTheDocument();
        expect(within(tile('Campaign status')).getByText('Finished')).toBeInTheDocument();
    });
});
