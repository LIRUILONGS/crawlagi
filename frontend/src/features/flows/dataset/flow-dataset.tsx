import { Database, Download, ListFilter, Search, X } from 'lucide-react';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import FlowData from '@/features/flows/collection/flow-data';
import { downloadTextFile } from '@/lib/report';
import { formatNumber } from '@/lib/utils/format';
import { useFlow } from '@/providers/flow-provider';

import type { DatasetField, DatasetResult, FlowRecord } from './dataset-model';

import { CrawlVolumeChart, ItemGroupChart, KeywordWeightChart, SkipReasonChart } from './dataset-charts';
import {
    buildChartData,
    collectRecords,
    formatRecordsCsv,
    formatRecordsJson,
    formatRecordValue,
    latestDataset,
    MAX_RECORD_COLUMNS,
    recordsColumns,
} from './dataset-model';

const datasetItemColumns = (fields: Array<DatasetField>, items: Array<FlowRecord>): Array<string> => {
    const fieldNames = fields.map((field) => field.name).filter((name) => name !== '');
    const known = new Set(fieldNames);
    const extra = recordsColumns(items, Number.POSITIVE_INFINITY).filter((column) => !known.has(column));

    return [...fieldNames, ...extra].slice(0, MAX_RECORD_COLUMNS);
};

const datasetFileName = (flowId: null | string, extension: 'csv' | 'json'): string =>
    `${flowId || 'flow'}-dataset.${extension}`;

const recordsFileName = (flowId: null | string): string => `${flowId || 'flow'}-records.json`;

const DatasetSummary = ({ dataset }: { dataset: DatasetResult }) => {
    const { t } = useTranslation();

    return (
        <div className="flex flex-col gap-2">
            {dataset.summary !== '' && <p className="text-sm">{dataset.summary}</p>}
            {dataset.message !== '' && dataset.message !== dataset.summary && (
                <p className="text-muted-foreground text-sm">{dataset.message}</p>
            )}
            {dataset.notes.length > 0 && (
                <ul
                    aria-label={t('flows.dataset.notesAria')}
                    className="text-muted-foreground list-disc pl-5 text-sm"
                >
                    {dataset.notes.map((note) => (
                        <li key={note}>{note}</li>
                    ))}
                </ul>
            )}
        </div>
    );
};

