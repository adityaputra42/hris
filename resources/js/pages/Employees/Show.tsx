import { Head, router, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Badge, Button, ButtonLink, Card, Checkbox, Field, OptionSelect, PageHeader, TextInput } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { MasterOption } from '@/types/master';

type Profile = {
    id: number;
    employee_number: string;
    full_name: string;
    email: string | null;
    phone: string | null;
    birth_place: string | null;
    birth_date: string | null;
    gender: string | null;
    marital_status: string | null;
    religion: string | null;
    status: string;
    join_date: string;
    probation_end_date: string | null;
    termination_date: string | null;
    termination_reason: string | null;
    branch: string;
    department: string;
    position: string;
    employment_type: string;
    manager: string;
    national_id?: string | null;
    tax_id?: string | null;
    bpjs_employment_no?: string | null;
    bpjs_health_no?: string | null;
};

type BankAccount = {
    id: number;
    bank_name: string;
    account_number: string;
    account_holder: string;
    branch_name: string | null;
    is_primary: boolean;
};

type Contact = {
    id: number;
    name: string;
    relationship: string;
    phone: string;
    address: string | null;
    is_primary: boolean;
};

type History = {
    id: number;
    change_type: string;
    effective_date: string;
    department: string;
    position: string;
    branch: string;
    employment_type: string;
    manager: string;
    status: string | null;
    reason: string | null;
};

type Options = {
    branches: MasterOption[];
    departments: MasterOption[];
    positions: MasterOption[];
    types: MasterOption[];
    managers: MasterOption[];
    statuses: MasterOption[];
};

type Current = {
    branch_id: number | null;
    department_id: number | null;
    position_id: number | null;
    employment_type_id: number | null;
    manager_id: number | null;
    employment_status: string;
};

type Props = {
    employee: Profile;
    abilities: { update: boolean; terminate: boolean; sensitive: boolean; history: boolean };
    bankAccounts?: BankAccount[] | null;
    contacts: Contact[] | null;
    histories?: History[] | null;
    options?: Options;
    current?: Current;
};

const changeTypes: MasterOption[] = [
    { value: 'promotion', label: 'Promosi' },
    { value: 'transfer', label: 'Mutasi' },
    { value: 'status_change', label: 'Perubahan status' },
    { value: 'manager_change', label: 'Pergantian atasan' },
    { value: 'correction', label: 'Koreksi data' },
];

const terminationTypes: MasterOption[] = [
    { value: 'resigned', label: 'Mengundurkan diri' },
    { value: 'terminated', label: 'Diberhentikan' },
    { value: 'contract_ended', label: 'Kontrak berakhir' },
    { value: 'retired', label: 'Pensiun' },
];

const today = (): string => new Date().toISOString().slice(0, 10);
const day = (value: string | null): string => (value === null ? '-' : value.slice(0, 10));
const text = (value: string | null | undefined): string =>
    value === null || value === undefined || value === '' ? '-' : value;

function Info({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <dt className="text-xs text-gray-500">{label}</dt>
            <dd className="mt-0.5 text-sm text-gray-900">{value}</dd>
        </div>
    );
}

