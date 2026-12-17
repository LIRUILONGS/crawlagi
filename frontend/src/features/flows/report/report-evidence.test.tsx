import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import type { ScreenshotFragmentFragment } from '@/graphql/types';

import { ToolCallStatus } from '@/graphql/types';

import ReportEvidence, { collectEvidencePayloads } from './report-evidence';

const collectCall = (id: string, payload: Record<string, unknown>) => ({
    args: JSON.stringify(payload),
    callId: `call-${id}`,
    createdAt: '2026-12-12T10:00:00Z',
    durationSeconds: 1,
    flowId: '43',
    id,
    name: 'collect_result',
    result: '',
    status: ToolCallStatus.Finished,
    subtaskId: null,
    taskId: null,
    updatedAt: '2026-12-12T10:00:00Z',
});

const screenshot = (id: string, name: string): ScreenshotFragmentFragment => ({
    createdAt: '2026-12-12T10:00:00Z',
    flowId: '43',
    id,
    name,
    subtaskId: null,
    taskId: null,
    url: `https://captured.example/${name}`,
});

const tiles = () => Array.from(document.querySelectorAll<HTMLElement>('[data-slot="evidence-tile"]'));

describe('ReportEvidence', () => {
    it('renders one tile per cited screenshot with its URL, title and backing term', () => {
        const toolCalls = [
            collectCall('1', {
                evidence: ['screenshots/flow-43/screenshot-1.png'],
                hot_signals: [{ source: 'title', term: 'alpha', weight: 0.9 }],
                keywords: ['alpha'],
                title: 'Alpha page',
                url: 'https://news.example/a',
            }),
            collectCall('2', {
                evidence: ['screenshots/flow-43/screenshot-2.png'],
                hot_signals: [{ source: 'lead', term: 'beta', weight: 0.8 }],
                keywords: ['beta'],
                title: 'Beta page',
                url: 'https://news.example/b',
            }),
        ];

        render(
            <ReportEvidence
                flowId="43"
                payloads={collectEvidencePayloads(toolCalls)}
                screenshots={[screenshot('11', 'screenshot-1.png'), screenshot('12', 'screenshot-2.png')]}
            />,
        );

        expect(tiles()).toHaveLength(2);
        expect(screen.getByText('https://news.example/a')).toBeInTheDocument();
        expect(screen.getByText('Alpha page')).toBeInTheDocument();
        expect(screen.getByText('alpha')).toBeInTheDocument();
        expect(screen.getByText('https://news.example/b')).toBeInTheDocument();
        expect(screen.getByText('Beta page')).toBeInTheDocument();
        expect(screen.getByText('beta')).toBeInTheDocument();
    });

    it('shows a cited path it cannot resolve as unresolved evidence', () => {
        const toolCalls = [
            collectCall('1', {
                evidence: ['/tmp/x.html'],
                hot_signals: [{ source: 'title', term: 'gamma', weight: 0.7 }],
                keywords: ['gamma'],
                title: 'Gamma page',
                url: 'https://news.example/gamma',
            }),
        ];

        render(
            <ReportEvidence
                flowId="43"
                payloads={collectEvidencePayloads(toolCalls)}
                screenshots={[]}
            />,
        );

        expect(screen.getByText(/unresolved evidence/i)).toBeInTheDocument();
        expect(screen.getByText('/tmp/x.html')).toBeInTheDocument();
        expect(tiles()).toHaveLength(0);
    });

    it('explains that nothing was cited when the campaign only captured screenshots', () => {
        render(
            <ReportEvidence
                flowId="43"
                payloads={[]}
                screenshots={[screenshot('11', 'screenshot-1.png'), screenshot('12', 'screenshot-2.png')]}
            />,
        );

        expect(
            screen.getByText(/no evidence was cited by the crawler; 2 screenshots were captured but not referenced/i),
        ).toBeInTheDocument();
        expect(tiles()).toHaveLength(0);
    });

    it('never renders a captured screenshot that the crawler did not cite', () => {
        const toolCalls = [
            collectCall('1', {
                evidence: ['screenshots/flow-43/screenshot-1.png'],
                hot_signals: [{ source: 'title', term: 'alpha', weight: 0.9 }],
                keywords: ['alpha'],
                title: 'Alpha page',
                url: 'https://news.example/a',
            }),
        ];

        render(
            <ReportEvidence
                flowId="43"
                payloads={collectEvidencePayloads(toolCalls)}
                screenshots={[screenshot('11', 'screenshot-1.png'), screenshot('99', 'uncited.png')]}
            />,
        );

        const rendered = tiles();

        expect(rendered).toHaveLength(1);
        expect(within(rendered[0] as HTMLElement).getByText('Alpha page')).toBeInTheDocument();
        expect(screen.queryByText('uncited.png')).not.toBeInTheDocument();
        expect(screen.queryByAltText('uncited.png')).not.toBeInTheDocument();
    });
});
