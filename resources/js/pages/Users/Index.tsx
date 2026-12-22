import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { Badge, Button, ButtonLink, Card, PageHeader, Pagination, TextInput } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated } from '@/types';

type Row = {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    last_login_at: string | null;
    roles: string[] | null;
};

type Props = {
    users: Paginated<Row>;
    filters: { q: string };
};

function formatDate(value: string | null): string {
    return value === null ? '-' : new Date(value).toLocaleString('id-ID');
}

export default function Index({ users, filters }: Props) {
    const can = useCan();
    const [query, setQuery] = useState(filters.q);

    function search(event: FormEvent) {
        event.preventDefault();
        router.get('/users', { q: query }, { preserveState: true, replace: true });
    }

    function toggle(user: Row) {
        if (user.is_active && !window.confirm(`Nonaktifkan akun ${user.name}?`)) {
            return;
        }

        if (user.is_active) {
            router.delete(`/users/${user.id}/activation`, { preserveScroll: true });
        } else {
            router.post(`/users/${user.id}/activation`, {}, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="Pengguna" />
            <PageHeader
                title="Pengguna"
                description="Akun yang dapat masuk ke HRIS."
                actions={can('user.create') ? <ButtonLink href="/users/create">Tambah Pengguna</ButtonLink> : undefined}
            />

            <form onSubmit={search} className="mb-4 flex max-w-md gap-2">
                <TextInput
                    placeholder="Cari nama atau email"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                />
                <Button type="submit" variant="secondary">
                    Cari
                </Button>
            </form>

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            <th className="px-4 py-3">Nama</th>
                            <th className="px-4 py-3">Role</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3">Login terakhir</th>
                            <th className="px-4 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {users.data.map((user) => (
                            <tr key={user.id}>
                                <td className="px-4 py-3">
                                    <div className="font-medium text-gray-900">{user.name}</div>
                                    <div className="text-gray-500">{user.email}</div>
                                </td>
                                <td className="px-4 py-3">
                                    <div className="flex flex-wrap gap-1">
                                        {(user.roles ?? []).map((role) => (
                                            <Badge key={role}>{role}</Badge>
                                        ))}
                                    </div>
                                </td>
                                <td className="px-4 py-3">
                                    <Badge tone={user.is_active ? 'green' : 'red'}>
                                        {user.is_active ? 'Aktif' : 'Nonaktif'}
                                    </Badge>
                                </td>
                                <td className="px-4 py-3 text-gray-500">{formatDate(user.last_login_at)}</td>
                                <td className="px-4 py-3">
                                    <div className="flex justify-end gap-3">
                                        {can('user.update') && (
                                            <Link
                                                href={`/users/${user.id}/edit`}
                                                className="text-gray-700 hover:underline"
                                            >
                                                Ubah
                                            </Link>
                                        )}
                                        {can('user.deactivate') && (
                                            <button
                                                type="button"
                                                onClick={() => toggle(user)}
                                                className="text-gray-700 hover:underline"
                                            >
                                                {user.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {users.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-8 text-center text-gray-500">
                                    Tidak ada pengguna.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pagination links={users.links} />
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
