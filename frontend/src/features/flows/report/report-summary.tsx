import { type ReactNode, useMemo } from 'react';

import type { StatusType, ToolCallLogFragmentFragment } from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { aggregateKeywords, crawlStats } from '@/features/flows/collection/keywords';
import { formatNumber } from '@/lib/utils/format';

import { targetHosts } from './report-data';
import { STATUS_LABEL, STATUS_VARIANT } from './report-status';

interface ReportSummaryProps {
    status: StatusType;
    toolCalls: Array<ToolCallLogFragmentFragment>;
}

function ReportSummary({ status, toolCalls }: ReportSummaryProps) {
    const stats = useMemo(() => {
        try {
            return crawlStats(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const keywordCount = useMemo(() => {
        try {
            return aggregateKeywords(toolCalls).length;
        } catch {
            return 0;
        }
    }, [toolCalls]);

    const totals = stats.reduce(
        (accumulator, stat) => ({
            fetched: accumulator.fetched + stat.fetched,
            skipped: accumulator.skipped + stat.skipped,
        }),
        { fetched: 0, skipped: 0 },
    );

    const targets = targetHosts(stats).length;

    return (
        <section aria-labelledby="report-summary-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-summary-heading"
            >
                Summary
            </h2>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                <SummaryTile
                    label="Targets"
                    value={formatNumber(targets)}
                />
                <SummaryTile
                    label="Pages fetched"
                    value={formatNumber(totals.fetched)}
                />
                <SummaryTile
                    label="Pages skipped"
                    value={formatNumber(totals.skipped)}
                />
                <SummaryTile
                    label="Distinct keywords"
                    value={formatNumber(keywordCount)}
                />
                <SummaryTile
                    label="Crawl calls"
                    value={formatNumber(stats.length)}
                />
                <SummaryTile
                    label="Campaign status"
                    value={
                        <Badge variant={STATUS_VARIANT[status] ?? 'outline'}>{STATUS_LABEL[status] ?? status}</Badge>
                    }
                />
            </div>
        </section>
    );
}

function SummaryTile({ label, value }: { label: string; value: ReactNode }) {
    return (
        <Card
            className="gap-0 py-3"
            data-slot="summary-tile"
        >
            <CardContent className="flex flex-col gap-1 px-4">
                <span className="text-muted-foreground text-xs font-medium tracking-wide uppercase">{label}</span>
                <span className="text-2xl font-semibold tabular-nums">{value}</span>
            </CardContent>
        </Card>
    );
}

export default ReportSummary;
