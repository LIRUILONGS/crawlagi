import type { EChartsCoreOption, EChartsType } from 'echarts/core';

import { BarChart, PieChart } from 'echarts/charts';
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components';
import * as echarts from 'echarts/core';
import { SVGRenderer } from 'echarts/renderers';
import { useEffect, useMemo, useRef } from 'react';

import type { ChartSeries, CrawlVolumeSeries } from './dataset-model';

import { hasChartSeries } from './dataset-model';

echarts.use([BarChart, PieChart, GridComponent, TooltipComponent, LegendComponent, SVGRenderer]);

const COLOR_FETCHED = '#4e79a7';
const COLOR_SKIPPED = '#e15759';
const CHART_COLORS = [COLOR_FETCHED, '#f28e2b', '#59a14f', COLOR_SKIPPED, '#76b7b2', '#edc948', '#b07aa1', '#ff9da7'];
const AXIS_TEXT = '#6b7280';

interface DatasetChartProps {
    ariaLabel: string;
    empty: boolean;
    emptyNote?: string;
    height?: number;
    option: EChartsCoreOption;
    testId: string;
}

export function DatasetChart({
    ariaLabel,
    empty,
    emptyNote = 'No data yet',
    height = 240,
    option,
    testId,
}: DatasetChartProps) {
    const containerRef = useRef<HTMLDivElement>(null);
    const chartRef = useRef<EChartsType | null>(null);

    useEffect(() => {
        const element = containerRef.current;

        if (empty || !element) {
            return;
        }

        const chart = echarts.init(element, undefined, { renderer: 'svg' });

        chartRef.current = chart;

        const observer = new ResizeObserver(() => chart.resize());

        observer.observe(element);

        return () => {
            observer.disconnect();
            chart.dispose();
            chartRef.current = null;
        };
    }, [empty]);

    useEffect(() => {
        if (!empty) {
            chartRef.current?.setOption(option);
        }
    }, [empty, option]);

    return (
        <div
            aria-label={ariaLabel}
            className="relative w-full overflow-hidden"
            data-testid={testId}
            role="img"
            style={{ height }}
        >
            {empty ? (
                <p className="text-muted-foreground flex h-full items-center justify-center text-sm">{emptyNote}</p>
            ) : (
                <div
                    className="size-full"
                    ref={containerRef}
                />
            )}
        </div>
    );
}

const axisLabel = { color: AXIS_TEXT, fontSize: 12 };

const crawlVolumeOption = (data: CrawlVolumeSeries): EChartsCoreOption => ({
    color: [COLOR_FETCHED, COLOR_SKIPPED],
    grid: { bottom: 8, containLabel: true, left: 8, right: 16, top: 36 },
    legend: { data: ['Fetched', 'Skipped'], textStyle: { color: AXIS_TEXT }, top: 0 },
    series: [
        { barMaxWidth: 36, data: data.fetched, name: 'Fetched', stack: 'pages', type: 'bar' },
        { barMaxWidth: 36, data: data.skipped, name: 'Skipped', stack: 'pages', type: 'bar' },
    ],
    tooltip: { trigger: 'axis' },
    xAxis: {
        axisLabel: { ...axisLabel, interval: 0, rotate: data.categories.length > 6 ? 30 : 0 },
        data: data.categories,
        type: 'category',
    },
    yAxis: { axisLabel, minInterval: 1, nameTextStyle: axisLabel, type: 'value' },
});

const skipReasonsOption = (data: ChartSeries): EChartsCoreOption => ({
    color: [COLOR_SKIPPED],
    grid: { bottom: 8, containLabel: true, left: 8, right: 16, top: 24 },
    series: [{ barMaxWidth: 48, data: data.values, name: 'Skipped pages', type: 'bar' }],
    tooltip: { trigger: 'axis' },
    xAxis: {
        axisLabel: { ...axisLabel, interval: 0, rotate: data.names.length > 6 ? 30 : 0 },
        data: data.names,
        type: 'category',
    },
    yAxis: { axisLabel, minInterval: 1, nameTextStyle: axisLabel, type: 'value' },
});

const keywordWeightsOption = (data: ChartSeries): EChartsCoreOption => ({
    color: [COLOR_FETCHED],
    grid: { bottom: 8, containLabel: true, left: 8, right: 24, top: 8 },
    series: [{ barMaxWidth: 20, data: data.values, name: 'Weight', type: 'bar' }],
    tooltip: { axisPointer: { type: 'shadow' }, trigger: 'axis' },
    xAxis: { axisLabel, type: 'value' },
    yAxis: {
        axisLabel: { ...axisLabel, interval: 0, overflow: 'truncate', width: 140 },
        data: data.names,
        inverse: true,
        type: 'category',
    },
});

const itemGroupsOption = (data: ChartSeries): EChartsCoreOption => ({
    color: CHART_COLORS,
    legend: { bottom: 0, textStyle: { color: AXIS_TEXT }, type: 'scroll' },
    series: [
        {
            data: data.names.map((name, index) => ({ name, value: data.values[index] ?? 0 })),
            name: 'Items',
            radius: ['38%', '68%'],
            type: 'pie',
        },
    ],
    tooltip: { trigger: 'item' },
});

export function CrawlVolumeChart({ data }: { data: CrawlVolumeSeries }) {
    const option = useMemo(() => crawlVolumeOption(data), [data]);
    const empty = data.categories.length === 0 || (!hasChartSeries(data.fetched) && !hasChartSeries(data.skipped));

    return (
        <DatasetChart
            ariaLabel="Pages fetched and skipped per crawl"
            empty={empty}
            option={option}
            testId="dataset-chart-crawl-volume"
        />
    );
}

export function ItemGroupChart({ data }: { data: ChartSeries }) {
    const option = useMemo(() => itemGroupsOption(data), [data]);
    const empty = data.names.length === 0 || !hasChartSeries(data.values);

    return (
        <DatasetChart
            ariaLabel="Dataset items by group"
            empty={empty}
            option={option}
            testId="dataset-chart-item-groups"
        />
    );
}

export function KeywordWeightChart({ data }: { data: ChartSeries }) {
    const option = useMemo(() => keywordWeightsOption(data), [data]);
    const empty = data.names.length === 0 || !hasChartSeries(data.values);

    return (
        <DatasetChart
            ariaLabel="Top keyword weights"
            empty={empty}
            option={option}
            testId="dataset-chart-keyword-weights"
        />
    );
}

export function SkipReasonChart({ data }: { data: ChartSeries }) {
    const option = useMemo(() => skipReasonsOption(data), [data]);
    const empty = data.names.length === 0 || !hasChartSeries(data.values);

    return (
        <DatasetChart
            ariaLabel="Skipped pages by reason"
            empty={empty}
            option={option}
            testId="dataset-chart-skip-reasons"
        />
    );
}
