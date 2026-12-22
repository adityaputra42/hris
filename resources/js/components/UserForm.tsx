import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { Button, ButtonLink, Card, Checkbox, Field, TextInput } from '@/components/ui';
import type { RoleOption } from '@/types';

type Props = {
    action: string;
    method: 'post' | 'put';
    initial: {
        name: string;
        email: string;
        must_change_password: boolean;
        role_ids: number[];
    };
    roles: RoleOption[];
    canAssignRoles: boolean;
    passwordRequired: boolean;
};

export default function UserForm({ action, method, initial, roles, canAssignRoles, passwordRequired }: Props) {
    const form = useForm({ ...initial, password: '' });

    function toggleRole(id: number, checked: boolean) {
        const next = checked ? [...form.data.role_ids, id] : form.data.role_ids.filter((roleId) => roleId !== id);
        form.setData('role_ids', next);
    }

    function submit(event: FormEvent) {
        event.preventDefault();

        form.transform((data) => (data.password === '' ? { ...data, password: null } : data));

        if (method === 'post') {
            form.post(action);
        } else {
            form.put(action);
        }
    }

    return (
        <Card className="max-w-xl p-6">
            <form onSubmit={submit} className="flex flex-col gap-4">
                <Field label="Nama" error={form.errors.name}>
                    <TextInput value={form.data.name} onChange={(event) => form.setData('name', event.target.value)} />
                </Field>
                <Field label="Email" error={form.errors.email}>
                    <TextInput
                        type="email"
                        value={form.data.email}
                        onChange={(event) => form.setData('email', event.target.value)}
                    />
                </Field>
                <Field
                    label={passwordRequired ? 'Password' : 'Password baru'}
                    error={form.errors.password}
                    hint={passwordRequired ? undefined : 'Kosongkan jika tidak ingin mengubah password.'}
                >
                    <TextInput
                        type="password"
                        autoComplete="new-password"
                        value={form.data.password}
                        onChange={(event) => form.setData('password', event.target.value)}
                    />
                </Field>
                <Checkbox
                    label="Wajib ganti password saat login berikutnya"
                    checked={form.data.must_change_password}
                    onChange={(event) => form.setData('must_change_password', event.target.checked)}
                />

                {canAssignRoles && (
                    <fieldset className="flex flex-col gap-2">
                        <legend className="mb-1 text-sm font-medium text-gray-700">Role</legend>
                        {roles.map((role) => (
                            <Checkbox
                                key={role.id}
                                label={role.name}
                                checked={form.data.role_ids.includes(role.id)}
                                onChange={(event) => toggleRole(role.id, event.target.checked)}
                            />
                        ))}
                        {form.errors.role_ids && <span className="text-xs text-red-600">{form.errors.role_ids}</span>}
                    </fieldset>
                )}

                <div className="flex items-center gap-2">
                    <Button type="submit" disabled={form.processing}>
                        Simpan
                    </Button>
                    <ButtonLink href="/users" variant="secondary">
                        Batal
                    </ButtonLink>
                </div>
            </form>
        </Card>
    );
}
