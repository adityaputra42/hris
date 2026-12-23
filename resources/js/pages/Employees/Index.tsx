import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { Badge, Button, ButtonLink, Card, PageHeader, Pagination, TextInput } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated } from '@/types';
import type { MasterOption } from '@/types/master';

type Row = {
    id: number;
    employee_number: string;
    full_name: string;
    department: string;
    position: string;
    status: string;
    join_date: string;
};

type Props = {
    employees: Paginated<Row>;
    filters: { q: string; status: string; department: number };
    departments: MasterOption[];
    statuses: MasterOption[];
};

const selectClass = 'rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-primary-600 focus:outline-none';

function tone(status: string): 'green' | 'red' | 'blue' | 'gray' {
    if (status === 'active') {
        return 'green';
    }

    if (status === 'probation') {
        return 'blue';
    }

    return status === 'suspended' ? 'gray' : 'red';
}

export default function Index({ employees, filters, departments, statuses }: Props) {
    const can = useCan();
    const [query, setQuery] = useState(filters.q);
    const [status, setStatus] = useState(filters.status);
    const [department, setDepartment] = useState(filters.department === 0 ? '' : String(filters.department));

    const statusLabel = (value: string): string => statuses.find((option) => option.value === value)?.label ?? value;

    function search(event: FormEvent) {
        event.preventDefault();
        router.get('/employees', { q: query, status, department }, { preserveState: true, replace: true });
    }

    return (
        <>
            <Head title="Karyawan" />
            <PageHeader
                title="Karyawan"
                description="Data karyawan sesuai cakupan akses Anda."
                actions={
                    can('employee.create') ? (
                        <ButtonLink href="/employees/create">Tambah Karyawan</ButtonLink>
                    ) : undefined
                }
            />

            <form onSubmit={search} className="mb-4 flex flex-wrap gap-2">
                <TextInput
                    className="max-w-xs"
                    placeholder="Cari nama atau nomor"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                />
                <select value={status} onChange={(event) => setStatus(event.target.value)} className={selectClass}>
                    <option value="">Semua status</option>
                    {statuses.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
                <select
                    value={department}
                    onChange={(event) => setDepartment(event.target.value)}
                    className={selectClass}
                >
                    <option value="">Semua departemen</option>
                    {departments.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
                <Button type="submit" variant="secondary">
                    Terapkan
                </Button>
            </form>

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            <th className="px-4 py-3">Nomor</th>
                            <th className="px-4 py-3">Nama</th>
                            <th className="px-4 py-3">Departemen</th>
                            <th className="px-4 py-3">Jabatan</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3">Bergabung</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {employees.data.map((employee) => (
                            <tr key={employee.id}>
                                <td className="px-4 py-3 text-gray-500">{employee.employee_number}</td>
                                <td className="px-4 py-3 font-medium">
                                    <Link
                                        href={`/employees/${employee.id}`}
                                        className="text-primary-700 hover:underline"
                                    >
                                        {employee.full_name}
                                    </Link>
                                </td>
                                <td className="px-4 py-3 text-gray-700">{employee.department || '-'}</td>
                                <td className="px-4 py-3 text-gray-700">{employee.position || '-'}</td>
                                <td className="px-4 py-3">
                                    <Badge tone={tone(employee.status)}>{statusLabel(employee.status)}</Badge>
                                </td>
                                <td className="px-4 py-3 text-gray-500">{employee.join_date.slice(0, 10)}</td>
                            </tr>
                        ))}
                        {employees.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-4 py-8 text-center text-gray-500">
                                    Tidak ada karyawan dalam cakupan Anda.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pagination links={employees.links} />
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
