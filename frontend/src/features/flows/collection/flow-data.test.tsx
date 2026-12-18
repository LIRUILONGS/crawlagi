import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

const state = vi.hoisted(() => ({
    flowData: undefined as undefined | { toolCalls?: Array<unknown> },
    flowId: '1' as null | string,
}));

vi.mock('@/providers/flow-provider', () => ({
    useFlow: () => ({ flowData: state.flowData, flowId: state.flowId }),
}));

import FlowData, { formatRecordsCsv, MAX_RECORD_COLUMNS, recordsColumns } from './flow-data';

const collectCall = (args: unknown, id: string) => ({
    args: typeof args === 'string' ? args : JSON.stringify(args),
    id,
    name: 'collect_result',
});

const renderData = (toolCalls?: Array<unknown>, flowId: null | string = '1') => {
    state.flowData = toolCalls === undefined ? undefined : { toolCalls };
    state.flowId = flowId;

    return render(<FlowData />);
};

const headerTexts = () => screen.getAllByRole('columnheader').map((header) => header.textContent);

describe('FlowData', () => {
    it('states the empty result when no collect_result carried records', () => {
        renderData(undefined);

        expect(
            screen.getByText('No structured records yet — the crawler has not returned a records payload.'),
        ).toBeInTheDocument();
        expect(screen.getByText('0 records')).toBeInTheDocument();
    });

    it('renders the union of keys from records with different fields', () => {
        renderData([
            collectCall(
                {
                    records: [
                        {
                            brand: 'Acme',
                            source_url: 'https://a.example/item',
                            title: 'Alpha',
                        },
                        {
                            image_url: 'https://b.example/img.png',
                            source_url: 'https://b.example/item',
                            title: 'Beta',
                        },
                    ],
                },
                '1',
            ),
        ]);

        expect(headerTexts()).toEqual(['source_url', 'brand', 'title', 'image_url']);
        expect(screen.getByText('2 records')).toBeInTheDocument();
        expect(screen.getByText('Acme')).toBeInTheDocument();
        expect(screen.getByText('https://b.example/img.png')).toBeInTheDocument();
    });

    it('narrows the table with a substring matched against every visible value', async () => {
        const user = userEvent.setup({ delay: null });

        renderData([
            collectCall(
                {
                    records: [
                        { source_url: 'https://a.example/item', title: 'Alpha' },
                        { source_url: 'https://b.example/item', title: 'Beta' },
                    ],
                },
                '1',
            ),
        ]);

        await user.type(screen.getByLabelText('Filter records'), 'beta');

        expect(screen.getByText('Beta')).toBeInTheDocument();
        expect(screen.queryByText('Alpha')).not.toBeInTheDocument();
        expect(screen.getByText('1 match the filter')).toBeInTheDocument();
    });

    it('formats the CSV with the column header and quotes values that contain commas or quotes', () => {
        const csv = formatRecordsCsv(
            ['source_url', 'title', 'note'],
            [
                {
                    note: 'say "hi"',
                    source_url: 'https://a.example/item',
                    title: 'a, b',
                },
            ],
        );

        expect(csv).toBe('source_url,title,note\nhttps://a.example/item,"a, b","say ""hi"""');
    });

    it('ignores invalid JSON, missing records and non-object entries', () => {
        renderData([
            collectCall('{not valid json', '1'),
            collectCall({ records: 'not an array' }, '2'),
            collectCall({ records: [null, 'text', 5, { source_url: 'https://ok.example', title: 'Kept' }] }, '3'),
            collectCall({ keywords: ['not a records payload'] }, '4'),
        ]);

        expect(screen.getByText('1 records')).toBeInTheDocument();
        expect(screen.getByText('Kept')).toBeInTheDocument();
        expect(screen.getAllByRole('row')).toHaveLength(2);
    });

    it('merges the records of two collect_result calls', () => {
        renderData([
            collectCall({ records: [{ source_url: 'https://a.example', title: 'A' }] }, '1'),
            collectCall({ records: [{ brand: 'B', source_url: 'https://b.example' }] }, '2'),
        ]);

        expect(screen.getByText('2 records')).toBeInTheDocument();
        expect(headerTexts()).toEqual(['source_url', 'title', 'brand']);
        expect(screen.getByText('A')).toBeInTheDocument();
        expect(screen.getByText('B')).toBeInTheDocument();
    });

    it('puts source_url and id first, keeps first-appearance order and caps the columns', () => {
        expect(recordsColumns([{ alpha: 3, id: 2, source_url: 'https://a.example', zeta: 1 }])).toEqual([
            'source_url',
            'id',
            'alpha',
            'zeta',
        ]);

        const wide = Object.fromEntries(
            Array.from({ length: MAX_RECORD_COLUMNS + 5 }, (_, index) => [`column_${index}`, index]),
        );

        expect(recordsColumns([wide])).toHaveLength(MAX_RECORD_COLUMNS);
    });
});