const FieldsTable = ({ fields }: { fields: Array<DatasetField> }) => {
    const { t } = useTranslation();

    return (
        <Table aria-label={t('flows.dataset.fieldsAria')}>
            <TableHeader>
                <TableRow>
                    <TableHead>{t('dashboard.table.name')}</TableHead>
                    <TableHead>{t('dashboard.table.type')}</TableHead>
                    <TableHead>{t('common.description')}</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {fields.map((field) => (
                    <TableRow key={field.name}>
                        <TableCell className="font-medium">{field.name || '—'}</TableCell>
                        <TableCell>{field.type || '—'}</TableCell>
                        <TableCell
                            className="max-w-[32rem] truncate"
                            title={field.description}
                        >
                            {field.description || '—'}
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
};

function FlowDataset() {
    const { t } = useTranslation();
    const { flowData, flowId } = useFlow();
    const [itemFilter, setItemFilter] = useState('');

    const toolCalls = useMemo(() => flowData?.toolCalls ?? [], [flowData?.toolCalls]);

    const dataset = useMemo(() => latestDataset(toolCalls), [toolCalls]);
    const records = useMemo(() => collectRecords(toolCalls), [toolCalls]);
    const chartData = useMemo(() => buildChartData(toolCalls, dataset), [dataset, toolCalls]);

    const items = useMemo(() => dataset?.items ?? [], [dataset]);
    const itemColumns = useMemo(() => datasetItemColumns(dataset?.fields ?? [], items), [dataset, items]);

    const visibleItems = useMemo(() => {
        const query = itemFilter.trim().toLowerCase();

        if (query === '') {
            return items;
        }

        return items.filter((item) =>
            itemColumns.some((column) => formatRecordValue(item[column]).toLowerCase().includes(query)),
        );
    }, [itemColumns, itemFilter, items]);

    const datasetJson = useMemo(() => formatRecordsJson(visibleItems), [visibleItems]);
    const datasetCsv = useMemo(() => formatRecordsCsv(itemColumns, visibleItems), [itemColumns, visibleItems]);
    const recordsJson = useMemo(() => formatRecordsJson(records), [records]);

    const downloadDataset = (extension: 'csv' | 'json') => {
        try {
            downloadTextFile(
                extension === 'json' ? datasetJson : datasetCsv,
                datasetFileName(flowId, extension),
                extension === 'json' ? 'application/json; charset=UTF-8' : 'text/csv; charset=UTF-8',
            );
        } catch {
            toast.error(t('flows.dataset.downloadDatasetFailed'));
        }
    };

    const downloadRecords = () => {
        try {
            downloadTextFile(recordsJson, recordsFileName(flowId), 'application/json; charset=UTF-8');
        } catch {
            toast.error(t('flows.data.downloadFailed'));
        }
    };

    const totals = chartData.totals;

    return (
        <div className="flex h-full flex-col gap-4">
            <div className="grid grid-cols-2 gap-3 md:grid-cols-4 xl:grid-cols-7">
                <StatTile
                    label={t('flows.dataset.crawls')}
                    value={formatNumber(totals.crawls)}
                />
                <StatTile
                    label={t('flows.collection.pagesFetched')}
                    value={formatNumber(totals.pagesFetched)}
                />
                <StatTile
                    label={t('flows.collection.pagesSkipped')}
                    value={formatNumber(totals.pagesSkipped)}
                />
                <StatTile
                    label={t('flows.dataset.keywords')}
                    value={formatNumber(totals.keywords)}
                />
                <StatTile
                    label={t('flows.dataset.records')}
                    value={formatNumber(totals.records)}
                />
                <StatTile
                    label={t('flows.dataset.datasetItems')}
                    value={formatNumber(totals.datasetItems)}
                />
                <StatTile
                    label={t('flows.dataset.sources')}
                    value={formatNumber(totals.sources)}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-2">
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">{t('flows.dataset.charts.crawlVolume')}</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <CrawlVolumeChart data={chartData.crawlVolume} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">{t('flows.dataset.charts.skipReasons')}</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <SkipReasonChart data={chartData.skipReasons} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">{t('flows.dataset.charts.keywordWeights')}</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <KeywordWeightChart data={chartData.keywordWeights} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">{t('flows.dataset.charts.itemGroups')}</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <ItemGroupChart data={chartData.itemGroups} />
                    </CardContent>
                </Card>
            </div>

            <section
                aria-label={t('flows.dataset.title')}
                className="flex flex-col gap-3"
            >
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="text-lg font-semibold">{t('flows.dataset.title')}</h2>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            disabled={!dataset || visibleItems.length === 0}
                            onClick={() => downloadDataset('json')}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            {t('flows.dataset.downloadJson')}
                        </Button>
                        <Button
                            disabled={!dataset || visibleItems.length === 0}
                            onClick={() => downloadDataset('csv')}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            {t('flows.dataset.downloadCsv')}
                        </Button>
                        <Button
                            disabled={records.length === 0}
                            onClick={downloadRecords}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            {t('flows.dataset.downloadRecords')}
                        </Button>
                    </div>
                </div>

                {dataset ? (
                    <>
                        <DatasetSummary dataset={dataset} />

                        {dataset.fields.length > 0 && <FieldsTable fields={dataset.fields} />}

                        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                            <InputGroup className="max-w-sm flex-1">
                                <InputGroupAddon>
                                    <Search />
                                </InputGroupAddon>
                                <InputGroupInput
                                    aria-label={t('flows.dataset.filterAria')}
                                    autoComplete="off"
                                    onChange={(event) => setItemFilter(event.target.value)}
                                    placeholder={t('flows.dataset.filterPlaceholder')}
                                    type="text"
                                    value={itemFilter}
                                />
                                {itemFilter && (
                                    <InputGroupAddon align="inline-end">
                                        <InputGroupButton
                                            aria-label={t('flows.dataset.clearFilterAria')}
                                            onClick={() => setItemFilter('')}
                                            size="icon-xs"
                                            type="button"
                                        >
                                            <X />
                                        </InputGroupButton>
                                    </InputGroupAddon>
                                )}
                            </InputGroup>
                            <p className="text-muted-foreground flex flex-wrap items-center gap-x-2 text-sm">
                                <span>{t('flows.dataset.itemCount', { count: items.length })}</span>
                                {itemFilter && (
                                    <>
                                        <span aria-hidden>·</span>
                                        <span>{t('flows.data.matchCount', { count: visibleItems.length })}</span>
                                    </>
                                )}
                            </p>
                        </div>

                        {items.length === 0 ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <Database />
                                    </EmptyMedia>
                                    <EmptyTitle>{t('flows.dataset.emptyTitle')}</EmptyTitle>
                                </EmptyHeader>
                            </Empty>
                        ) : visibleItems.length === 0 ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <ListFilter />
                                    </EmptyMedia>
                                    <EmptyTitle>{t('flows.dataset.noMatchTitle')}</EmptyTitle>
                                    <EmptyDescription>{t('flows.data.noMatchDescription')}</EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button
                                        onClick={() => setItemFilter('')}
                                        type="button"
                                        variant="outline"
                                    >
                                        <X />
                                        {t('flows.filter.clear')}
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        ) : (
                            <Table aria-label={t('flows.dataset.itemsAria')}>
                                <TableHeader>
                                    <TableRow>
                                        {itemColumns.map((column) => (
                                            <TableHead key={column}>{column}</TableHead>
                                        ))}
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {visibleItems.map((item, index) => (
                                        <TableRow key={`${index}-${formatRecordValue(item.source_url ?? item.id)}`}>
                                            {itemColumns.map((column) => {
                                                const value = formatRecordValue(item[column]);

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
                    </>
                ) : (
                    <>
                        <p
                            className="text-muted-foreground text-sm"
                            role="status"
                        >
                            {t('flows.dataset.notCurated')}
                        </p>
                        <FlowData />
                    </>
                )}
            </section>
        </div>
    );
}

function StatTile({ label, value }: { label: string; value: string }) {
    return (
        <Card className="gap-0 py-3">
            <CardContent className="flex flex-col gap-1 px-4">
                <span className="text-muted-foreground text-xs font-medium tracking-wide uppercase">{label}</span>
                <span className="text-2xl font-semibold tabular-nums">{value}</span>
            </CardContent>
        </Card>
    );
}

export default FlowDataset;
