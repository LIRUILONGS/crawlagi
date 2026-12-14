import type { BadgeVariant } from '@/components/ui/badge';

import { StatusType } from '@/graphql/types';

export const STATUS_LABEL: Record<StatusType, string> = {
    [StatusType.Created]: 'Created',
    [StatusType.Failed]: 'Failed',
    [StatusType.Finished]: 'Finished',
    [StatusType.Running]: 'Running',
    [StatusType.Waiting]: 'Waiting',
};

export const STATUS_VARIANT: Record<StatusType, BadgeVariant> = {
    [StatusType.Created]: 'outline',
    [StatusType.Failed]: 'red',
    [StatusType.Finished]: 'green',
    [StatusType.Running]: 'blue',
    [StatusType.Waiting]: 'yellow',
};
