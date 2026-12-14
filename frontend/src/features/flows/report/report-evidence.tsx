import type { ScreenshotFragmentFragment } from '@/graphql/types';

import { baseUrl } from '@/models/api';

interface ReportEvidenceProps {
    screenshots: Array<ScreenshotFragmentFragment> | null;
}

const screenshotSource = (screenshot: ScreenshotFragmentFragment): string =>
    `${baseUrl}/flows/${screenshot.flowId}/screenshots/${screenshot.id}/file`;

function ReportEvidence({ screenshots }: ReportEvidenceProps) {
    const items = screenshots ?? [];

    return (
        <section aria-labelledby="report-evidence-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-evidence-heading"
            >
                Evidence
            </h2>
            {items.length === 0 ? (
                <p className="text-muted-foreground text-sm">No evidence was captured for this campaign.</p>
            ) : (
                <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    {items.map((screenshot) => {
                        const source = screenshotSource(screenshot);

                        return (
                            <li key={screenshot.id}>
                                <figure className="bg-card text-card-foreground rounded-xl border p-3 shadow-sm">
                                    <a
                                        className="block overflow-hidden rounded-lg border"
                                        href={source}
                                        rel="noreferrer"
                                        target="_blank"
                                    >
                                        <img
                                            alt={screenshot.name}
                                            className="aspect-video w-full object-cover object-top"
                                            loading="lazy"
                                            src={source}
                                        />
                                    </a>
                                    <figcaption className="mt-2 text-sm">
                                        <a
                                            className="underline underline-offset-2 hover:no-underline"
                                            href={source}
                                            rel="noreferrer"
                                            target="_blank"
                                        >
                                            {screenshot.name}
                                        </a>
                                    </figcaption>
                                </figure>
                            </li>
                        );
                    })}
                </ul>
            )}
        </section>
    );
}

export default ReportEvidence;
