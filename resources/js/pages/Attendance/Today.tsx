import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';

import { Badge, Button, Card, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

type Session = {
    id: number;
    work_date: string;
    clock_in_at: string;
    clock_out_at: string | null;
    status: string;
    worked_minutes: number;
    late_minutes: number;
    early_leave_minutes: number;
};

type Shift = {
    name: string;
    start_time: string | null;
    end_time: string | null;
    is_flexible: boolean;
};

type Props = {
    timezone: string;
    employee: { id: number; name: string } | null;
    shift?: Shift | null;
    open?: Session | null;
    recent?: Session[] | null;
};

function hours(minutes: number): string {
    return `${Math.floor(minutes / 60)}j ${minutes % 60}m`;
}

export default function Today({ timezone, employee, shift, open, recent }: Props) {
    const { errors } = usePage().props;
    const [processing, setProcessing] = useState(false);

    const time = (value: string | null): string =>
        value === null
            ? '-'
            : new Date(value).toLocaleTimeString('id-ID', { timeZone: timezone, hour: '2-digit', minute: '2-digit' });

    const day = (value: string): string => value.slice(0, 10);

    function clock(path: '/clock-ins' | '/clock-outs') {
        setProcessing(true);
        router.post(
            path,
            { idempotency_key: crypto.randomUUID() },
            { preserveScroll: true, onFinish: () => setProcessing(false) },
        );
    }

    return (
        <>
            <Head title="Absensi" />
            <PageHeader title="Absensi" description={`Zona waktu perusahaan: ${timezone}`} />

            {employee === null ? (
                <Card className="max-w-xl p-6 text-sm text-gray-700">
                    Akun Anda belum terhubung ke data karyawan, sehingga absensi belum dapat digunakan. Hubungi HR.
                </Card>
            ) : (
                <>
                    <Card className="mb-6 max-w-xl p-6">
                        <div className="text-sm text-gray-500">Halo, {employee.name}</div>
                        <div className="mt-1 text-sm text-gray-700">
                            Shift hari ini:{' '}
                            {shift
                                ? shift.is_flexible || !shift.start_time || !shift.end_time
                                    ? `${shift.name} (fleksibel)`
                                    : `${shift.name} (${shift.start_time.slice(0, 5)} - ${shift.end_time.slice(0, 5)})`
                                : 'tidak ada jadwal'}
                        </div>

                        <div className="mt-4 flex items-center gap-3">
                            {open ? (
                                <>
                                    <Button disabled={processing} onClick={() => clock('/clock-outs')}>
                                        Clock out
                                    </Button>
                                    <span className="text-sm text-gray-500">Masuk pukul {time(open.clock_in_at)}</span>
                                    {open.late_minutes > 0 && (
                                        <Badge tone="red">Terlambat {open.late_minutes} menit</Badge>
                                    )}
                                </>
                            ) : (
                                <Button disabled={processing} onClick={() => clock('/clock-ins')}>
                                    Clock in
                                </Button>
                            )}
                        </div>

                        {errors.clock && <p className="mt-3 text-sm text-red-600">{errors.clock}</p>}
                    </Card>

                    <Card className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                                <tr>
                                    <th className="px-4 py-3">Tanggal</th>
                                    <th className="px-4 py-3">Masuk</th>
                                    <th className="px-4 py-3">Pulang</th>
                                    <th className="px-4 py-3">Durasi</th>
                                    <th className="px-4 py-3">Keterangan</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-100">
                                {(recent ?? []).map((session) => (
                                    <tr key={session.id}>
                                        <td className="px-4 py-3">{day(session.work_date)}</td>
                                        <td className="px-4 py-3">{time(session.clock_in_at)}</td>
                                        <td className="px-4 py-3">{time(session.clock_out_at)}</td>
                                        <td className="px-4 py-3">
                                            {session.status === 'open' ? '-' : hours(session.worked_minutes)}
                                        </td>
                                        <td className="px-4 py-3">
                                            <div className="flex flex-wrap gap-1">
                                                {session.status === 'open' && <Badge tone="blue">Berjalan</Badge>}
                                                {session.late_minutes > 0 && (
                                                    <Badge tone="red">Terlambat {session.late_minutes}m</Badge>
                                                )}
                                                {session.early_leave_minutes > 0 && (
                                                    <Badge tone="red">
                                                        Pulang cepat {session.early_leave_minutes}m
                                                    </Badge>
                                                )}
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                                {(recent ?? []).length === 0 && (
                                    <tr>
                                        <td colSpan={5} className="px-4 py-8 text-center text-gray-500">
                                            Belum ada catatan absensi.
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </Card>
                </>
            )}
        </>
    );
}

Today.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