function Section({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
    return (
        <Card className="mb-6">
            <div className="flex items-center justify-between border-b border-gray-200 px-5 py-3">
                <h2 className="text-sm font-semibold text-gray-900">{title}</h2>
                {action}
            </div>
            <div className="p-5">{children}</div>
        </Card>
    );
}

function AssignmentForm({ employeeId, options, current }: { employeeId: number; options: Options; current: Current }) {
    const form = useForm({
        change_type: 'transfer' as string,
        effective_date: today(),
        employment_status: current.employment_status,
        branch_id: current.branch_id,
        department_id: current.department_id,
        position_id: current.position_id,
        employment_type_id: current.employment_type_id,
        manager_id: current.manager_id,
        reason: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, reason: data.reason === '' ? null : data.reason }));
        form.post(`/employees/${employeeId}/assignments`, { preserveScroll: true });
    }

    return (
        <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
            <Field label="Jenis perubahan" error={form.errors.change_type}>
                <OptionSelect
                    value={form.data.change_type}
                    options={changeTypes}
                    onChange={(value) => form.setData('change_type', String(value ?? ''))}
                />
            </Field>
            <Field label="Tanggal efektif" error={form.errors.effective_date}>
                <TextInput
                    type="date"
                    value={form.data.effective_date}
                    onChange={(event) => form.setData('effective_date', event.target.value)}
                />
            </Field>
            <Field label="Status" error={form.errors.employment_status}>
                <OptionSelect
                    value={form.data.employment_status}
                    options={options.statuses}
                    onChange={(value) => form.setData('employment_status', String(value ?? ''))}
                />
            </Field>
            <Field label="Cabang" error={form.errors.branch_id}>
                <OptionSelect
                    value={form.data.branch_id}
                    options={options.branches}
                    onChange={(value) => form.setData('branch_id', value === null ? null : Number(value))}
                />
            </Field>
            <Field label="Departemen" error={form.errors.department_id}>
                <OptionSelect
                    value={form.data.department_id}
                    options={options.departments}
                    onChange={(value) => form.setData('department_id', value === null ? null : Number(value))}
                />
            </Field>
            <Field label="Jabatan" error={form.errors.position_id}>
                <OptionSelect
                    value={form.data.position_id}
                    options={options.positions}
                    onChange={(value) => form.setData('position_id', value === null ? null : Number(value))}
                />
            </Field>
            <Field label="Tipe kepegawaian" error={form.errors.employment_type_id}>
                <OptionSelect
                    value={form.data.employment_type_id}
                    options={options.types}
                    onChange={(value) => form.setData('employment_type_id', value === null ? null : Number(value))}
                />
            </Field>
            <Field label="Atasan langsung" error={form.errors.manager_id}>
                <OptionSelect
                    value={form.data.manager_id}
                    options={options.managers.filter((option) => option.value !== employeeId)}
                    onChange={(value) => form.setData('manager_id', value === null ? null : Number(value))}
                />
            </Field>
            <div className="sm:col-span-2">
                <Field label="Alasan" error={form.errors.reason}>
                    <TextInput
                        value={form.data.reason}
                        onChange={(event) => form.setData('reason', event.target.value)}
                    />
                </Field>
            </div>
            <div className="sm:col-span-2">
                <Button type="submit" disabled={form.processing}>
                    Simpan perubahan
                </Button>
            </div>
        </form>
    );
}

function TerminationForm({ employeeId }: { employeeId: number }) {
    const form = useForm({ type: 'resigned' as string, termination_date: today(), reason: '' });

    function submit(event: FormEvent) {
        event.preventDefault();

        if (!window.confirm('Terminasi karyawan ini? Akun loginnya akan dinonaktifkan.')) {
            return;
        }

        form.transform((data) => ({ ...data, reason: data.reason === '' ? null : data.reason }));
        form.post(`/employees/${employeeId}/termination`, { preserveScroll: true });
    }

    return (
        <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
            <Field label="Jenis terminasi" error={form.errors.type}>
                <OptionSelect
                    value={form.data.type}
                    options={terminationTypes}
                    onChange={(value) => form.setData('type', String(value ?? ''))}
                />
            </Field>
            <Field label="Tanggal terminasi" error={form.errors.termination_date}>
                <TextInput
                    type="date"
                    value={form.data.termination_date}
                    onChange={(event) => form.setData('termination_date', event.target.value)}
                />
            </Field>
            <div className="sm:col-span-2">
                <Field label="Alasan" error={form.errors.reason}>
                    <TextInput
                        value={form.data.reason}
                        onChange={(event) => form.setData('reason', event.target.value)}
                    />
                </Field>
            </div>
            <div className="sm:col-span-2">
                <Button type="submit" variant="danger" disabled={form.processing}>
                    Terminasi karyawan
                </Button>
            </div>
        </form>
    );
}

function BankForm({ employeeId }: { employeeId: number }) {
    const form = useForm({ bank_name: '', account_number: '', account_holder: '', branch_name: '', is_primary: false });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, branch_name: data.branch_name === '' ? null : data.branch_name }));
        form.post(`/employees/${employeeId}/bank-accounts`, { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <form onSubmit={submit} className="mt-4 grid gap-3 border-t border-gray-100 pt-4 sm:grid-cols-2">
            <Field label="Bank" error={form.errors.bank_name}>
                <TextInput
                    value={form.data.bank_name}
                    onChange={(event) => form.setData('bank_name', event.target.value)}
                />
            </Field>
            <Field label="Nomor rekening" error={form.errors.account_number}>
                <TextInput
                    value={form.data.account_number}
                    onChange={(event) => form.setData('account_number', event.target.value)}
                />
            </Field>
            <Field label="Atas nama" error={form.errors.account_holder}>
                <TextInput
                    value={form.data.account_holder}
                    onChange={(event) => form.setData('account_holder', event.target.value)}
                />
            </Field>
            <Field label="Cabang bank" error={form.errors.branch_name}>
                <TextInput
                    value={form.data.branch_name}
                    onChange={(event) => form.setData('branch_name', event.target.value)}
                />
            </Field>
            <Checkbox
                label="Rekening utama"
                checked={form.data.is_primary}
                onChange={(event) => form.setData('is_primary', event.target.checked)}
            />
            <div className="sm:col-span-2">
                <Button type="submit" variant="secondary" disabled={form.processing}>
                    Tambah rekening
                </Button>
            </div>
        </form>
    );
}

