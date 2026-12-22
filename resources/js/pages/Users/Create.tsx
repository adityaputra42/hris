import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { PageHeader } from '@/components/ui';
import UserForm from '@/components/UserForm';
import AppLayout from '@/layouts/AppLayout';
import type { RoleOption } from '@/types';

type Props = {
    roles: RoleOption[];
    canAssignRoles: boolean;
};

export default function Create({ roles, canAssignRoles }: Props) {
    return (
        <>
            <Head title="Tambah Pengguna" />
            <PageHeader title="Tambah Pengguna" />
            <UserForm
                action="/users"
                method="post"
                initial={{ name: '', email: '', must_change_password: true, role_ids: [] }}
                roles={roles}
                canAssignRoles={canAssignRoles}
                passwordRequired
            />
        </>
    );
}

Create.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
