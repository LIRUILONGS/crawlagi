import { AgentType } from '@/graphql/types';
import i18n from '@/lib/i18n';
import { formatName } from '@/lib/utils/format';

// Values are keys in flows.messages.agentLabels, resolved on every call so the label follows the active locale.
export const AGENT_LABELS: Record<AgentType, string> = {
    [AgentType.Adviser]: 'flows.messages.agentLabels.adviser',
    [AgentType.Assistant]: 'flows.messages.agentLabels.assistant',
    [AgentType.Coder]: 'flows.messages.agentLabels.coder',
    [AgentType.Crawler]: 'flows.messages.agentLabels.crawler',
    [AgentType.DatasetCurator]: 'flows.messages.agentLabels.datasetCurator',
    [AgentType.Enricher]: 'flows.messages.agentLabels.enricher',
    [AgentType.Generator]: 'flows.messages.agentLabels.generator',
    [AgentType.Installer]: 'flows.messages.agentLabels.installer',
    [AgentType.Memorist]: 'flows.messages.agentLabels.memorist',
    [AgentType.PrimaryAgent]: 'flows.messages.agentLabels.primaryAgent',
    [AgentType.Refiner]: 'flows.messages.agentLabels.refiner',
    [AgentType.Reflector]: 'flows.messages.agentLabels.reflector',
    [AgentType.Reporter]: 'flows.messages.agentLabels.reporter',
    [AgentType.Searcher]: 'flows.messages.agentLabels.searcher',
    [AgentType.Summarizer]: 'flows.messages.agentLabels.summarizer',
    [AgentType.ToolCallFixer]: 'flows.messages.agentLabels.toolCallFixer',
};

export const formatAgentType = (type?: null | string): string => {
    if (!type) {
        return '';
    }

    const key = AGENT_LABELS[type as AgentType];

    return key ? i18n.t(key) : formatName(type);
};
