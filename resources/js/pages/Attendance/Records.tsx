import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { Badge, Button, Card, PageHeader, Pagination, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated } from '@/types';

type Row = {
    id: number;
    employee: string;
    employee_number: string;
    work_date: string;
    shift: string;
    clock_in_at: string;
    clock_out_at: string | null;
    status: string;
    worked_minutes: number;
    late_minutes: number;
    early_leave_minutes: number;
};

type Props = {
    sessions: Paginated<Row>;
    filters: { from: string; to: string };
    timezone: string;
};

export default function Records({ sessions, filters, timezone }: Props) {
    const [from, setFrom] = useState(filters.from);
    const [to, setTo] = useState(filters.to);

    const time = (value: string | null): string =>
        value === null
            ? '-'
            : new Date(value).toLocaleTimeString('id-ID', { timeZone: timezone, hour: '2-digit', minute: '2-digit' });

    function apply(event: FormEvent) {
        event.preventDefault();
        router.get('/attendance/records', { from, to }, { preserveState: true, replace: true });
    }

    return (
        <>
            <Head title="Rekap Absensi" />
            <PageHeader title="Rekap Absensi" description="Absensi karyawan sesuai cakupan akses Anda." />

            <form onSubmit={apply} className="mb-4 flex flex-wrap items-center gap-2">
                <TextInput
                    className="w-44"
                    type="date"
                    value={from}
                    onChange={(event) => setFrom(event.target.value)}
                />
                <span className="text-gray-500">sampai</span>
                <TextInput className="w-44" type="date" value={to} onChange={(event) => setTo(event.target.value)} />
                <Button type="submit" variant="secondary">
                    Terapkan
                </Button>
            </form>

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            <th className="px-4 py-3">Tanggal</th>
                            <th className="px-4 py-3">Karyawan</th>
                            <th className="px-4 py-3">Shift</th>
                            <th className="px-4 py-3">Masuk</th>
                            <th className="px-4 py-3">Pulang</th>
                            <th className="px-4 py-3">Durasi</th>
                            <th className="px-4 py-3">Keterangan</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {sessions.data.map((session) => (
                            <tr key={session.id}>
                                <td className="px-4 py-3 whitespace-nowrap">{session.work_date.slice(0, 10)}</td>
                                <td className="px-4 py-3">
                                    <div className="font-medium text-gray-900">{session.employee}</div>
                                    <div className="text-xs text-gray-500">{session.employee_number}</div>
                                </td>
                                <td className="px-4 py-3 text-gray-700">{session.shift || '-'}</td>
                                <td className="px-4 py-3">{time(session.clock_in_at)}</td>
                                <td className="px-4 py-3">{time(session.clock_out_at)}</td>
                                <td className="px-4 py-3">
                                    {session.status === 'open'
                                        ? '-'
                                        : `${Math.floor(session.worked_minutes / 60)}j ${session.worked_minutes % 60}m`}
                                </td>
                                <td className="px-4 py-3">
                                    <div className="flex flex-wrap gap-1">
                                        {session.status === 'open' && <Badge tone="blue">Belum pulang</Badge>}
                                        {session.late_minutes > 0 && (
                                            <Badge tone="red">Terlambat {session.late_minutes}m</Badge>
                                        )}
                                        {session.early_leave_minutes > 0 && (
                                            <Badge tone="red">Pulang cepat {session.early_leave_minutes}m</Badge>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {sessions.data.length === 0 && (
                            <tr>
                                <td colSpan={7} className="px-4 py-8 text-center text-gray-500">
                                    Tidak ada data pada periode ini.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pagination links={sessions.links} />
            </Card>
        </>
    );
}

Records.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
