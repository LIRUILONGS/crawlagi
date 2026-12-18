import { Copy, Database, Download, ListFilter, Search, X } from 'lucide-react';
import { useMemo, useState } from 'react';
import { toast } from 'sonner';

import type { ToolCallLogFragmentFragment } from '@/graphql/types';

import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { copyToClipboard } from '@/lib/clipboard';
import { downloadTextFile } from '@/lib/report';
import { useFlow } from '@/providers/flow-provider';

export const MAX_RECORD_COLUMNS = 20;

export type FlowRecord = Record<string, unknown>;

type CollectToolCall = Pick<ToolCallLogFragmentFragment, 'args' | 'name'>;

const PRIORITY_COLUMNS = ['source_url', 'id'];
const CSV_CELL_NEEDS_QUOTES = /[",\n\r]/;

const isRecord = (value: unknown): value is FlowRecord =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

const parseRecords = (args: string): Array<FlowRecord> => {
    try {
        const parsed: unknown = JSON.parse(args);

        if (!isRecord(parsed) || !Array.isArray(parsed.records)) {
            return [];
        }

        return parsed.records.filter(isRecord);
    } catch {
        return [];
    }
};

export const collectRecords = (toolCalls: Array<CollectToolCall>): Array<FlowRecord> =>
    toolCalls.filter((call) => call.name === 'collect_result').flatMap((call) => parseRecords(call.args));

const formatRecordValue = (value: unknown): string => {
    if (value === null || value === undefined) {
        return '';
    }

    if (typeof value === 'string') {
        return value;
    }

    if (typeof value === 'number' || typeof value === 'boolean') {
        return String(value);
    }

    try {
        return JSON.stringify(value) ?? '';
    } catch {
        return '';
    }
};

const orderedColumnNames = (records: Array<FlowRecord>): Array<string> => {
    const keys = new Set<string>();

    for (const record of records) {
        for (const key of Object.keys(record)) {
            keys.add(key);
        }
    }

    const priority = PRIORITY_COLUMNS.filter((column) => keys.has(column));

    return [...priority, ...[...keys].filter((key) => !priority.includes(key))];
};

export const recordsColumns = (records: Array<FlowRecord>, limit: number = MAX_RECORD_COLUMNS): Array<string> =>
    orderedColumnNames(records).slice(0, limit);

const csvCell = (value: string): string =>
    CSV_CELL_NEEDS_QUOTES.test(value) ? `"${value.replace(/"/g, '""')}"` : value;

export const formatRecordsCsv = (columns: Array<string>, records: Array<FlowRecord>): string => {
    const header = columns.map(csvCell).join(',');
    const lines = records.map((record) =>
        columns.map((column) => csvCell(formatRecordValue(record[column]))).join(','),
    );

    return [header, ...lines].join('\n');
};

export const formatRecordsJson = (records: Array<FlowRecord>): string => JSON.stringify(records, null, 2);

const recordsFileName = (flowId: null | string, extension: 'csv' | 'json'): string =>
    `${flowId || 'flow'}-records.${extension}`;

function FlowData() {
    const { flowData, flowId } = useFlow();
    const [filter, setFilter] = useState('');

    const toolCalls = useMemo(() => flowData?.toolCalls ?? [], [flowData?.toolCalls]);

    const records = useMemo(() => {
        try {
            return collectRecords(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const columns = useMemo(() => recordsColumns(records), [records]);
    const totalColumns = useMemo(() => recordsColumns(records, Number.POSITIVE_INFINITY).length, [records]);

    const visibleRecords = useMemo(() => {
        const query = filter.trim().toLowerCase();

        if (!query) {
            return records;
        }

        return records.filter((record) =>
            columns.some((column) => formatRecordValue(record[column]).toLowerCase().includes(query)),
        );
    }, [columns, filter, records]);

    const json = useMemo(() => formatRecordsJson(visibleRecords), [visibleRecords]);
    const csv = useMemo(() => formatRecordsCsv(columns, visibleRecords), [columns, visibleRecords]);

    const handleCopy = async () => {
        const copied = await copyToClipboard(json);

        if (copied) {
            toast.success(`Copied ${visibleRecords.length} record${visibleRecords.length === 1 ? '' : 's'} as JSON`);
        } else {
            toast.error('Could not copy records to the clipboard');
        }
    };

    const handleDownload = (content: string, extension: 'csv' | 'json') => {
        try {
            downloadTextFile(
                content,
                recordsFileName(flowId, extension),
                extension === 'json' ? 'application/json; charset=UTF-8' : 'text/csv; charset=UTF-8',
            );
        } catch {
            toast.error('Could not download records');
        }
    };

    return (
        <div className="flex h-full flex-col gap-4">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                <InputGroup className="max-w-sm flex-1">
                    <InputGroupAddon>
                        <Search />
                    </InputGroupAddon>
                    <InputGroupInput
                        aria-label="Filter records"
                        autoComplete="off"
                        onChange={(event) => setFilter(event.target.value)}
                        placeholder="Filter records..."
                        type="text"
                        value={filter}
                    />
                    {filter && (
                        <InputGroupAddon align="inline-end">
                            <InputGroupButton
                                aria-label="Clear record filter"
                                onClick={() => setFilter('')}
                                size="icon-xs"
                                type="button"
                            >
                                <X />
                            </InputGroupButton>
                        </InputGroupAddon>
                    )}
                </InputGroup>
                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        disabled={visibleRecords.length === 0}
                        onClick={handleCopy}
                        type="button"
                        variant="outline"
                    >
                        <Copy />
                        Copy JSON
                    </Button>
                    <Button
                        disabled={visibleRecords.length === 0}
                        onClick={() => handleDownload(json, 'json')}
                        type="button"
                        variant="outline"
                    >
                        <Download />
                        Download JSON
                    </Button>
                    <Button
                        disabled={visibleRecords.length === 0}
                        onClick={() => handleDownload(csv, 'csv')}
                        type="button"
                        variant="outline"
                    >
                        <Download />
                        Download CSV
                    </Button>
                </div>
            </div>

            <p className="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                <span>{records.length} records</span>
                {filter && (
                    <>
                        <span aria-hidden>·</span>
                        <span>{visibleRecords.length} match the filter</span>
                    </>
                )}
                {totalColumns > columns.length && (
                    <>
                        <span aria-hidden>·</span>
                        <span>
                            showing the first {columns.length} of {totalColumns} columns
                        </span>
                    </>
                )}
            </p>

            {records.length === 0 ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <Database />
                        </EmptyMedia>
                        <EmptyTitle>
                            No structured records yet — the crawler has not returned a records payload.
                        </EmptyTitle>
                    </EmptyHeader>
                </Empty>
            ) : visibleRecords.length === 0 ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <ListFilter />
                        </EmptyMedia>
                        <EmptyTitle>No records match this filter</EmptyTitle>
                        <EmptyDescription>Try a different value from the table.</EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                        <Button
                            onClick={() => setFilter('')}
                            type="button"
                            variant="outline"
                        >
                            <X />
                            Clear filter
                        </Button>
                    </EmptyContent>
                </Empty>
            ) : (
                <Table aria-label="Structured records">
                    <TableHeader>
                        <TableRow>
                            {columns.map((column) => (
                                <TableHead key={column}>{column}</TableHead>
                            ))}
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {visibleRecords.map((record, index) => (
                            <TableRow key={`${index}-${formatRecordValue(record.source_url ?? record.id)}`}>
                                {columns.map((column) => {
                                    const value = formatRecordValue(record[column]);

                                    return (
                                        <TableCell
                                            className="max-w-[24rem] truncate"
                                            key={column}
                                            title={value}
                                        >
                                            {value || '—'}
                                        </TableCell>
                                    );
                                })}
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </div>
    );
}

export default FlowData;
