import { Head, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, Card, Checkbox, Field, TextInput } from '@/components/ui';
import GuestLayout from '@/layouts/GuestLayout';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }

    return (
        <>
            <Head title="Masuk" />
            <h1 className="mb-6 text-center text-2xl font-semibold text-gray-900">HRIS</h1>
            <Card className="p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <Field label="Email" error={form.errors.email}>
                        <TextInput
                            type="email"
                            autoComplete="username"
                            autoFocus
                            value={form.data.email}
                            onChange={(event) => form.setData('email', event.target.value)}
                        />
                    </Field>
                    <Field label="Password" error={form.errors.password}>
                        <TextInput
                            type="password"
                            autoComplete="current-password"
                            value={form.data.password}
                            onChange={(event) => form.setData('password', event.target.value)}
                        />
                    </Field>
                    <Checkbox
                        label="Ingat saya"
                        checked={form.data.remember}
                        onChange={(event) => form.setData('remember', event.target.checked)}
                    />
                    <Button type="submit" disabled={form.processing}>
                        {form.processing ? 'Memproses...' : 'Masuk'}
                    </Button>
                </form>
            </Card>
        </>
    );
}

Login.layout = (page: ReactNode) => <GuestLayout>{page}</GuestLayout>;
