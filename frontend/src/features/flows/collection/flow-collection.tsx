import { ChevronDown, Radar, SquareTerminal } from 'lucide-react';
import { useMemo, useState } from 'react';

import { Badge, type BadgeVariant } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import FlowTerminal from '@/features/flows/terminal/flow-terminal';
import { ToolCallStatus } from '@/graphql/types';
import { cn } from '@/lib/utils';
import { formatDate, formatDuration, formatNumber } from '@/lib/utils/format';
import { useFlow } from '@/providers/flow-provider';

import { type CrawlStat, crawlStats } from './keywords';

const STATUS_VARIANT: Record<ToolCallStatus, BadgeVariant> = {
    [ToolCallStatus.Failed]: 'red',
    [ToolCallStatus.Finished]: 'green',
    [ToolCallStatus.Received]: 'outline',
    [ToolCallStatus.Running]: 'blue',
};

const STATUS_LABEL: Record<ToolCallStatus, string> = {
    [ToolCallStatus.Failed]: 'Failed',
    [ToolCallStatus.Finished]: 'Finished',
    [ToolCallStatus.Received]: 'Received',
    [ToolCallStatus.Running]: 'Running',
};

const SKIP_REASON_VARIANT: Record<string, BadgeVariant> = {
    binary: 'blue',
    budget: 'yellow',
    'deny-path': 'pink',
    duplicate: 'purple',
    error: 'red',
    'off-host': 'orange',
    robots: 'red',
};

const formatWhen = (value: string): string => {
    const date = new Date(value);

    return Number.isNaN(date.getTime()) ? value || '—' : formatDate(date);
};

const statusVariant = (status: CrawlStat['status']): BadgeVariant => STATUS_VARIANT[status] ?? 'outline';

const statusLabel = (status: CrawlStat['status']): string => STATUS_LABEL[status] ?? status;

function CrawlRow({ stat }: { stat: CrawlStat }) {
    const skipReasons = Object.entries(stat.skipReasons);

    return (
        <Card className="gap-0 py-3">
            <CardHeader className="flex flex-col gap-2 px-4 pb-2">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="text-sm font-medium tabular-nums">{formatWhen(stat.at)}</span>
                    <Badge variant={statusVariant(stat.status)}>{statusLabel(stat.status)}</Badge>
                    {stat.truncated && <Badge variant="orange">truncated</Badge>}
                    {stat.clamped && <Badge variant="yellow">clamped</Badge>}
                    <span className="text-muted-foreground ml-auto text-xs tabular-nums">
                        {formatDuration(stat.durationSeconds)}
                    </span>
                </div>
                <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
                    <span>
                        <span className="font-semibold tabular-nums">{formatNumber(stat.fetched)}</span>
                        <span className="text-muted-foreground"> fetched</span>
                    </span>
                    <span>
                        <span className="font-semibold tabular-nums">{formatNumber(stat.skipped)}</span>
                        <span className="text-muted-foreground"> skipped</span>
                    </span>
                    <span className="text-muted-foreground">
                        Budget <span className="text-foreground font-medium tabular-nums">{stat.maxPages}</span> pages
                    </span>
                </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-2 px-4">
                {stat.seeds.length > 0 && (
                    <div className="flex flex-wrap gap-1">
                        {stat.seeds.map((seed) => (
                            <Badge
                                className="max-w-[22rem] truncate font-normal"
                                key={seed}
                                title={seed}
                                variant="secondary"
                            >
                                {seed}
                            </Badge>
                        ))}
                    </div>
                )}
                {skipReasons.length > 0 && (
                    <div className="flex flex-wrap gap-1">
                        {skipReasons.map(([reason, count]) => (
                            <Badge
                                className="font-normal"
                                key={reason}
                                variant={SKIP_REASON_VARIANT[reason] ?? 'outline'}
                            >
                                {reason}
                                <span className="text-secondary-foreground tabular-nums">×{count}</span>
                            </Badge>
                        ))}
                    </div>
                )}
            </CardContent>
        </Card>
    );
}

function FlowCollection() {
    const { flowData } = useFlow();
    const [isSandboxOpen, setIsSandboxOpen] = useState(false);

    const toolCalls = useMemo(() => flowData?.toolCalls ?? [], [flowData?.toolCalls]);

    const stats = useMemo(() => {
        try {
            return crawlStats(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const summary = useMemo(() => {
        return stats.reduce(
            (totals, stat) => ({
                clamped: totals.clamped + (stat.clamped ? 1 : 0),
                fetched: totals.fetched + stat.fetched,
                skipped: totals.skipped + stat.skipped,
                truncated: totals.truncated + (stat.truncated ? 1 : 0),
            }),
            { clamped: 0, fetched: 0, skipped: 0, truncated: 0 },
        );
    }, [stats]);

    return (
        <div className="flex h-full flex-col gap-4">
            <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                <StatTile
                    label="Crawl calls"
                    value={formatNumber(stats.length)}
                />
                <StatTile
                    label="Pages fetched"
                    value={formatNumber(summary.fetched)}
                />
                <StatTile
                    label="Pages skipped"
                    value={formatNumber(summary.skipped)}
                />
                <StatTile
                    label="Truncated / clamped"
                    value={`${formatNumber(summary.truncated)} / ${formatNumber(summary.clamped)}`}
                />
            </div>

            {stats.length > 0 ? (
                <ol
                    aria-label="Crawl timeline"
                    className="flex flex-col gap-3"
                >
                    {stats.map((stat) => (
                        <li key={stat.id}>
                            <CrawlRow stat={stat} />
                        </li>
                    ))}
                </ol>
            ) : (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <Radar />
                        </EmptyMedia>
                        <EmptyTitle>No crawl has run yet</EmptyTitle>
                        <EmptyDescription>
                            Crawl calls and the pages they fetched will appear here once the crawler starts collecting.
                        </EmptyDescription>
                    </EmptyHeader>
                </Empty>
            )}

            <Collapsible
                className="mt-auto"
                onOpenChange={setIsSandboxOpen}
                open={isSandboxOpen}
            >
                <CollapsibleTrigger asChild>
                    <Button
                        className="w-full justify-between"
                        type="button"
                        variant="outline"
                    >
                        <span className="flex items-center gap-2">
                            <SquareTerminal className="size-4" />
                            Sandbox output
                        </span>
                        <ChevronDown className={cn('size-4 transition-transform', isSandboxOpen && 'rotate-180')} />
                    </Button>
                </CollapsibleTrigger>
                <CollapsibleContent>
                    <div className="mt-2 h-96 rounded-md border">
                        <FlowTerminal />
                    </div>
                </CollapsibleContent>
            </Collapsible>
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

export default FlowCollection;
