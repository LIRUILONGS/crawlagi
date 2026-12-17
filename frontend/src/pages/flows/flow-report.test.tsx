import { render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { StatusType } from '@/graphql/types';
import { generatePDFFromMarkdown } from '@/lib/report';

const queryResult = vi.hoisted(() => ({
    current: { data: undefined, error: undefined, loading: false } as Record<string, unknown>,
}));

const route = vi.hoisted(() => ({
    search: new URLSearchParams(),
}));

vi.mock('@apollo/client/react', () => ({
    skipToken: Symbol('skipToken'),
    useQuery: () => queryResult.current,
}));

vi.mock('react-router-dom', () => ({
    useParams: () => ({ flowId: '42' }),
    useSearchParams: () => [route.search],
}));

vi.mock('@/components/shared/markdown', () => ({
    default: ({ children }: { children: string }) => <div data-slot="probe-markdown">{children}</div>,
}));

vi.mock('@/lib/report', () => ({
    generateFileName: () => 'report',
    generatePDFFromMarkdown: vi.fn().mockResolvedValue(undefined),
    generateReport: (tasks: unknown[], flow: { title: string }) => `${flow.title}: ${tasks.length} tasks`,
}));

const { default: FlowReport } = await import('./flow-report');

const flow = {
    createdAt: '2026-12-12T10:00:00Z',
    id: '42',
    provider: { name: 'openai', type: 'openai' },
    status: StatusType.Finished,
    terminals: [],
    title: 'Recon',
    updatedAt: '2026-12-12T11:00:00Z',
    userId: 'u1',
};

beforeEach(() => {
    route.search = new URLSearchParams();
    vi.mocked(generatePDFFromMarkdown).mockClear();
});

describe('FlowReport load states', () => {
    it('describes the report as a collection report while it loads', () => {
        queryResult.current = { data: undefined, error: undefined, loading: true };

        render(<FlowReport />);

        expect(screen.getByText('Loading Campaign Report...')).toBeInTheDocument();
        expect(screen.getByText('Please wait while we prepare your collection report.')).toBeInTheDocument();
    });

    it('renders the structured report when a partial error arrives alongside a usable flow', async () => {
        queryResult.current = {
            data: {
                flow,
                screenshots: null,
                tasks: [{ id: '1', input: 'Operator input noise', result: '## Scope\n\nWritten by the reporter.' }],
                toolCallLogs: null,
            },
            error: new Error('failed to fetch tool logs'),
            loading: false,
        };

        render(<FlowReport />);

        expect(screen.queryByText('Failed to load flow data')).not.toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'Campaign report' })).toBeInTheDocument();
        expect(screen.getByText('Recon')).toBeInTheDocument();
        expect(screen.getByRole('heading', { name: 'Report' })).toBeInTheDocument();
        expect(await screen.findByTestId('probe-markdown')).toHaveTextContent('Written by the reporter.');
        expect(screen.queryByText(/Operator input noise/)).not.toBeInTheDocument();
        expect(screen.queryByText('Recon: 1 tasks')).not.toBeInTheDocument();
    });

    it('sends the full generated report to the PDF generator when a download is requested', async () => {
        route.search = new URLSearchParams('download=1');
        queryResult.current = {
            data: {
                flow,
                screenshots: null,
                tasks: [{ id: '1', input: 'Operator input', result: '## Scope\n\nWritten by the reporter.' }],
                toolCallLogs: [],
            },
            error: undefined,
            loading: false,
        };

        render(<FlowReport />);

        await waitFor(() => {
            expect(generatePDFFromMarkdown).toHaveBeenCalledWith('Recon: 1 tasks', 'report');
        });
    });

    it('shows the single explanatory state for a campaign with nothing at all', () => {
        queryResult.current = {
            data: { flow, screenshots: null, tasks: null, toolCallLogs: [] },
            error: undefined,
            loading: false,
        };

        render(<FlowReport />);

        expect(screen.getByText('Nothing to report yet')).toBeInTheDocument();
    });

    it('reports a failure when the flow itself is missing', () => {
        queryResult.current = { data: { flow: null, tasks: null }, error: new Error('boom'), loading: false };

        render(<FlowReport />);

        expect(screen.getByText('Failed to load flow data')).toBeInTheDocument();
    });
});
