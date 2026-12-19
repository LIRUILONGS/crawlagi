import { ChevronDown } from 'lucide-react';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';

import type { ScreenshotFragmentFragment, ToolCallLogFragmentFragment } from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { type CollectPayload, parseCollectArgs } from '@/features/flows/collection/keywords';
import { cn } from '@/lib/utils';
import { baseUrl } from '@/models/api';

/**
 * A `collect_result` payload reduced to what the evidence section needs. `evidence` holds the
 * workspace paths the crawler cited; `terms` are the hottest signals of the same payload.
 */
export interface CollectEvidencePayload {
    evidence: Array<string>;
    terms: Array<string>;
    title: string;
    url: string;
}

interface ReportEvidenceProps {
    flowId: string;
    payloads: Array<CollectEvidencePayload>;
    screenshots: Array<ScreenshotFragmentFragment> | null;
}

const IMAGE_PATH = /\.(png|jpe?g|gif|bmp|webp)$/i;
const FLOW_FILE_PREFIXES = ['uploads/', 'container/', 'resources/'];
const TOP_TERMS = 3;

const isRecord = (value: unknown): value is Record<string, unknown> =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

const asString = (value: unknown): string => (typeof value === 'string' ? value : '');

const asNumber = (value: unknown): number => (typeof value === 'number' && Number.isFinite(value) ? value : 0);

const parseJsonObject = (value: string): null | Record<string, unknown> => {
    try {
        const parsed: unknown = JSON.parse(value);

        return isRecord(parsed) ? parsed : null;
    } catch {
        return null;
    }
};

const rankTerms = (signals: Array<{ term: string; weight: number }>, keywords: Array<string>): Array<string> => {
    const ranked = [...signals].sort((left, right) =>
        right.weight !== left.weight ? right.weight - left.weight : left.term.localeCompare(right.term),
    );

    const terms: Array<string> = [];
    const seen = new Set<string>();

    const push = (term: string) => {
        const trimmed = term.trim();

        if (trimmed === '' || terms.length >= TOP_TERMS) {
            return;
        }

        const key = trimmed.toLowerCase();

        if (seen.has(key)) {
            return;
        }

        seen.add(key);
        terms.push(trimmed);
    };

    ranked.forEach((signal) => push(signal.term));
    keywords.forEach(push);

    return terms;
};

const topTerms = (payload: CollectPayload): Array<string> => rankTerms(payload.hot_signals, payload.keywords);

const signalledTerms = (raw: Record<string, unknown>): Array<string> => {
    const signals = Array.isArray(raw.hot_signals)
        ? raw.hot_signals
              .filter(isRecord)
              .map((signal) => ({ term: asString(signal.term), weight: asNumber(signal.weight) }))
        : [];
    const keywords = Array.isArray(raw.keywords)
        ? raw.keywords.filter((keyword): keyword is string => typeof keyword === 'string')
        : [];

    return rankTerms(signals, keywords);
};

/**
 * `parseCollectArgs` drops the payload's `evidence` paths, so they are read here from the same
 * args object. The keyword helper stays untouched; a payload that cites nothing yields no row.
 */
const parseEvidencePayload = (args: string): CollectEvidencePayload | null => {
    const raw = parseJsonObject(args);

    if (!raw) {
        return null;
    }

    const evidence = (Array.isArray(raw.evidence) ? raw.evidence : [])
        .filter((path): path is string => typeof path === 'string')
        .map((path) => path.trim())
        .filter((path) => path !== '');

    if (evidence.length === 0) {
        return null;
    }

    const parsed = parseCollectArgs(args);

    return {
        evidence,
        terms: parsed ? topTerms(parsed) : signalledTerms(raw),
        title: parsed ? parsed.title : asString(raw.title).trim(),
        url: parsed ? parsed.url : asString(raw.url).trim(),
    };
};

export const collectEvidencePayloads = (toolCalls: Array<ToolCallLogFragmentFragment>): Array<CollectEvidencePayload> =>
    toolCalls
        .filter((call) => call.name === 'collect_result')
        .map((call) => parseEvidencePayload(call.args))
        .filter((payload): payload is CollectEvidencePayload => payload !== null);

interface BaseEntry {
    path: string;
    terms: Array<string>;
    title: string;
    url: string;
}

