import { MessageLogType } from '@/graphql/types';
import i18n from '@/lib/i18n';
import { formatName } from '@/lib/utils/format';

// Values are keys in flows.messages.messageType, resolved on every call so the label follows the active locale.
export const MESSAGE_TYPE_LABELS: Record<MessageLogType, string> = {
    [MessageLogType.Advice]: 'flows.messages.messageType.advice',
    [MessageLogType.Answer]: 'flows.messages.messageType.answer',
    [MessageLogType.Ask]: 'flows.messages.messageType.ask',
    [MessageLogType.Browser]: 'flows.messages.messageType.browser',
    [MessageLogType.Done]: 'flows.messages.messageType.done',
    [MessageLogType.File]: 'flows.messages.messageType.file',
    [MessageLogType.Input]: 'flows.messages.messageType.input',
    [MessageLogType.Report]: 'flows.messages.messageType.report',
    [MessageLogType.Search]: 'flows.messages.messageType.search',
    [MessageLogType.Terminal]: 'flows.messages.messageType.terminal',
    [MessageLogType.Thoughts]: 'flows.messages.messageType.thoughts',
};

export const formatMessageType = (type?: null | string): string => {
    if (!type) {
        return '';
    }

    const key = MESSAGE_TYPE_LABELS[type as MessageLogType];

    return key ? i18n.t(key) : formatName(type);
};
