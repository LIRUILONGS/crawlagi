import { useMemo } from 'react';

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
                Coverage (computed)
            </h2>
            {rows.length === 0 ? (
                <p className="text-muted-foreground text-sm">No crawl calls yet.</p>
            ) : (
                <Table aria-label="Host coverage">
                    <TableHeader>
                        <TableRow>
                            <TableHead>Host</TableHead>
                            <TableHead className="text-right">Crawl calls</TableHead>
                            <TableHead className="text-right">Fetched</TableHead>
                            <TableHead className="text-right">Skipped</TableHead>
                            <TableHead>Skip reasons</TableHead>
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
                    Entirely refused by robots:{' '}
                    <span className="text-foreground font-medium">{refused.join(', ')}</span>.
                </p>
            )}
        </section>
    );
}

export default ReportCoverage;
