import type { LucideIcon } from 'lucide-react';

import { CheckCircle2, CircleDashed, CircleX, Clock, Loader2, PlayCircle } from 'lucide-react';

import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { StatusType } from '@/graphql/types';
import i18n from '@/lib/i18n';
import { cn } from '@/lib/utils';
import { formatName } from '@/lib/utils/format';

interface FlowTaskStatusIconProps {
    className?: string;
    status?: StatusType;
    tooltip?: string;
}

const statusIcons: Record<StatusType, { className: string; icon: LucideIcon }> = {
    [StatusType.Created]: { className: 'text-blue-500', icon: PlayCircle },
    [StatusType.Failed]: { className: 'text-red-500', icon: CircleX },
    [StatusType.Finished]: { className: 'text-green-500', icon: CheckCircle2 },
    [StatusType.Running]: { className: 'animate-spin text-purple-500', icon: Loader2 },
    [StatusType.Waiting]: { className: 'text-yellow-500', icon: Clock },
};
const defaultIcon = { className: 'text-muted-foreground', icon: CircleDashed };

const statusLabelKeys: Record<StatusType, string> = {
    [StatusType.Created]: 'flows.status.created',
    [StatusType.Failed]: 'flows.status.failed',
    [StatusType.Finished]: 'flows.status.finished',
    [StatusType.Running]: 'flows.status.running',
    [StatusType.Waiting]: 'flows.status.waiting',
};

const formatStatus = (status: StatusType): string => {
    const key = statusLabelKeys[status];

    return key ? i18n.t(key) : formatName(status);
};

function FlowTaskStatusIcon({ className, status, tooltip }: FlowTaskStatusIconProps) {
    const { className: defaultClassName, icon: Icon } = status ? statusIcons[status] || defaultIcon : defaultIcon;
    const iconElement = (
        <Icon
            aria-label={status ? formatStatus(status) : i18n.t('flows.status.unknown')}
            className={cn('size-4 shrink-0', defaultClassName, tooltip && 'cursor-pointer', className)}
            role="img"
        />
    );

    if (!tooltip) {
        return iconElement;
    }

    return (
        <Tooltip>
            <TooltipTrigger asChild>{iconElement}</TooltipTrigger>
            <TooltipContent>{tooltip}</TooltipContent>
        </Tooltip>
    );
}

export default FlowTaskStatusIcon;
