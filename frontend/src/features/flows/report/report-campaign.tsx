import { FileText } from 'lucide-react';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';

import type {
    FlowFragmentFragment,
    ScreenshotFragmentFragment,
    TaskFragmentFragment,
    ToolCallLogFragmentFragment,
} from '@/graphql/types';

import { Badge } from '@/components/ui/badge';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { aggregateKeywords, crawlStats } from '@/features/flows/collection/keywords';
import { formatDate } from '@/lib/utils/format';

import ReportCoverage from './report-coverage';
import ReportEvidence, { collectEvidencePayloads } from './report-evidence';
import ReportKeywords from './report-keywords';
import ReportRaw from './report-raw';
import { STATUS_LABEL_KEY, STATUS_VARIANT } from './report-status';
import ReportSummary from './report-summary';

interface CampaignReportProps {
    flow: FlowFragmentFragment;
    reportContent: string;
    screenshots: Array<ScreenshotFragmentFragment> | null;
    tasks: Array<TaskFragmentFragment> | null;
    toolCalls: Array<ToolCallLogFragmentFragment>;
}

const formatWhen = (value: string): string => {
    const date = new Date(value);

    return Number.isNaN(date.getTime()) ? '—' : formatDate(date);
};

function CampaignReport({ flow, reportContent, screenshots, tasks, toolCalls }: CampaignReportProps) {
    const { t } = useTranslation();
    const stats = useMemo(() => {
        try {
            return crawlStats(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const keywordCount = useMemo(() => {
        try {
            return aggregateKeywords(toolCalls).length;
        } catch {
            return 0;
        }
    }, [toolCalls]);

    const evidencePayloads = useMemo(() => {
        try {
            return collectEvidencePayloads(toolCalls);
        } catch {
            return [];
        }
    }, [toolCalls]);

    const hasEvidence = (screenshots?.length ?? 0) > 0 || evidencePayloads.length > 0;
    const hasTasks = (tasks?.length ?? 0) > 0;
    const isEmpty = stats.length === 0 && keywordCount === 0 && !hasEvidence && !hasTasks;

    return (
        <div className="flex flex-col gap-8">
            <header className="flex flex-col gap-3 border-b pb-6">
                <div className="flex flex-col gap-1">
                    <h1 className="text-2xl font-semibold tracking-tight">{t('flows.report.title')}</h1>
                    <p className="text-muted-foreground text-sm">{flow.title}</p>
                </div>
                <div className="text-muted-foreground flex flex-wrap items-center gap-2 text-sm">
                    <Badge variant={STATUS_VARIANT[flow.status] ?? 'outline'}>
                        {t(STATUS_LABEL_KEY[flow.status] ?? flow.status)}
                    </Badge>
                    <span>{t('flows.report.created', { date: formatWhen(flow.createdAt) })}</span>
                    <span aria-hidden>·</span>
                    <span>{t('flows.report.updated', { date: formatWhen(flow.updatedAt) })}</span>
                </div>
            </header>

            {isEmpty ? (
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <FileText />
                        </EmptyMedia>
                        <EmptyTitle>{t('flows.report.emptyTitle')}</EmptyTitle>
                        <EmptyDescription>{t('flows.report.emptyDescription')}</EmptyDescription>
                    </EmptyHeader>
                </Empty>
            ) : (
                <>
                    <ReportSummary
                        status={flow.status}
                        toolCalls={toolCalls}
                    />
                    <ReportRaw content={reportContent} />
                    <ReportCoverage toolCalls={toolCalls} />
                    <ReportKeywords toolCalls={toolCalls} />
                    <ReportEvidence
                        flowId={flow.id}
                        payloads={evidencePayloads}
                        screenshots={screenshots}
                    />
                </>
            )}
        </div>
    );
}

export default CampaignReport;
