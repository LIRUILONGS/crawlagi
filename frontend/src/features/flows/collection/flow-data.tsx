import { Copy, Database, Download, ListFilter, Search, X } from 'lucide-react';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import {
    collectRecords,
    formatRecordsCsv,
    formatRecordsJson,
    formatRecordValue,
    MAX_RECORD_COLUMNS,
    recordsColumns,
} from '@/features/flows/dataset/dataset-model';
import { copyToClipboard } from '@/lib/clipboard';
import { downloadTextFile } from '@/lib/report';
import { useFlow } from '@/providers/flow-provider';

export { collectRecords, formatRecordsCsv, formatRecordsJson, MAX_RECORD_COLUMNS, recordsColumns };
export type { FlowRecord } from '@/features/flows/dataset/dataset-model';

const recordsFileName = (flowId: null | string, extension: 'csv' | 'json'): string =>
    `${flowId || 'flow'}-records.${extension}`;

function FlowData() {
    const { t } = useTranslation();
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
            toast.success(t('flows.data.copySuccess', { count: visibleRecords.length }));
        } else {
            toast.error(t('flows.data.copyFailed'));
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
            toast.error(t('flows.data.downloadFailed'));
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
                        aria-label={t('flows.data.filterAria')}
                        autoComplete="off"
                        onChange={(event) => setFilter(event.target.value)}
                        placeholder={t('flows.data.filterPlaceholder')}
                        type="text"
                        value={filter}
                    />
                    {filter && (
                        <InputGroupAddon align="inline-end">
                            <InputGroupButton
                                aria-label={t('flows.data.clearFilterAria')}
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
                        {t('flows.data.copyJson')}
                    </Button>
                    <Button
                        disabled={visibleRecords.length === 0}
                        onClick={() => handleDownload(json, 'json')}
                        type="button"
                        variant="outline"
                    >
                        <Download />
                        {t('flows.data.downloadJson')}
                    </Button>
                    <Button
                        disabled={visibleRecords.length === 0}
                        onClick={() => handleDownload(csv, 'csv')}
                        type="button"
                        variant="outline"
                    >
                        <Download />
                        {t('flows.data.downloadCsv')}
                    </Button>
                </div>
            </div>

            <p className="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                <span>{t('flows.data.recordCount', { count: records.length })}</span>
                {filter && (
                    <>
                        <span aria-hidden>·</span>
                        <span>{t('flows.data.matchCount', { count: visibleRecords.length })}</span>
                    </>
                )}
                {totalColumns > columns.length && (
                    <>
                        <span aria-hidden>·</span>
                        <span>
                            {t('flows.data.columnLimit', {
                                shown: columns.length,
                                total: totalColumns,
                            })}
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
                        <EmptyTitle>{t('flows.data.emptyTitle')}</EmptyTitle>
                    </EmptyHeader>
                </Empty>
            ) : visibleRecords.length === 0 ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <ListFilter />
                        </EmptyMedia>
                        <EmptyTitle>{t('flows.data.noMatchTitle')}</EmptyTitle>
                        <EmptyDescription>{t('flows.data.noMatchDescription')}</EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                        <Button
                            onClick={() => setFilter('')}
                            type="button"
                            variant="outline"
                        >
                            <X />
                            {t('flows.filter.clear')}
                        </Button>
                    </EmptyContent>
                </Empty>
            ) : (
                <Table aria-label={t('flows.data.tableAria')}>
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
