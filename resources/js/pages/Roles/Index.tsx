import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Badge, Card, PageHeader } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';

type Row = {
    id: number;
    code: string;
    name: string;
    description: string | null;
    is_system: boolean;
    permissions: number;
    users: number;
};

type Props = {
    roles: Row[];
};

export default function Index({ roles }: Props) {
    const can = useCan();

    return (
        <>
            <Head title="Role & Akses" />
            <PageHeader title="Role & Akses" description="Permission dan cakupan data setiap role." />

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            <th className="px-4 py-3">Role</th>
                            <th className="px-4 py-3">Permission</th>
                            <th className="px-4 py-3">Pengguna</th>
                            <th className="px-4 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {roles.map((role) => (
                            <tr key={role.id}>
                                <td className="px-4 py-3">
                                    <div className="flex items-center gap-2 font-medium text-gray-900">
                                        {role.name}
                                        {role.is_system && <Badge>Sistem</Badge>}
                                    </div>
                                    {role.description && <div className="text-gray-500">{role.description}</div>}
                                </td>
                                <td className="px-4 py-3 text-gray-700">{role.permissions}</td>
                                <td className="px-4 py-3 text-gray-700">{role.users}</td>
                                <td className="px-4 py-3 text-right">
                                    {can('role.manage') && (
                                        <Link href={`/roles/${role.id}/edit`} className="text-gray-700 hover:underline">
                                            {role.code === 'super_admin' ? 'Lihat' : 'Atur'}
                                        </Link>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
