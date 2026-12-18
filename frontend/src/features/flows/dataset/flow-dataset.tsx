import { Database, Download, ListFilter, Search, X } from 'lucide-react';
import { useMemo, useState } from 'react';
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

const DatasetSummary = ({ dataset }: { dataset: DatasetResult }) => (
    <div className="flex flex-col gap-2">
        {dataset.summary !== '' && <p className="text-sm">{dataset.summary}</p>}
        {dataset.message !== '' && dataset.message !== dataset.summary && (
            <p className="text-muted-foreground text-sm">{dataset.message}</p>
        )}
        {dataset.notes.length > 0 && (
            <ul
                aria-label="Dataset notes"
                className="text-muted-foreground list-disc pl-5 text-sm"
            >
                {dataset.notes.map((note) => (
                    <li key={note}>{note}</li>
                ))}
            </ul>
        )}
    </div>
);

const FieldsTable = ({ fields }: { fields: Array<DatasetField> }) => (
    <Table aria-label="Dataset fields">
        <TableHeader>
            <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Description</TableHead>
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

function FlowDataset() {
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
            toast.error('Could not download dataset');
        }
    };

    const downloadRecords = () => {
        try {
            downloadTextFile(recordsJson, recordsFileName(flowId), 'application/json; charset=UTF-8');
        } catch {
            toast.error('Could not download records');
        }
    };

    const totals = chartData.totals;

    return (
        <div className="flex h-full flex-col gap-4">
            <div className="grid grid-cols-2 gap-3 md:grid-cols-4 xl:grid-cols-7">
                <StatTile
                    label="Crawls"
                    value={formatNumber(totals.crawls)}
                />
                <StatTile
                    label="Pages fetched"
                    value={formatNumber(totals.pagesFetched)}
                />
                <StatTile
                    label="Pages skipped"
                    value={formatNumber(totals.pagesSkipped)}
                />
                <StatTile
                    label="Keywords"
                    value={formatNumber(totals.keywords)}
                />
                <StatTile
                    label="Records"
                    value={formatNumber(totals.records)}
                />
                <StatTile
                    label="Dataset items"
                    value={formatNumber(totals.datasetItems)}
                />
                <StatTile
                    label="Sources"
                    value={formatNumber(totals.sources)}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-2">
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">Crawl volume</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <CrawlVolumeChart data={chartData.crawlVolume} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">Skip reasons</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <SkipReasonChart data={chartData.skipReasons} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">Keyword weights</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <KeywordWeightChart data={chartData.keywordWeights} />
                    </CardContent>
                </Card>
                <Card className="gap-0 py-4">
                    <CardHeader className="px-4 pb-2">
                        <CardTitle className="text-sm">Item groups</CardTitle>
                    </CardHeader>
                    <CardContent className="px-4">
                        <ItemGroupChart data={chartData.itemGroups} />
                    </CardContent>
                </Card>
            </div>

            <section
                aria-label="Dataset"
                className="flex flex-col gap-3"
            >
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="text-lg font-semibold">Dataset</h2>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            disabled={!dataset || visibleItems.length === 0}
                            onClick={() => downloadDataset('json')}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            Download dataset JSON
                        </Button>
                        <Button
                            disabled={!dataset || visibleItems.length === 0}
                            onClick={() => downloadDataset('csv')}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            Download dataset CSV
                        </Button>
                        <Button
                            disabled={records.length === 0}
                            onClick={downloadRecords}
                            type="button"
                            variant="outline"
                        >
                            <Download />
                            Download raw records JSON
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
                                    aria-label="Filter dataset items"
                                    autoComplete="off"
                                    onChange={(event) => setItemFilter(event.target.value)}
                                    placeholder="Filter items..."
                                    type="text"
                                    value={itemFilter}
                                />
                                {itemFilter && (
                                    <InputGroupAddon align="inline-end">
                                        <InputGroupButton
                                            aria-label="Clear item filter"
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
                                <span>{items.length} items</span>
                                {itemFilter && (
                                    <>
                                        <span aria-hidden>·</span>
                                        <span>{visibleItems.length} match the filter</span>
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
                                    <EmptyTitle>The curated dataset has no items yet</EmptyTitle>
                                </EmptyHeader>
                            </Empty>
                        ) : visibleItems.length === 0 ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <ListFilter />
                                    </EmptyMedia>
                                    <EmptyTitle>No items match this filter</EmptyTitle>
                                    <EmptyDescription>Try a different value from the table.</EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button
                                        onClick={() => setItemFilter('')}
                                        type="button"
                                        variant="outline"
                                    >
                                        <X />
                                        Clear filter
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        ) : (
                            <Table aria-label="Dataset items">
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
                            数据集尚未规约 — 任务结束后由数据集规约员生成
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
