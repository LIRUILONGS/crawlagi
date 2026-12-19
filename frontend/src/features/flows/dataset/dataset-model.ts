import type { ToolCallLog } from '@/features/flows/collection/keywords';

import { aggregateKeywords, crawlStats } from '@/features/flows/collection/keywords';
import i18n from '@/lib/i18n';

export const MAX_RECORD_COLUMNS = 20;

export interface ChartSeries {
    names: Array<string>;
    values: Array<number>;
}

export interface CrawlVolumeSeries {
    categories: Array<string>;
    fetched: Array<number>;
    skipped: Array<number>;
}

export interface DatasetChartData {
    crawlVolume: CrawlVolumeSeries;
    itemGroups: ChartSeries;
    keywordWeights: ChartSeries;
    skipReasons: ChartSeries;
    totals: DatasetTotals;
}

export interface DatasetField {
    description: string;
    name: string;
    type: string;
}

export interface DatasetGroup {
    count: number;
    field: string;
    value: string;
}

export interface DatasetResult {
    fields: Array<DatasetField>;
    groups: Array<DatasetGroup>;
    items: Array<FlowRecord>;
    message: string;
    notes: Array<string>;
    stats: Record<string, unknown>;
    summary: string;
}

export interface DatasetTotals {
    crawls: number;
    datasetItems: number;
    keywords: number;
    pagesFetched: number;
    pagesSkipped: number;
    records: number;
    sources: number;
}

export type FlowRecord = Record<string, unknown>;

type ToolCallInput = Pick<ToolCallLog, 'args' | 'name'>;

