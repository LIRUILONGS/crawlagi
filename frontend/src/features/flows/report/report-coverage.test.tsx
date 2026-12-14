import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ToolCallStatus } from '@/graphql/types';

import ReportCoverage from './report-coverage';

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

describe('ReportCoverage', () => {
    it('groups two seeds on one host into a single row', () => {
        render(
            <ReportCoverage
                toolCalls={[
                    crawlCall('1', ['https://example.com/a'], {
                        fetched: 3,
                        pages: [{ skipped_reason: 'robots', url: 'https://example.com/private' }],
                        skipped: 1,
                    }),
                    crawlCall('2', ['https://example.com/b'], {
                        fetched: 4,
                        pages: [{ skipped_reason: 'duplicate' }, { skipped_reason: 'duplicate' }],
                        skipped: 2,
                    }),
                ]}
            />,
        );

        const row = screen.getByText('example.com').closest('tr');

        expect(row).not.toBeNull();
        expect(within(row as HTMLElement).getByText('2')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText('7')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText('3')).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText(/robots/)).toBeInTheDocument();
        expect(within(row as HTMLElement).getByText(/duplicate/)).toBeInTheDocument();
    });

    it('names a host whose every call was refused by robots', () => {
        render(
            <ReportCoverage
                toolCalls={[
                    crawlCall('1', ['https://blocked.example/'], {
                        fetched: 0,
                        pages: [{ skipped_reason: 'robots' }, { skipped_reason: 'robots' }],
                        skipped: 2,
                    }),
                ]}
            />,
        );

        expect(screen.getByText(/Entirely refused by robots/)).toHaveTextContent('blocked.example');
    });
});
