import type { CrawlStat } from '@/features/flows/collection/keywords';

import i18n from '@/lib/i18n';

export interface HostCoverageRow {
    crawlCalls: number;
    entirelyRefused: boolean;
    fetched: number;
    host: string;
    skipped: number;
    skipReasons: Record<string, number>;
}

export const hostOf = (seed: string): string => {
    const trimmed = seed.trim();

    if (trimmed === '') {
        return '';
    }

    try {
        return new URL(trimmed).host || trimmed;
    } catch {
        return trimmed;
    }
};

export const targetHosts = (stats: Array<CrawlStat>): Array<string> => {
    const hosts = new Set<string>();

    for (const stat of stats) {
        for (const seed of stat.seeds) {
            const host = hostOf(seed);

            if (host !== '') {
                hosts.add(host);
            }
        }
    }

    return [...hosts];
};

interface HostAccumulator {
    crawlCalls: number;
    fetched: number;
    refusedCalls: number;
    skipped: number;
    skipReasons: Record<string, number>;
}

/**
 * One row per host a crawl targeted. A call counts toward each distinct host in its seeds, so two
 * seeds on the same host collapse into one row while a call spanning two hosts is visible on both.
 * A host is entirely refused only when every call aimed at it was blocked by robots without a fetch.
 */
export const hostCoverageRows = (stats: Array<CrawlStat>): Array<HostCoverageRow> => {
    const rows = new Map<string, HostAccumulator>();

    for (const stat of stats) {
        const hosts = [...new Set(stat.seeds.map(hostOf).filter((host) => host !== ''))];

        for (const host of hosts.length > 0 ? hosts : [i18n.t('flows.report.unknownHost')]) {
            const held = rows.get(host) ?? { crawlCalls: 0, fetched: 0, refusedCalls: 0, skipped: 0, skipReasons: {} };

            held.crawlCalls += 1;
            held.fetched += stat.fetched;
            held.skipped += stat.skipped;

            for (const [reason, count] of Object.entries(stat.skipReasons)) {
                held.skipReasons[reason] = (held.skipReasons[reason] ?? 0) + count;
            }

            if ((stat.skipReasons.robots ?? 0) > 0 && stat.fetched === 0) {
                held.refusedCalls += 1;
            }

            rows.set(host, held);
        }
    }

    return [...rows.entries()]
        .map<HostCoverageRow>(([host, held]) => ({
            crawlCalls: held.crawlCalls,
            entirelyRefused: held.crawlCalls > 0 && held.refusedCalls === held.crawlCalls,
            fetched: held.fetched,
            host,
            skipped: held.skipped,
            skipReasons: held.skipReasons,
        }))
        .sort((left, right) => left.host.localeCompare(right.host));
};
