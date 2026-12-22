import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { PageHeader } from '@/components/ui';
import UserForm from '@/components/UserForm';
import AppLayout from '@/layouts/AppLayout';
import type { AuthUser, RoleOption } from '@/types';

type Props = {
    user: AuthUser;
    roleIds: number[];
    roles: RoleOption[];
    canAssignRoles: boolean;
};

export default function Edit({ user, roleIds, roles, canAssignRoles }: Props) {
    return (
        <>
            <Head title={`Ubah ${user.name}`} />
            <PageHeader title={`Ubah ${user.name}`} />
            <UserForm
                action={`/users/${user.id}`}
                method="put"
                initial={{
                    name: user.name,
                    email: user.email,
                    must_change_password: user.must_change_password,
                    role_ids: roleIds,
                }}
                roles={roles}
                canAssignRoles={canAssignRoles}
                passwordRequired={false}
            />
        </>
    );
}

Edit.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
