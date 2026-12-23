import { Head, router } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { ButtonLink, Card, PageHeader, Pagination } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated } from '@/types';

type Row = {
    id: number;
    employee: string;
    shift: string;
    start_date: string;
    end_date: string | null;
    days: number[] | null;
};

type Props = {
    assignments: Paginated<Row>;
};

const dayNames = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

export default function Index({ assignments }: Props) {
    const can = useCan();
    const canManage = can('schedule.manage');

    function end(row: Row) {
        if (window.confirm(`Akhiri jadwal ${row.employee}?`)) {
            router.delete(`/shift-assignments/${row.id}`, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="Jadwal Shift" />
            <PageHeader
                title="Jadwal Shift"
                description="Penugasan shift karyawan sesuai cakupan akses Anda."
                actions={
                    canManage ? <ButtonLink href="/shift-assignments/create">Tambah Jadwal</ButtonLink> : undefined
                }
            />

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            <th className="px-4 py-3">Karyawan</th>
                            <th className="px-4 py-3">Shift</th>
                            <th className="px-4 py-3">Periode</th>
                            <th className="px-4 py-3">Hari kerja</th>
                            <th className="px-4 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {assignments.data.map((row) => (
                            <tr key={row.id}>
                                <td className="px-4 py-3 font-medium text-gray-900">{row.employee}</td>
                                <td className="px-4 py-3 text-gray-700">{row.shift}</td>
                                <td className="px-4 py-3 whitespace-nowrap text-gray-700">
                                    {row.start_date.slice(0, 10)} -{' '}
                                    {row.end_date ? row.end_date.slice(0, 10) : 'seterusnya'}
                                </td>
                                <td className="px-4 py-3 text-gray-700">
                                    {(row.days ?? []).map((day) => dayNames[day - 1]).join(', ') || 'Semua hari'}
                                </td>
                                <td className="px-4 py-3 text-right">
                                    {canManage && (
                                        <button
                                            type="button"
                                            onClick={() => end(row)}
                                            className="text-red-700 hover:underline"
                                        >
                                            Akhiri
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                        {assignments.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-8 text-center text-gray-500">
                                    Belum ada jadwal.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pagination links={assignments.links} />
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