type EvidenceEntry =
    | (BaseEntry & { href: string; kind: 'artefact' })
    | (BaseEntry & { href: string; kind: 'image'; screenshot: ScreenshotFragmentFragment })
    | (BaseEntry & { kind: 'unresolved' });

const screenshotSource = (screenshot: ScreenshotFragmentFragment): string =>
    `${baseUrl}/flows/${screenshot.flowId}/screenshots/${screenshot.id}/file`;

const basenameOf = (path: string): string => {
    const withoutFragment = path.split('#')[0] ?? '';
    const withoutQuery = withoutFragment.split('?')[0] ?? '';
    const segments = withoutQuery.split('/').filter((segment) => segment !== '');

    return segments.length > 0 ? (segments[segments.length - 1] ?? '') : '';
};

const stemOf = (name: string): string => name.replace(/\.[^./]+$/, '');

const findScreenshot = (
    screenshots: Array<ScreenshotFragmentFragment>,
    name: string,
): null | ScreenshotFragmentFragment => {
    if (name === '') {
        return null;
    }

    return (
        screenshots.find((screenshot) => screenshot.name === name) ??
        screenshots.find((screenshot) => screenshot.name.toLowerCase() === name.toLowerCase()) ??
        screenshots.find((screenshot) => stemOf(screenshot.name).toLowerCase() === stemOf(name).toLowerCase()) ??
        null
    );
};

const isFlowFilePath = (path: string): boolean => FLOW_FILE_PREFIXES.some((prefix) => path.startsWith(prefix));

const flowFileHref = (flowId: string, path: string): string =>
    `${baseUrl}/flows/${flowId}/files/download?path=${encodeURIComponent(path)}`;

const buildEntries = (
    payloads: Array<CollectEvidencePayload>,
    screenshots: Array<ScreenshotFragmentFragment>,
    flowId: string,
): Array<EvidenceEntry> => {
    const entries: Array<EvidenceEntry> = [];
    const index = new Map<string, EvidenceEntry>();

    const mergeTerms = (entry: EvidenceEntry, terms: Array<string>) => {
        for (const term of terms) {
            if (!entry.terms.some((held) => held.toLowerCase() === term.toLowerCase())) {
                entry.terms.push(term);
            }
        }
    };

    for (const payload of payloads) {
        for (const path of payload.evidence) {
            const held = index.get(path);

            if (held) {
                mergeTerms(held, payload.terms);
                held.url = held.url || payload.url;
                held.title = held.title || payload.title;

                continue;
            }

            const base: BaseEntry = { path, terms: [...payload.terms], title: payload.title, url: payload.url };
            let entry: EvidenceEntry;

            if (IMAGE_PATH.test(path)) {
                const screenshot = findScreenshot(screenshots, basenameOf(path));

                entry = screenshot
                    ? { ...base, href: screenshotSource(screenshot), kind: 'image', screenshot }
                    : { ...base, kind: 'unresolved' };
            } else if (flowId !== '' && isFlowFilePath(path)) {
                entry = { ...base, href: flowFileHref(flowId, path), kind: 'artefact' };
            } else {
                entry = { ...base, kind: 'unresolved' };
            }

            index.set(path, entry);
            entries.push(entry);
        }
    }

    return entries;
};

