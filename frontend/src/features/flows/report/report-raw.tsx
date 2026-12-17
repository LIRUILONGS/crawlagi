import Markdown from '@/components/shared/markdown';

import { stripComputedCoverage } from './report-content';

interface ReportRawProps {
    content: string;
}

function ReportRaw({ content }: ReportRawProps) {
    const markdown = stripComputedCoverage(content);

    return (
        <section aria-labelledby="report-narrative-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-narrative-heading"
            >
                Report
            </h2>
            <Markdown>{markdown}</Markdown>
        </section>
    );
}

export default ReportRaw;
