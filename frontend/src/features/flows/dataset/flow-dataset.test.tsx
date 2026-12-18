import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const state = vi.hoisted(() => ({
    flowData: undefined as undefined | { toolCalls?: Array<unknown> },
    flowId: '7' as null | string,
}));

const mocks = vi.hoisted(() => {
    const chart = { dispose: vi.fn(), resize: vi.fn(), setOption: vi.fn() };

    return {
        chart,
        download: vi.fn(),
        init: vi.fn(() => chart),
    };
});

vi.mock('@/providers/flow-provider', () => ({
    useFlow: () => ({ flowData: state.flowData, flowId: state.flowId }),
}));

vi.mock('@/lib/report', () => ({
    downloadTextFile: mocks.download,
}));

vi.mock('echarts/core', () => ({
    init: mocks.init,
    use: vi.fn(),
}));

vi.mock('echarts/charts', () => ({ BarChart: {}, PieChart: {} }));
vi.mock('echarts/components', () => ({ GridComponent: {}, LegendComponent: {}, TooltipComponent: {} }));
vi.mock('echarts/renderers', () => ({ SVGRenderer: {} }));

import FlowDataset from './flow-dataset';

const collectCall = (args: unknown) => ({
    args: typeof args === 'string' ? args : JSON.stringify(args),
    id: 'collect-1',
    name: 'collect_result',
});

const datasetCall = (args: unknown) => ({
    args: typeof args === 'string' ? args : JSON.stringify(args),
    id: 'dataset-1',
    name: 'dataset_result',
});

const crawlCall = () => ({
    args: JSON.stringify({ max_pages: 10, seed_urls: ['https://a.example/docs'] }),
    createdAt: '2026-01-15T11:30:00Z',
    durationSeconds: 1,
    id: 'crawl-1',
    name: 'crawl',
    result: JSON.stringify({
        fetched: 2,
        pages: [{ url: 'https://a.example/docs' }, { skipped_reason: 'robots', url: 'https://a.example/x' }],
        skipped: 1,
    }),
    status: 'finished',
});

const records = [
    { source_url: 'https://a.example/docs', title: 'Alpha' },
    { source_url: 'https://b.example/docs', title: 'Beta' },
];

const datasetArgs = {
    fields: [
        { description: 'Item title', name: 'title', type: 'string' },
        { description: 'Where it came from', name: 'source_url', type: 'string' },
        { description: 'Whether the item is out of scope', name: 'out_of_scope', type: 'boolean' },
    ],
    groups: [
        { count: 1, field: 'out_of_scope', value: 'false' },
        { count: 1, field: 'out_of_scope', value: 'true' },
    ],
    items: [
        { out_of_scope: false, source_url: 'https://a.example/1', title: 'Alpha' },
        { out_of_scope: true, source_url: 'https://b.example/2', title: 'Beta' },
    ],
    message: 'The curator finished the run.',
    notes: ['Beta is out of scope.'],
    stats: { records: 2 },
    summary: 'Two curated items',
};

const renderDataset = (toolCalls?: Array<unknown>, flowId: null | string = '7') => {
    state.flowData = toolCalls === undefined ? undefined : { toolCalls };
    state.flowId = flowId;

    return render(<FlowDataset />);
};

