import { Head, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, ButtonLink, Card, Checkbox, Field, PageHeader, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

type Permission = {
    id: number;
    code: string;
    module: string;
    action: string;
    name: string;
};

type Props = {
    role: { id: number; code: string; name: string; description: string | null };
    locked: boolean;
    permissions: Permission[];
    granted: Record<string, string>;
    scopes: string[];
};

const scopeLabels: Record<string, string> = {
    own: 'Milik sendiri',
    team: 'Tim',
    department: 'Departemen',
    branch: 'Cabang',
    company: 'Perusahaan',
    all: 'Semua',
};

export default function Edit({ role, locked, permissions, granted, scopes }: Props) {
    const form = useForm({
        name: role.name,
        description: role.description ?? '',
        grants: Object.entries(granted).map(([code, scope]) => ({ code, scope })),
    });

    const scopeOf = (code: string): string | undefined => form.data.grants.find((grant) => grant.code === code)?.scope;

    function toggle(code: string, enabled: boolean) {
        const rest = form.data.grants.filter((grant) => grant.code !== code);
        form.setData('grants', enabled ? [...rest, { code, scope: scopes[0] }] : rest);
    }

    function setScope(code: string, scope: string) {
        form.setData(
            'grants',
            form.data.grants.map((grant) => (grant.code === code ? { code, scope } : grant)),
        );
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, description: data.description === '' ? null : data.description }));
        form.put(`/roles/${role.id}`);
    }

    const modules = Array.from(new Set(permissions.map((permission) => permission.module)));

    return (
        <>
            <Head title={`Role ${role.name}`} />
            <PageHeader title={`Role ${role.name}`} description={`Kode: ${role.code}`} />

            {locked && (
                <div className="mb-4 rounded-md bg-amber-50 px-4 py-2 text-sm text-amber-800">
                    Super Admin memegang semua permission dan tidak dapat diubah.
                </div>
            )}

            <form onSubmit={submit} className="flex flex-col gap-6">
                <Card className="grid max-w-xl gap-4 p-6">
                    <Field label="Nama" error={form.errors.name}>
                        <TextInput
                            disabled={locked}
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                    </Field>
                    <Field label="Deskripsi" error={form.errors.description}>
                        <TextInput
                            disabled={locked}
                            value={form.data.description}
                            onChange={(event) => form.setData('description', event.target.value)}
                        />
                    </Field>
                </Card>

                {modules.map((module) => (
                    <Card key={module} className="overflow-hidden">
                        <div className="border-b border-gray-200 bg-gray-50 px-4 py-2 text-sm font-medium text-gray-700 capitalize">
                            {module.replace('_', ' ')}
                        </div>
                        <ul className="divide-y divide-gray-100">
                            {permissions
                                .filter((permission) => permission.module === module)
                                .map((permission) => {
                                    const scope = scopeOf(permission.code);

                                    return (
                                        <li
                                            key={permission.code}
                                            className="flex flex-wrap items-center justify-between gap-3 px-4 py-2"
                                        >
                                            <Checkbox
                                                label={permission.name}
                                                disabled={locked}
                                                checked={scope !== undefined}
                                                onChange={(event) => toggle(permission.code, event.target.checked)}
                                            />
                                            <select
                                                aria-label={`Cakupan ${permission.name}`}
                                                disabled={locked || scope === undefined}
                                                value={scope ?? ''}
                                                onChange={(event) => setScope(permission.code, event.target.value)}
                                                className="rounded-md border border-gray-300 px-2 py-1 text-sm disabled:bg-gray-50 disabled:text-gray-400"
                                            >
                                                {scope === undefined && <option value="">-</option>}
                                                {scopes.map((value) => (
                                                    <option key={value} value={value}>
                                                        {scopeLabels[value] ?? value}
                                                    </option>
                                                ))}
                                            </select>
                                        </li>
                                    );
                                })}
                        </ul>
                    </Card>
                ))}

                {form.errors.grants && <p className="text-sm text-red-600">{form.errors.grants}</p>}

                <div className="flex items-center gap-2">
                    {!locked && (
                        <Button type="submit" disabled={form.processing}>
                            Simpan
                        </Button>
                    )}
                    <ButtonLink href="/roles" variant="secondary">
                        Kembali
                    </ButtonLink>
                </div>
            </form>
        </>
    );
}

Edit.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