function CapturedScreenshots({ screenshots }: { screenshots: Array<ScreenshotFragmentFragment> }) {
    const { t } = useTranslation();
    const [isOpen, setIsOpen] = useState(false);

    return (
        <Collapsible
            className="mt-6"
            onOpenChange={setIsOpen}
            open={isOpen}
        >
            <CollapsibleTrigger asChild>
                <Button
                    aria-expanded={isOpen}
                    className="w-full justify-between"
                    type="button"
                    variant="outline"
                >
                    <span>{t('flows.report.allScreenshots')}</span>
                    <ChevronDown className={cn('size-4 transition-transform', isOpen && 'rotate-180')} />
                </Button>
            </CollapsibleTrigger>
            <CollapsibleContent>
                <Table
                    aria-label={t('flows.report.allScreenshots')}
                    className="mt-3"
                >
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('dashboard.table.name')}</TableHead>
                            <TableHead>{t('flows.report.pageUrl')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {screenshots.map((screenshot) => (
                            <TableRow key={screenshot.id}>
                                <TableCell className="font-medium">{screenshot.name}</TableCell>
                                <TableCell className="max-w-[24rem] truncate">
                                    {screenshot.url ? (
                                        <a
                                            className="underline-offset-2 hover:underline"
                                            href={screenshot.url}
                                            rel="noreferrer"
                                            target="_blank"
                                            title={screenshot.url}
                                        >
                                            {screenshot.url}
                                        </a>
                                    ) : (
                                        '—'
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </CollapsibleContent>
        </Collapsible>
    );
}

function EvidenceCaption({ entry }: { entry: BaseEntry }) {
    const { t } = useTranslation();

    return (
        <div className="mt-2 flex flex-col gap-1 text-sm">
            {entry.url !== '' && (
                <a
                    className="break-all underline underline-offset-2 hover:no-underline"
                    href={entry.url}
                    rel="noreferrer"
                    target="_blank"
                >
                    {entry.url}
                </a>
            )}
            {entry.title !== '' && <span className="font-medium">{entry.title}</span>}
            {entry.terms.length > 0 && (
                <span className="flex flex-wrap items-center gap-1">
                    <span className="text-muted-foreground">{t('flows.report.backs')}</span>
                    {entry.terms.map((term) => (
                        <Badge
                            className="font-normal"
                            key={term}
                            variant="secondary"
                        >
                            {term}
                        </Badge>
                    ))}
                </span>
            )}
        </div>
    );
}

function EvidenceTile({ entry }: { entry: Extract<EvidenceEntry, { kind: 'image' }> }) {
    return (
        <li>
            <figure
                className="bg-card text-card-foreground rounded-xl border p-3 shadow-sm"
                data-slot="evidence-tile"
            >
                <a
                    className="block overflow-hidden rounded-lg border"
                    href={entry.href}
                    rel="noreferrer"
                    target="_blank"
                >
                    <img
                        alt={entry.title || basenameOf(entry.path)}
                        className="aspect-video w-full object-cover object-top"
                        loading="lazy"
                        src={entry.href}
                    />
                </a>
                <EvidenceCaption entry={entry} />
            </figure>
        </li>
    );
}

function ReportEvidence({ flowId, payloads, screenshots }: ReportEvidenceProps) {
    const { t } = useTranslation();
    const captured = useMemo(() => screenshots ?? [], [screenshots]);
    const entries = useMemo(() => buildEntries(payloads, captured, flowId), [payloads, captured, flowId]);

    return (
        <section aria-labelledby="report-evidence-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-evidence-heading"
            >
                {t('flows.report.sections.evidence')}
            </h2>
            {entries.length > 0 ? (
                <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    {entries.map((entry) => {
                        if (entry.kind === 'image') {
                            return (
                                <EvidenceTile
                                    entry={entry}
                                    key={entry.path}
                                />
                            );
                        }

                        if (entry.kind === 'artefact') {
                            return (
                                <li key={entry.path}>
                                    <div
                                        className="bg-card text-card-foreground rounded-xl border p-3 shadow-sm"
                                        data-slot="evidence-artefact"
                                    >
                                        <a
                                            className="font-medium break-all underline underline-offset-2 hover:no-underline"
                                            href={entry.href}
                                            rel="noreferrer"
                                            target="_blank"
                                        >
                                            {basenameOf(entry.path)}
                                        </a>
                                        <EvidenceCaption entry={entry} />
                                    </div>
                                </li>
                            );
                        }

                        return (
                            <li key={entry.path}>
                                <div
                                    className="rounded-xl border border-dashed p-3 text-sm"
                                    data-slot="evidence-unresolved"
                                >
                                    <span className="font-medium">{t('flows.report.unresolvedEvidence')}</span>
                                    <code className="text-muted-foreground mt-1 block break-all">{entry.path}</code>
                                    <EvidenceCaption entry={entry} />
                                </div>
                            </li>
                        );
                    })}
                </ul>
            ) : captured.length > 0 ? (
                <p className="text-muted-foreground text-sm">
                    {t('flows.report.noEvidenceCited', { count: captured.length })}
                </p>
            ) : (
                <p className="text-muted-foreground text-sm">{t('flows.report.noEvidenceCaptured')}</p>
            )}
            {captured.length > 0 && <CapturedScreenshots screenshots={captured} />}
        </section>
    );
}

export default ReportEvidence;
