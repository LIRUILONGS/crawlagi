import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ToolCallStatus } from '@/graphql/types';

import ReportKeywords from './report-keywords';

const collectCall = (id: string, payload: Record<string, unknown>) => ({
    args: JSON.stringify(payload),
    callId: `call-${id}`,
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 1,
    flowId: '1',
    id,
    name: 'collect_result',
    result: '',
    status: ToolCallStatus.Finished,
    subtaskId: null,
    taskId: null,
    updatedAt: '2026-12-12T10:00:00Z',
});

describe('ReportKeywords', () => {
    it('ranks two rows and marks the single-source term as weak', () => {
        render(
            <ReportKeywords
                toolCalls={[
                    collectCall('1', {
                        hot_signals: [{ source: 'title', term: 'strong', weight: 0.9 }],
                        keywords: ['strong', 'weak'],
                        pages_collected: 2,
                        url: 'https://a.example/1',
                    }),
                    collectCall('2', {
                        hot_signals: [{ source: 'body', term: 'strong', weight: 0.7 }],
                        keywords: ['strong'],
                        pages_collected: 1,
                        url: 'https://b.example/2',
                    }),
                ]}
            />,
        );

        const strong = screen.getByText('strong').closest('tr');
        const weak = screen.getByText('weak').closest('tr');

        expect(strong).not.toBeNull();
        expect(weak).not.toBeNull();
        expect(within(strong as HTMLElement).queryByText('Weak')).not.toBeInTheDocument();
        expect(within(weak as HTMLElement).getByText('Weak')).toBeInTheDocument();
        expect(within(strong as HTMLElement).getByText('0.90')).toBeInTheDocument();
        expect(within(strong as HTMLElement).getByText('2')).toBeInTheDocument();
    });
});