const PRIORITY_COLUMNS = ['source_url', 'id'];
const CSV_CELL_NEEDS_QUOTES = /[",\n\r]/;

const isRecord = (value: unknown): value is FlowRecord =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

const asString = (value: unknown): string => (typeof value === 'string' ? value : '');

const asNumber = (value: unknown): number => (typeof value === 'number' && Number.isFinite(value) ? value : 0);

const asStringArray = (value: unknown): Array<string> =>
    Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : [];

const parseJsonObject = (value: string): null | Record<string, unknown> => {
    try {
        const parsed: unknown = JSON.parse(value);

        return isRecord(parsed) ? parsed : null;
    } catch {
        return null;
    }
};

const parseDatasetArgs = (args: string): DatasetResult | null => {
    const parsed = parseJsonObject(args);

    if (!parsed) {
        return null;
    }

    return {
        fields: Array.isArray(parsed.fields)
            ? parsed.fields.filter(isRecord).map((field) => ({
                  description: asString(field.description),
                  name: asString(field.name),
                  type: asString(field.type),
              }))
            : [],
        groups: Array.isArray(parsed.groups)
            ? parsed.groups.filter(isRecord).map((group) => ({
                  count: asNumber(group.count),
                  field: asString(group.field),
                  value: formatRecordValue(group.value),
              }))
            : [],
        items: Array.isArray(parsed.items) ? parsed.items.filter(isRecord) : [],
        message: asString(parsed.message),
        notes: asStringArray(parsed.notes),
        stats: isRecord(parsed.stats) ? parsed.stats : {},
        summary: asString(parsed.summary),
    };
};

export const latestDataset = (toolCalls: Array<ToolCallInput>): DatasetResult | null => {
    for (let index = toolCalls.length - 1; index >= 0; index -= 1) {
        const call = toolCalls[index];

        if (call?.name === 'dataset_result') {
            return parseDatasetArgs(call.args);
        }
    }

    return null;
};

const parseRecords = (args: string): Array<FlowRecord> => {
    const parsed = parseJsonObject(args);

    if (!parsed || !Array.isArray(parsed.records)) {
        return [];
    }

    return parsed.records.filter(isRecord);
};

export const collectRecords = (toolCalls: Array<ToolCallInput>): Array<FlowRecord> =>
    toolCalls.filter((call) => call.name === 'collect_result').flatMap((call) => parseRecords(call.args));

export const formatRecordValue = (value: unknown): string => {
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

const hasPositiveValue = (values: Array<number>): boolean =>
    values.some((value) => Number.isFinite(value) && value > 0);

const normalizeSource = (value: unknown): null | string => {
    const raw = asString(value).trim();

    if (raw === '') {
        return null;
    }

    try {
        return new URL(raw).hostname || raw;
    } catch {
        return raw;
    }
};

const itemGroupLabel = (item: FlowRecord): string => {
    const scope = item.out_of_scope;

    if (typeof scope === 'boolean') {
        return scope ? 'out_of_scope' : 'in_scope';
    }

    if (typeof scope === 'string' && scope.trim() !== '') {
        return scope.trim();
    }

    return normalizeSource(item.source_url) ?? normalizeSource(item.url) ?? 'unknown';
};

const groupItems = (items: Array<FlowRecord>): ChartSeries => {
    const counts = new Map<string, number>();

    for (const item of items) {
        const label = itemGroupLabel(item);

        counts.set(label, (counts.get(label) ?? 0) + 1);
    }

    const entries = [...counts.entries()].sort(([leftName, leftCount], [rightName, rightCount]) => {
        if (rightCount !== leftCount) {
            return rightCount - leftCount;
        }

        return leftName.localeCompare(rightName);
    });

    return {
        names: entries.map(([name]) => name),
        values: entries.map(([, count]) => count),
    };
};

const datasetGroups = (groups: Array<DatasetGroup>): ChartSeries => ({
    names: groups.map((group) => (group.field ? `${group.field}: ${group.value}` : group.value)),
    values: groups.map((group) => group.count),
});

const countSources = (records: Array<FlowRecord>, items: Array<FlowRecord>): number => {
    const sources = new Set<string>();

    for (const record of [...records, ...items]) {
        const source = normalizeSource(record.source_url) ?? normalizeSource(record.url);

        if (source) {
            sources.add(source);
        }
    }

    return sources.size;
};

export const buildChartData = (toolCalls: Array<ToolCallLog>, dataset: DatasetResult | null): DatasetChartData => {
    const crawls = crawlStats(toolCalls);
    const keywords = aggregateKeywords(toolCalls);
    const records = collectRecords(toolCalls);
    const datasetItems = dataset?.items ?? [];
    const groupedItems = datasetItems.length > 0 ? datasetItems : records;
    const skipReasons = new Map<string, number>();

    for (const crawl of crawls) {
        for (const [reason, count] of Object.entries(crawl.skipReasons)) {
            skipReasons.set(reason, (skipReasons.get(reason) ?? 0) + count);
        }
    }

    const reasonEntries = [...skipReasons.entries()].sort(([leftName, leftCount], [rightName, rightCount]) => {
        if (rightCount !== leftCount) {
            return rightCount - leftCount;
        }

        return leftName.localeCompare(rightName);
    });

    const itemGroups = dataset && dataset.groups.length > 0 ? datasetGroups(dataset.groups) : groupItems(groupedItems);
    const topKeywords = keywords.slice(0, 12);

    return {
        crawlVolume: {
            categories: crawls.map((_, index) => i18n.t('flows.dataset.charts.crawl', { number: index + 1 })),
            fetched: crawls.map((crawl) => crawl.fetched),
            skipped: crawls.map((crawl) => crawl.skipped),
        },
        itemGroups,
        keywordWeights: {
            names: topKeywords.map((keyword) => keyword.term),
            values: topKeywords.map((keyword) => keyword.weight),
        },
        skipReasons: {
            names: reasonEntries.map(([reason]) => reason),
            values: reasonEntries.map(([, count]) => count),
        },
        totals: {
            crawls: crawls.length,
            datasetItems: datasetItems.length,
            keywords: keywords.length,
            pagesFetched: crawls.reduce((total, crawl) => total + crawl.fetched, 0),
            pagesSkipped: crawls.reduce((total, crawl) => total + crawl.skipped, 0),
            records: records.length,
            sources: countSources(records, datasetItems),
        },
    };
};

export const hasChartSeries = (values: Array<number>): boolean => hasPositiveValue(values);