function ContactForm({ employeeId }: { employeeId: number }) {
    const form = useForm({ name: '', relationship: '', phone: '', address: '', is_primary: false });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, address: data.address === '' ? null : data.address }));
        form.post(`/employees/${employeeId}/emergency-contacts`, {
            preserveScroll: true,
            onSuccess: () => form.reset(),
        });
    }

    return (
        <form onSubmit={submit} className="mt-4 grid gap-3 border-t border-gray-100 pt-4 sm:grid-cols-2">
            <Field label="Nama" error={form.errors.name}>
                <TextInput value={form.data.name} onChange={(event) => form.setData('name', event.target.value)} />
            </Field>
            <Field label="Hubungan" error={form.errors.relationship}>
                <TextInput
                    value={form.data.relationship}
                    onChange={(event) => form.setData('relationship', event.target.value)}
                />
            </Field>
            <Field label="Telepon" error={form.errors.phone}>
                <TextInput value={form.data.phone} onChange={(event) => form.setData('phone', event.target.value)} />
            </Field>
            <Field label="Alamat" error={form.errors.address}>
                <TextInput
                    value={form.data.address}
                    onChange={(event) => form.setData('address', event.target.value)}
                />
            </Field>
            <Checkbox
                label="Kontak utama"
                checked={form.data.is_primary}
                onChange={(event) => form.setData('is_primary', event.target.checked)}
            />
            <div className="sm:col-span-2">
                <Button type="submit" variant="secondary" disabled={form.processing}>
                    Tambah kontak
                </Button>
            </div>
        </form>
    );
}

