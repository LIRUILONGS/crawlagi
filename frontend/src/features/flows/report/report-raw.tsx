import { useTranslation } from 'react-i18next';

import Markdown from '@/components/shared/markdown';

import { stripComputedCoverage } from './report-content';

interface ReportRawProps {
    content: string;
}

function ReportRaw({ content }: ReportRawProps) {
    const { t } = useTranslation();
    const markdown = stripComputedCoverage(content);

    return (
        <section aria-labelledby="report-narrative-heading">
            <h2
                className="mb-3 text-lg font-semibold tracking-tight"
                id="report-narrative-heading"
            >
                {t('flows.report.sections.report')}
            </h2>
            <Markdown>{markdown}</Markdown>
        </section>
    );
}

export default ReportRaw;