describe('FlowDataset', () => {
    beforeEach(() => {
        mocks.download.mockClear();
        mocks.init.mockClear();
        mocks.chart.dispose.mockClear();
        mocks.chart.resize.mockClear();
        mocks.chart.setOption.mockClear();
    });

    it('shows the curator notice, four empty charts and the empty records table', () => {
        renderDataset(undefined);

        expect(screen.getByText('数据集尚未规约 — 任务结束后由数据集规约员生成')).toBeInTheDocument();
        expect(
            screen.getByText('No structured records yet — the crawler has not returned a records payload.'),
        ).toBeInTheDocument();
        expect(screen.getAllByRole('img')).toHaveLength(4);
        expect(screen.getByRole('img', { name: 'Pages fetched and skipped per crawl' })).toBeInTheDocument();
        expect(screen.getAllByText('No data yet')).toHaveLength(4);
        expect(screen.getByRole('button', { name: 'Download dataset JSON' })).toBeDisabled();
        expect(screen.getByRole('button', { name: 'Download dataset CSV' })).toBeDisabled();
        expect(screen.getByRole('button', { name: 'Download raw records JSON' })).toBeDisabled();
        expect(mocks.init).not.toHaveBeenCalled();
    });

    it('renders the curated summary, fields and items', () => {
        renderDataset([crawlCall(), collectCall({ keywords: ['alpha'], records }), datasetCall(datasetArgs)]);

        expect(screen.getByText('Two curated items')).toBeInTheDocument();
        expect(screen.getByText('The curator finished the run.')).toBeInTheDocument();
        expect(screen.getByText('Beta is out of scope.')).toBeInTheDocument();
        expect(screen.getByRole('table', { name: 'Dataset fields' })).toHaveTextContent('Item title');
        expect(screen.getByRole('table', { name: 'Dataset items' })).toHaveTextContent('Alpha');
        expect(screen.getByRole('table', { name: 'Dataset items' })).toHaveTextContent('Beta');
        expect(screen.queryByText('数据集尚未规约 — 任务结束后由数据集规约员生成')).not.toBeInTheDocument();
        expect(mocks.init).toHaveBeenCalledWith(expect.any(HTMLElement), undefined, { renderer: 'svg' });
        expect(mocks.chart.setOption).toHaveBeenCalled();
    });

    it('falls back to the raw collect_result records and downloads them as JSON', async () => {
        const user = userEvent.setup({ delay: null });

        renderDataset([collectCall({ records })]);

        expect(screen.getByText('数据集尚未规约 — 任务结束后由数据集规约员生成')).toBeInTheDocument();
        expect(screen.getByRole('table', { name: 'Structured records' })).toHaveTextContent('Alpha');
        expect(screen.getByRole('button', { name: 'Download dataset JSON' })).toBeDisabled();

        await user.click(screen.getByRole('button', { name: 'Download raw records JSON' }));

        expect(mocks.download).toHaveBeenCalledWith(
            JSON.stringify(records, null, 2),
            '7-records.json',
            'application/json; charset=UTF-8',
        );
    });

    it('filters the items table and downloads only the visible items', async () => {
        const user = userEvent.setup({ delay: null });

        renderDataset([collectCall({ records }), datasetCall(datasetArgs)]);

        await user.type(screen.getByLabelText('Filter dataset items'), 'beta');

        expect(screen.getByText('Beta')).toBeInTheDocument();
        expect(screen.queryByText('Alpha')).not.toBeInTheDocument();
        expect(screen.getByText('1 match the filter')).toBeInTheDocument();

        await user.click(screen.getByRole('button', { name: 'Download dataset JSON' }));

        expect(mocks.download).toHaveBeenLastCalledWith(
            JSON.stringify([{ out_of_scope: true, source_url: 'https://b.example/2', title: 'Beta' }], null, 2),
            '7-dataset.json',
            'application/json; charset=UTF-8',
        );

        await user.click(screen.getByRole('button', { name: 'Download dataset CSV' }));

        expect(mocks.download).toHaveBeenLastCalledWith(
            'title,source_url,out_of_scope\nBeta,https://b.example/2,true',
            '7-dataset.csv',
            'text/csv; charset=UTF-8',
        );
    });

    it('falls back to the generic file stem when the flow id is absent', async () => {
        const user = userEvent.setup({ delay: null });

        renderDataset([collectCall({ records }), datasetCall(datasetArgs)], null);

        await user.click(screen.getByRole('button', { name: 'Download dataset JSON' }));

        expect(mocks.download).toHaveBeenLastCalledWith(
            JSON.stringify(datasetArgs.items, null, 2),
            'flow-dataset.json',
            'application/json; charset=UTF-8',
        );
    });
});
