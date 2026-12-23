import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { Badge, Button, Card, PageHeader, Pagination, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated } from '@/types';

type Row = {
    id: number;
    created_at: string;
    user: string;
    action: string;
    auditable_type: string;
    auditable_id: number | null;
    ip_address: string | null;
    old_values: Record<string, unknown> | null;
    new_values: Record<string, unknown> | null;
};

type Props = {
    logs: Paginated<Row>;
    filters: { q: string };
};

export default function Index({ logs, filters }: Props) {
    const [query, setQuery] = useState(filters.q);

    function search(event: FormEvent) {
        event.preventDefault();
        router.get('/audit-logs', { q: query }, { preserveState: true, replace: true });
    }

    return (
        <>
            <Head title="Audit Log" />
            <PageHeader title="Audit Log" description="Riwayat perubahan data penting." />

            <form onSubmit={search} className="mb-4 flex max-w-md gap-2">
                <TextInput
                    placeholder="Cari aksi, misal user.updated"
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
                            <th className="px-4 py-3">Waktu</th>
                            <th className="px-4 py-3">Pengguna</th>
                            <th className="px-4 py-3">Aksi</th>
                            <th className="px-4 py-3">Objek</th>
                            <th className="px-4 py-3">Detail</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100 align-top">
                        {logs.data.map((log) => (
                            <tr key={log.id}>
                                <td className="px-4 py-3 whitespace-nowrap text-gray-500">
                                    {new Date(log.created_at).toLocaleString('id-ID')}
                                </td>
                                <td className="px-4 py-3 text-gray-700">{log.user || '-'}</td>
                                <td className="px-4 py-3">
                                    <Badge tone="blue">{log.action}</Badge>
                                </td>
                                <td className="px-4 py-3 text-gray-700">
                                    {log.auditable_type}
                                    {log.auditable_id !== null && ` #${log.auditable_id}`}
                                </td>
                                <td className="px-4 py-3">
                                    {(log.old_values || log.new_values) && (
                                        <details>
                                            <summary className="cursor-pointer text-primary-700">Lihat</summary>
                                            <pre className="mt-2 max-w-md overflow-x-auto rounded bg-gray-50 p-2 text-xs">
                                                {JSON.stringify(
                                                    { sebelum: log.old_values, sesudah: log.new_values },
                                                    null,
                                                    2,
                                                )}
                                            </pre>
                                        </details>
                                    )}
                                </td>
                            </tr>
                        ))}
                        {logs.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-8 text-center text-gray-500">
                                    Belum ada catatan.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pagination links={logs.links} />
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
