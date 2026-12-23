import { Head, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, ButtonLink, Card, Checkbox, Field, PageHeader, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { MasterField, MasterResource, MasterValue } from '@/types/master';

type Props = {
    resource: MasterResource;
    action: string;
    method: 'post' | 'put';
    fields: MasterField[];
    values: Record<string, MasterValue>;
    readOnly: boolean;
};

const weekdays = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

const selectClass =
    'w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm focus:border-primary-600 focus:ring-1 focus:ring-primary-600 focus:outline-none disabled:bg-gray-50';

function initialValue(field: MasterField, value: MasterValue | undefined): MasterValue {
    if (value !== undefined && value !== null) {
        return value;
    }

    if (field.type === 'checkbox') {
        return false;
    }

    if (field.type === 'weekdays') {
        return [];
    }

    return field.type === 'select' ? null : '';
}

export default function Form({ resource, action, method, fields, values, readOnly }: Props) {
    const inputs = fields.filter((field) => field.type !== 'heading');
    const form = useForm<Record<string, MasterValue>>(
        Object.fromEntries(inputs.map((field) => [field.name, initialValue(field, values[field.name])])),
    );

    function submit(event: FormEvent) {
        event.preventDefault();

        form.transform((data) =>
            Object.fromEntries(
                inputs.map((field) => {
                    const value = data[field.name];

                    if (field.type === 'number') {
                        return [field.name, value === '' || value === null ? null : Number(value)];
                    }

                    return [field.name, value === '' ? null : value];
                }),
            ),
        );

        if (method === 'post') {
            form.post(action);
        } else {
            form.put(action);
        }
    }

    function input(field: MasterField): ReactNode {
        const value = form.data[field.name];

        switch (field.type) {
            case 'checkbox':
                return (
                    <Checkbox
                        label={field.label}
                        disabled={readOnly}
                        checked={value === true}
                        onChange={(event) => form.setData(field.name, event.target.checked)}
                    />
                );
            case 'textarea':
                return (
                    <Field label={field.label} error={form.errors[field.name]} hint={field.hint}>
                        <textarea
                            rows={3}
                            disabled={readOnly}
                            value={typeof value === 'string' ? value : ''}
                            onChange={(event) => form.setData(field.name, event.target.value)}
                            className={selectClass}
                        />
                    </Field>
                );
            case 'weekdays':
                return (
                    <fieldset>
                        <legend className="mb-1 text-sm font-medium text-gray-700">{field.label}</legend>
                        <div className="flex flex-wrap gap-3">
                            {weekdays.map((label, index) => {
                                const day = index + 1;
                                const selected = Array.isArray(value) ? value : [];

                                return (
                                    <Checkbox
                                        key={day}
                                        label={label}
                                        disabled={readOnly}
                                        checked={selected.includes(day)}
                                        onChange={(event) =>
                                            form.setData(
                                                field.name,
                                                event.target.checked
                                                    ? [...selected, day].sort((a, b) => a - b)
                                                    : selected.filter((item) => item !== day),
                                            )
                                        }
                                    />
                                );
                            })}
                        </div>
                        {form.errors[field.name] && (
                            <span className="mt-1 block text-xs text-red-600">{form.errors[field.name]}</span>
                        )}
                    </fieldset>
                );
            case 'heading':
                return (
                    <h2 className="border-b border-gray-200 pt-2 pb-1 text-sm font-semibold text-gray-900">
                        {field.label}
                    </h2>
                );
            case 'select':
                return (
                    <Field label={field.label} error={form.errors[field.name]} hint={field.hint}>
                        <select
                            disabled={readOnly}
                            value={value === null ? '' : String(value)}
                            onChange={(event) => {
                                const chosen = (field.options ?? []).find(
                                    (option) => String(option.value) === event.target.value,
                                );
                                form.setData(field.name, chosen === undefined ? null : chosen.value);
                            }}
                            className={selectClass}
                        >
                            <option value="">-</option>
                            {(field.options ?? []).map((option) => (
                                <option key={option.value} value={option.value}>
                                    {option.label}
                                </option>
                            ))}
                        </select>
                    </Field>
                );
            default:
                return (
                    <Field label={field.label} error={form.errors[field.name]} hint={field.hint}>
                        <TextInput
                            type={['number', 'date', 'time'].includes(field.type) ? field.type : 'text'}
                            disabled={readOnly}
                            value={
                                typeof value === 'string'
                                    ? field.type === 'date'
                                        ? value.slice(0, 10)
                                        : value
                                    : typeof value === 'number'
                                      ? value
                                      : ''
                            }
                            onChange={(event) => form.setData(field.name, event.target.value)}
                        />
                    </Field>
                );
        }
    }

    return (
        <>
            <Head title={resource.title} />
            <PageHeader title={method === 'post' ? `Tambah ${resource.singular}` : `Ubah ${resource.singular}`} />

            <Card className="max-w-xl p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    {fields.map((field, index) => (
                        <div key={`${field.name}-${index}`}>{input(field)}</div>
                    ))}

                    <div className="flex items-center gap-2">
                        {!readOnly && (
                            <Button type="submit" disabled={form.processing}>
                                Simpan
                            </Button>
                        )}
                        <ButtonLink
                            href={resource.path === '/company' ? '/dashboard' : resource.path}
                            variant="secondary"
                        >
                            {readOnly ? 'Kembali' : 'Batal'}
                        </ButtonLink>
                    </div>
                </form>
            </Card>
        </>
    );
}

Form.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
