import { Head, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, Card, Field, PageHeader, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

type Props = {
    mustChange: boolean;
};

export default function Password({ mustChange }: Props) {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put('/password', { onFinish: () => form.reset() });
    }

    return (
        <>
            <Head title="Ubah Password" />
            <PageHeader title="Ubah Password" />

            {mustChange && (
                <div className="mb-4 max-w-md rounded-md bg-amber-50 px-4 py-2 text-sm text-amber-800">
                    Anda harus mengganti password sebelum melanjutkan.
                </div>
            )}

            <Card className="max-w-md p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <Field label="Password saat ini" error={form.errors.current_password}>
                        <TextInput
                            type="password"
                            autoComplete="current-password"
                            value={form.data.current_password}
                            onChange={(event) => form.setData('current_password', event.target.value)}
                        />
                    </Field>
                    <Field label="Password baru" error={form.errors.password}>
                        <TextInput
                            type="password"
                            autoComplete="new-password"
                            value={form.data.password}
                            onChange={(event) => form.setData('password', event.target.value)}
                        />
                    </Field>
                    <Field label="Konfirmasi password baru" error={form.errors.password_confirmation}>
                        <TextInput
                            type="password"
                            autoComplete="new-password"
                            value={form.data.password_confirmation}
                            onChange={(event) => form.setData('password_confirmation', event.target.value)}
                        />
                    </Field>
                    <Button type="submit" disabled={form.processing}>
                        Simpan
                    </Button>
                </form>
            </Card>
        </>
    );
}

Password.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
