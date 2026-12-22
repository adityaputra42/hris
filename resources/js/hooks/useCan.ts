import { usePage } from '@inertiajs/react';

import type { SharedProps } from '@/types';

export function useCan(): (permission: string) => boolean {
    const { auth } = usePage<SharedProps>().props;
    const permissions = auth?.permissions ?? {};

    return (permission: string) => permission in permissions;
}
