import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Card, PageHeader } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

type Shortcut = {
    title: string;
    description: string;
    href: string;
    permission: string;
};

const shortcuts: Shortcut[] = [
    {
        title: 'Absensi',
        description: 'Clock in dan clock out hari ini.',
        href: '/attendance',
        permission: 'attendance.clock',
    },
    {
        title: 'Karyawan',
        description: 'Data karyawan dan riwayat kepegawaian.',
        href: '/employees',
        permission: 'employee.view',
    },
    { title: 'Pengguna', description: 'Kelola akun dan role pengguna.', href: '/users', permission: 'user.view' },
    {
        title: 'Role & Akses',
        description: 'Atur permission dan cakupan data.',
        href: '/roles',
        permission: 'role.view',
    },
];

export default function Dashboard() {
    const { auth } = usePage<SharedProps>().props;
    const can = useCan();

    return (
        <>
            <Head title="Dashboard" />
            <PageHeader title={`Halo, ${auth.user?.name ?? ''}`} description="Ringkasan akses Anda di HRIS." />

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {shortcuts
                    .filter((shortcut) => can(shortcut.permission))
                    .map((shortcut) => (
                        <Link key={shortcut.href} href={shortcut.href}>
                            <Card className="p-4 transition hover:border-gray-400">
                                <h2 className="font-medium text-gray-900">{shortcut.title}</h2>
                                <p className="mt-1 text-sm text-gray-500">{shortcut.description}</p>
                            </Card>
                        </Link>
                    ))}
            </div>
        </>
    );
}

Dashboard.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
