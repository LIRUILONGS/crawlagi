import type { BadgeVariant } from '@/components/ui/badge';

import { StatusType } from '@/graphql/types';

export const STATUS_LABEL_KEY: Record<StatusType, string> = {
    [StatusType.Created]: 'flows.status.created',
    [StatusType.Failed]: 'flows.status.failed',
    [StatusType.Finished]: 'flows.status.finished',
    [StatusType.Running]: 'flows.status.running',
    [StatusType.Waiting]: 'flows.status.waiting',
};

export const STATUS_VARIANT: Record<StatusType, BadgeVariant> = {
    [StatusType.Created]: 'outline',
    [StatusType.Failed]: 'red',
    [StatusType.Finished]: 'green',
    [StatusType.Running]: 'blue',
    [StatusType.Waiting]: 'yellow',
};
