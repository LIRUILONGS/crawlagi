import { useMemo } from 'react';
import { Trans, useTranslation } from 'react-i18next';

import type { ToolCallLogFragmentFragment } from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { crawlStats } from '@/features/flows/collection/keywords';
import { formatNumber } from '@/lib/utils/format';

import { hostCoverageRows } from './report-data';

interface ReportCoverageProps {
    toolCalls: Array<ToolCallLogFragmentFragment>;
}

function ReportCoverage({ toolCalls }: ReportCoverageProps) {
    const { t } = useTranslation();
    const rows = useMemo(() => {
        try {
            return hostCoverageRows(crawlStats(toolCalls));
        } catch {
            return [];
        }
    }, [toolCalls]);

    const refused = rows.filter((row) => row.entirelyRefused).map((row) => row.host);

    return (
        <section aria-labelledby="report-coverage-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-coverage-heading"
            >
                {t('flows.report.sections.coverage')}
            </h2>
            {rows.length === 0 ? (
                <p className="text-muted-foreground text-sm">{t('flows.report.coverageEmpty')}</p>
            ) : (
                <Table aria-label={t('flows.report.hostCoverageAria')}>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('flows.report.host')}</TableHead>
                            <TableHead className="text-right">{t('flows.collection.crawlCalls')}</TableHead>
                            <TableHead className="text-right">{t('flows.report.fetched')}</TableHead>
                            <TableHead className="text-right">{t('flows.report.skipped')}</TableHead>
                            <TableHead>{t('flows.report.skipReasons')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.map((row) => (
                            <TableRow key={row.host}>
                                <TableCell className="font-medium">{row.host}</TableCell>
                                <TableCell className="text-right tabular-nums">
                                    {formatNumber(row.crawlCalls)}
                                </TableCell>
                                <TableCell className="text-right tabular-nums">{formatNumber(row.fetched)}</TableCell>
                                <TableCell className="text-right tabular-nums">{formatNumber(row.skipped)}</TableCell>
                                <TableCell>
                                    {Object.keys(row.skipReasons).length === 0 ? (
                                        <span className="text-muted-foreground">—</span>
                                    ) : (
                                        <div className="flex flex-wrap gap-1">
                                            {Object.entries(row.skipReasons).map(([reason, count]) => (
                                                <Badge
                                                    className="font-normal"
                                                    key={reason}
                                                    variant="secondary"
                                                >
                                                    {reason}
                                                    <span className="text-secondary-foreground tabular-nums">
                                                        ×{count}
                                                    </span>
                                                </Badge>
                                            ))}
                                        </div>
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
            {refused.length > 0 && (
                <p className="text-muted-foreground mt-3 text-sm">
                    <Trans
                        components={{ list: <span className="text-foreground font-medium" /> }}
                        i18nKey="flows.report.refusedRobots"
                        values={{ hosts: refused.join(', ') }}
                    />
                </p>
            )}
        </section>
    );
}

export default ReportCoverage;
