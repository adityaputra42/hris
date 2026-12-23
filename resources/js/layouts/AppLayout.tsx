import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { useCan } from '@/hooks/useCan';
import type { SharedProps } from '@/types';

type NavItem = {
    label: string;
    href: string;
    permission?: string;
};

type NavSection = {
    title?: string;
    items: NavItem[];
};

const navigation: NavSection[] = [
    { items: [{ label: 'Dashboard', href: '/dashboard' }] },
    {
        title: 'Absensi',
        items: [
            { label: 'Absensi Saya', href: '/attendance', permission: 'attendance.clock' },
            { label: 'Rekap Absensi', href: '/attendance/records', permission: 'attendance.view' },
            { label: 'Shift', href: '/shifts', permission: 'shift.view' },
            { label: 'Jadwal Shift', href: '/shift-assignments', permission: 'schedule.view' },
        ],
    },
    {
        title: 'Karyawan',
        items: [{ label: 'Data Karyawan', href: '/employees', permission: 'employee.view' }],
    },
    {
        title: 'Organisasi',
        items: [
            { label: 'Perusahaan', href: '/company/edit', permission: 'company.view' },
            { label: 'Cabang', href: '/branches', permission: 'branch.view' },
            { label: 'Departemen', href: '/departments', permission: 'department.view' },
            { label: 'Jabatan', href: '/positions', permission: 'position.view' },
            { label: 'Tipe Kepegawaian', href: '/employment-types', permission: 'employment_type.view' },
        ],
    },
    {
        title: 'Sistem',
        items: [
            { label: 'Pengguna', href: '/users', permission: 'user.view' },
            { label: 'Role & Akses', href: '/roles', permission: 'role.view' },
            { label: 'Audit Log', href: '/audit-logs', permission: 'audit_log.view' },
        ],
    },
];

export default function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const can = useCan();
    const { name, auth } = page.props;
    const toast = page.flash?.toast;

    const sections = navigation
        .map((section) => ({
            ...section,
            items: section.items.filter((item) => item.permission === undefined || can(item.permission)),
        }))
        .filter((section) => section.items.length > 0);

    return (
        <div className="flex min-h-screen bg-gray-50 text-gray-900">
            <aside className="hidden w-60 shrink-0 flex-col border-r border-gray-200 bg-white md:flex">
                <div className="border-b border-gray-200 px-5 py-4 text-base font-semibold text-primary-700">
                    {name}
                </div>
                <nav className="flex flex-1 flex-col gap-4 overflow-y-auto p-3">
                    {sections.map((section, index) => (
                        <div key={section.title ?? index} className="flex flex-col gap-1">
                            {section.title && (
                                <div className="px-3 pb-1 text-xs font-semibold tracking-wide text-gray-400 uppercase">
                                    {section.title}
                                </div>
                            )}
                            {section.items.map((item) => {
                                const active = page.url === item.href || page.url.startsWith(`${item.href}/`);

                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className={`rounded-md px-3 py-2 text-sm font-medium ${
                                            active ? 'bg-primary-600 text-white' : 'text-gray-700 hover:bg-primary-50'
                                        }`}
                                    >
                                        {item.label}
                                    </Link>
                                );
                            })}
                        </div>
                    ))}
                </nav>
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="flex items-center justify-between border-b border-gray-200 bg-white px-6 py-3">
                    <span className="text-sm text-gray-500 md:hidden">{name}</span>
                    <div className="ml-auto flex items-center gap-4 text-sm">
                        <Link href="/password" className="text-gray-700 hover:text-primary-700">
                            {auth.user?.name}
                        </Link>
                        <Link href="/logout" method="post" as="button" className="text-gray-500 hover:text-primary-700">
                            Keluar
                        </Link>
                    </div>
                </header>

                <main className="flex-1 p-6">
                    {typeof toast === 'string' && (
                        <div role="status" className="mb-4 rounded-md bg-primary-50 px-4 py-2 text-sm text-primary-800">
                            {toast}
                        </div>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
