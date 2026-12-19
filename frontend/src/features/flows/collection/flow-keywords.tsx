import { Copy, ListFilter, Search, Tags, X } from 'lucide-react';
import { useMemo, useState } from 'react';
import { Trans, useTranslation } from 'react-i18next';
import { Link } from 'react-router-dom';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { copyToClipboard } from '@/lib/clipboard';
import { routes } from '@/lib/routes';
import { formatNumber } from '@/lib/utils/format';
import { useFlow } from '@/providers/flow-provider';

import { aggregateKeywords, type KeywordRow, parseCollectArgs } from './keywords';

const CSV_HEADER = ['term', 'weight', 'sources', 'best_source', 'url'];

const csvCell = (value: string): string => (/[",\n\r]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value);

export const formatKeywordsCsv = (rows: Array<KeywordRow>): string => {
    const lines = rows.map((row) =>
        [row.term, String(row.weight), String(row.sources), row.bestSource, row.urls[0] ?? ''].map(csvCell).join(','),
    );

    return [CSV_HEADER.join(','), ...lines].join('\n');
};

const clampWeight = (weight: number): number => Math.max(0, Math.min(1, weight));

function FlowKeywords() {
    const { t } = useTranslation();
    const { flowData, flowId } = useFlow();
    const [filter, setFilter] = useState('');

    const toolCalls = useMemo(() => flowData?.toolCalls ?? [], [flowData?.toolCalls]);

    const rows = useMemo(() => {
        try {
            return aggregateKeywords(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const coverage = useMemo(() => {
        return toolCalls.reduce(
            (totals, call) => {
                if (call.name !== 'collect_result') {
                    return totals;
                }

                const payload = parseCollectArgs(call.args);

                if (!payload) {
                    return totals;
                }

                return {
                    collected: totals.collected + payload.pages_collected,
                    skipped: totals.skipped + payload.pages_skipped,
                };
            },
            { collected: 0, skipped: 0 },
        );
    }, [toolCalls]);

    const ranked = useMemo(() => rows.map((row, index) => ({ ...row, rank: index + 1 })), [rows]);

    const visibleRows = useMemo(() => {
        const query = filter.trim().toLowerCase();

        if (!query) {
            return ranked;
        }

        return ranked.filter(
            (row) =>
                row.term.toLowerCase().includes(query) ||
                row.bestSource.toLowerCase().includes(query) ||
                row.urls.some((url) => url.toLowerCase().includes(query)),
        );
    }, [ranked, filter]);

    const handleCopy = async () => {
        const copied = await copyToClipboard(formatKeywordsCsv(visibleRows));

        if (copied) {
            toast.success(t('flows.keywords.copySuccess', { count: visibleRows.length }));
        } else {
            toast.error(t('flows.keywords.copyFailed'));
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
                        aria-label={t('flows.keywords.filterAria')}
                        autoComplete="off"
                        onChange={(event) => setFilter(event.target.value)}
                        placeholder={t('flows.keywords.filterPlaceholder')}
                        type="text"
                        value={filter}
                    />
                    {filter && (
                        <InputGroupAddon align="inline-end">
                            <InputGroupButton
                                aria-label={t('flows.keywords.clearFilterAria')}
                                onClick={() => setFilter('')}
                                size="icon-xs"
                                type="button"
                            >
                                <X />
                            </InputGroupButton>
                        </InputGroupAddon>
                    )}
                </InputGroup>
                <Button
                    disabled={visibleRows.length === 0}
                    onClick={handleCopy}
                    type="button"
                    variant="outline"
                >
                    <Copy />
                    {t('flows.keywords.copyCsv')}
                </Button>
            </div>

            <p className="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                <span>
                    <Trans
                        components={{ amount: <span className="text-foreground font-medium tabular-nums" /> }}
                        i18nKey="flows.keywords.pagesCollected"
                        values={{ count: formatNumber(coverage.collected) }}
                    />
                </span>
                <span aria-hidden>·</span>
                <span>
                    <Trans
                        components={{ amount: <span className="text-foreground font-medium tabular-nums" /> }}
                        i18nKey="flows.keywords.skipped"
                        values={{ count: formatNumber(coverage.skipped) }}
                    />
                </span>
                {flowId && (
                    <>
                        <span aria-hidden>·</span>
                        <Link
                            className="text-foreground underline underline-offset-2 hover:no-underline"
                            to={routes.flowReport(flowId)}
                        >
                            {t('flows.keywords.viewReport')}
                        </Link>
                    </>
                )}
            </p>

            {rows.length === 0 ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <Tags />
                        </EmptyMedia>
                        <EmptyTitle>{t('flows.keywords.emptyTitle')}</EmptyTitle>
                    </EmptyHeader>
                </Empty>
            ) : visibleRows.length === 0 ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <ListFilter />
                        </EmptyMedia>
                        <EmptyTitle>{t('flows.keywords.noMatchTitle')}</EmptyTitle>
                        <EmptyDescription>{t('flows.keywords.noMatchDescription')}</EmptyDescription>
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
                <Table aria-label={t('flows.keywords.tableAria')}>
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
                        {visibleRows.map((row) => (
                            <TableRow key={`${row.rank}-${row.term}`}>
                                <TableCell className="text-muted-foreground text-right tabular-nums">
                                    {row.rank}
                                </TableCell>
                                <TableCell className="font-medium">{row.term}</TableCell>
                                <TableCell>
                                    <div className="flex items-center gap-2">
                                        <span className="w-10 text-right tabular-nums">{row.weight.toFixed(2)}</span>
                                        <div
                                            aria-hidden
                                            className="bg-muted h-1.5 w-20 overflow-hidden rounded-full"
                                        >
                                            <div
                                                className="bg-primary h-full rounded-full"
                                                style={{ width: `${clampWeight(row.weight) * 100}%` }}
                                            />
                                        </div>
                                    </div>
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
        </div>
    );
}

export default FlowKeywords;
