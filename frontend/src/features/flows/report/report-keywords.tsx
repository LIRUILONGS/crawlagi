import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';

import type { ToolCallLogFragmentFragment } from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { aggregateKeywords, type KeywordRow } from '@/features/flows/collection/keywords';

interface ReportKeywordsProps {
    toolCalls: Array<ToolCallLogFragmentFragment>;
}

const clampWeight = (weight: number): number => Math.max(0, Math.min(1, weight));

function ReportKeywords({ toolCalls }: ReportKeywordsProps) {
    const { t } = useTranslation();
    const rows = useMemo<Array<KeywordRow>>(() => {
        try {
            return aggregateKeywords(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    return (
        <section aria-labelledby="report-keywords-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-keywords-heading"
            >
                {t('flows.report.sections.keywords')}
            </h2>
            {rows.length === 0 ? (
                <p className="text-muted-foreground text-sm">{t('flows.report.keywordsEmpty')}</p>
            ) : (
                <Table aria-label={t('flows.report.rankedKeywordsAria')}>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-12 text-right">#</TableHead>
                            <TableHead>{t('flows.keywords.term')}</TableHead>
                            <TableHead className="w-44">{t('flows.keywords.weight')}</TableHead>
                            <TableHead className="w-24 text-right">{t('flows.keywords.sources')}</TableHead>
                            <TableHead>{t('flows.keywords.strongestPlacement')}</TableHead>
                            <TableHead>{t('flows.keywords.supportingUrl')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.map((row, index) => (
                            <TableRow key={`${row.term}-${index}`}>
                                <TableCell className="text-muted-foreground text-right tabular-nums">
                                    {index + 1}
                                </TableCell>
                                <TableCell>
                                    <span className="font-medium">{row.term}</span>
                                    {row.sources <= 1 && (
                                        <Badge
                                            className="ml-2 font-normal"
                                            variant="outline"
                                        >
                                            {t('flows.report.weak')}
                                        </Badge>
                                    )}
                                </TableCell>
                                <TableCell>
                                    <WeightBar weight={row.weight} />
                                </TableCell>
                                <TableCell className="text-right tabular-nums">{row.sources}</TableCell>
                                <TableCell className="text-muted-foreground">{row.bestSource || '—'}</TableCell>
                                <TableCell className="max-w-[20rem] truncate">
                                    {row.urls[0] ? (
                                        <a
                                            className="underline-offset-2 hover:underline"
                                            href={row.urls[0]}
                                            rel="noreferrer"
                                            target="_blank"
                                            title={row.urls[0]}
                                        >
                                            {row.urls[0]}
                                        </a>
                                    ) : (
                                        '—'
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </section>
    );
}

function WeightBar({ weight }: { weight: number }) {
    return (
        <div className="flex items-center gap-2">
            <span className="w-10 text-right tabular-nums">{weight.toFixed(2)}</span>
            <div
                aria-hidden
                className="bg-muted h-1.5 w-20 overflow-hidden rounded-full"
            >
                <div
                    className="bg-primary h-full rounded-full"
                    style={{ width: `${clampWeight(weight) * 100}%` }}
                />
            </div>
        </div>
    );
}

export default ReportKeywords;
