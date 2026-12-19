import { type ReactNode, useMemo } from 'react';
import { useTranslation } from 'react-i18next';

import type { StatusType, ToolCallLogFragmentFragment } from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { aggregateKeywords, crawlStats } from '@/features/flows/collection/keywords';
import { formatNumber } from '@/lib/utils/format';

import { targetHosts } from './report-data';
import { STATUS_LABEL_KEY, STATUS_VARIANT } from './report-status';

interface ReportSummaryProps {
    status: StatusType;
    toolCalls: Array<ToolCallLogFragmentFragment>;
}

function ReportSummary({ status, toolCalls }: ReportSummaryProps) {
    const { t } = useTranslation();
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
                {t('flows.report.sections.summary')}
            </h2>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                <SummaryTile
                    label={t('flows.report.targets')}
                    value={formatNumber(targets)}
                />
                <SummaryTile
                    label={t('flows.collection.pagesFetched')}
                    value={formatNumber(totals.fetched)}
                />
                <SummaryTile
                    label={t('flows.collection.pagesSkipped')}
                    value={formatNumber(totals.skipped)}
                />
                <SummaryTile
                    label={t('flows.report.distinctKeywords')}
                    value={formatNumber(keywordCount)}
                />
                <SummaryTile
                    label={t('flows.collection.crawlCalls')}
                    value={formatNumber(stats.length)}
                />
                <SummaryTile
                    label={t('flows.report.campaignStatus')}
                    value={
                        <Badge variant={STATUS_VARIANT[status] ?? 'outline'}>
                            {t(STATUS_LABEL_KEY[status] ?? status)}
                        </Badge>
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