export default function Show({ employee, abilities, bankAccounts, contacts, histories, options, current }: Props) {
    const ended = employee.status === 'resigned' || employee.status === 'terminated';

    function remove(url: string, question: string) {
        if (window.confirm(question)) {
            router.delete(url, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title={employee.full_name} />
            <PageHeader
                title={employee.full_name}
                description={`${employee.employee_number} · ${employee.position || 'Tanpa jabatan'}`}
                actions={
                    <>
                        <Badge tone={ended ? 'red' : 'green'}>{employee.status}</Badge>
                        {abilities.update && <ButtonLink href={`/employees/${employee.id}/edit`}>Ubah data</ButtonLink>}
                        <ButtonLink href="/employees" variant="secondary">
                            Kembali
                        </ButtonLink>
                    </>
                }
            />

            <Section title="Data pribadi">
                <dl className="grid gap-4 sm:grid-cols-3">
                    <Info label="Email" value={text(employee.email)} />
                    <Info label="Telepon" value={text(employee.phone)} />
                    <Info label="Tempat lahir" value={text(employee.birth_place)} />
                    <Info label="Tanggal lahir" value={day(employee.birth_date)} />
                    <Info label="Jenis kelamin" value={text(employee.gender)} />
                    <Info label="Status pernikahan" value={text(employee.marital_status)} />
                    <Info label="Agama" value={text(employee.religion)} />
                    {abilities.sensitive && (
                        <>
                            <Info label="NIK" value={text(employee.national_id)} />
                            <Info label="NPWP" value={text(employee.tax_id)} />
                            <Info label="BPJS Ketenagakerjaan" value={text(employee.bpjs_employment_no)} />
                            <Info label="BPJS Kesehatan" value={text(employee.bpjs_health_no)} />
                        </>
                    )}
                </dl>
            </Section>

            <Section title="Kepegawaian">
                <dl className="grid gap-4 sm:grid-cols-3">
                    <Info label="Cabang" value={text(employee.branch)} />
                    <Info label="Departemen" value={text(employee.department)} />
                    <Info label="Jabatan" value={text(employee.position)} />
                    <Info label="Tipe kepegawaian" value={text(employee.employment_type)} />
                    <Info label="Atasan langsung" value={text(employee.manager)} />
                    <Info label="Tanggal bergabung" value={day(employee.join_date)} />
                    <Info label="Akhir masa percobaan" value={day(employee.probation_end_date)} />
                    {ended && <Info label="Tanggal terminasi" value={day(employee.termination_date)} />}
                    {ended && <Info label="Alasan terminasi" value={text(employee.termination_reason)} />}
                </dl>

                {abilities.update && !ended && options && current && (
                    <details className="mt-5 border-t border-gray-100 pt-4">
                        <summary className="cursor-pointer text-sm font-medium text-primary-700">
                            Catat perubahan kepegawaian
                        </summary>
                        <div className="mt-4">
                            <AssignmentForm employeeId={employee.id} options={options} current={current} />
                        </div>
                    </details>
                )}
            </Section>

            {abilities.history && (
                <Section title="Riwayat kepegawaian">
                    <div className="overflow-x-auto">
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs text-gray-500 uppercase">
                                <tr>
                                    <th className="py-2 pr-4">Tanggal efektif</th>
                                    <th className="py-2 pr-4">Jenis</th>
                                    <th className="py-2 pr-4">Departemen</th>
                                    <th className="py-2 pr-4">Jabatan</th>
                                    <th className="py-2 pr-4">Atasan</th>
                                    <th className="py-2 pr-4">Alasan</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-100">
                                {(histories ?? []).map((history) => (
                                    <tr key={history.id}>
                                        <td className="py-2 pr-4 whitespace-nowrap">{day(history.effective_date)}</td>
                                        <td className="py-2 pr-4">{history.change_type}</td>
                                        <td className="py-2 pr-4">{text(history.department)}</td>
                                        <td className="py-2 pr-4">{text(history.position)}</td>
                                        <td className="py-2 pr-4">{text(history.manager)}</td>
                                        <td className="py-2 pr-4">{text(history.reason)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </Section>
            )}

            {abilities.sensitive && bankAccounts !== undefined && (
                <Section title="Rekening bank">
                    <ul className="divide-y divide-gray-100">
                        {(bankAccounts ?? []).map((account) => (
                            <li key={account.id} className="flex items-center justify-between py-2 text-sm">
                                <div>
                                    <span className="font-medium">{account.bank_name}</span> · {account.account_number}{' '}
                                    · {account.account_holder}
                                    {account.is_primary && (
                                        <span className="ml-2">
                                            <Badge tone="blue">Utama</Badge>
                                        </span>
                                    )}
                                </div>
                                {abilities.update && (
                                    <button
                                        type="button"
                                        className="text-red-700 hover:underline"
                                        onClick={() => remove(`/bank-accounts/${account.id}`, 'Hapus rekening ini?')}
                                    >
                                        Hapus
                                    </button>
                                )}
                            </li>
                        ))}
                        {(bankAccounts ?? []).length === 0 && (
                            <li className="py-2 text-sm text-gray-500">Belum ada rekening.</li>
                        )}
                    </ul>
                    {abilities.update && <BankForm employeeId={employee.id} />}
                </Section>
            )}

            <Section title="Kontak darurat">
                <ul className="divide-y divide-gray-100">
                    {(contacts ?? []).map((contact) => (
                        <li key={contact.id} className="flex items-center justify-between py-2 text-sm">
                            <div>
                                <span className="font-medium">{contact.name}</span> ({contact.relationship}) ·{' '}
                                {contact.phone}
                                {contact.is_primary && (
                                    <span className="ml-2">
                                        <Badge tone="blue">Utama</Badge>
                                    </span>
                                )}
                            </div>
                            {abilities.update && (
                                <button
                                    type="button"
                                    className="text-red-700 hover:underline"
                                    onClick={() => remove(`/emergency-contacts/${contact.id}`, 'Hapus kontak ini?')}
                                >
                                    Hapus
                                </button>
                            )}
                        </li>
                    ))}
                    {(contacts ?? []).length === 0 && (
                        <li className="py-2 text-sm text-gray-500">Belum ada kontak darurat.</li>
                    )}
                </ul>
                {abilities.update && <ContactForm employeeId={employee.id} />}
            </Section>

            {abilities.terminate && !ended && (
                <Section title="Terminasi">
                    <TerminationForm employeeId={employee.id} />
                </Section>
            )}
        </>
    );
}

Show.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>;
