import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Badge, ButtonLink, Card, PageHeader } from '@/components/ui';
import { useCan } from '@/hooks/useCan';
import AppLayout from '@/layouts/AppLayout';
import type { MasterResource } from '@/types/master';

type Props = {
    resource: MasterResource;
    rows: Array<Record<string, unknown> & { id: number }>;
};

function cell(value: unknown): string {
    if (typeof value === 'string' && value !== '') {
        return value;
    }

    return typeof value === 'number' ? String(value) : '-';
}

export default function Index({ resource, rows }: Props) {
    const can = useCan();
    const columns = resource.columns ?? [];
    const canManage = can(resource.permission);

    return (
        <>
            <Head title={resource.title} />
            <PageHeader
                title={resource.title}
                actions={
                    canManage ? (
                        <ButtonLink href={`${resource.path}/create`}>Tambah {resource.singular}</ButtonLink>
                    ) : undefined
                }
            />

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                        <tr>
                            {columns.map((column) => (
                                <th key={column.key} className="px-4 py-3">
                                    {column.label}
                                </th>
                            ))}
                            <th className="px-4 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {rows.map((row) => (
                            <tr key={row.id}>
                                {columns.map((column) => (
                                    <td key={column.key} className="px-4 py-3 text-gray-700">
                                        {column.type === 'bool' ? (
                                            <Badge tone={row[column.key] === true ? 'green' : 'red'}>
                                                {row[column.key] === true ? 'Aktif' : 'Nonaktif'}
                                            </Badge>
                                        ) : (
                                            cell(row[column.key])
                                        )}
                                    </td>
                                ))}
                                <td className="px-4 py-3 text-right">
                                    {canManage && (
                                        <Link
                                            href={`${resource.path}/${row.id}/edit`}
                                            className="text-primary-700 hover:underline"
                                        >
                                            Ubah
                                        </Link>
                                    )}
                                </td>
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr>
                                <td colSpan={columns.length + 1} className="px-4 py-8 text-center text-gray-500">
                                    Belum ada data.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </Card>
        </>
    );
}

Index.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
