import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { useCan } from '@/hooks/useCan';
import type { SharedProps } from '@/types';

type NavItem = {
    label: string;
    href: string;
    permission?: string;
};

const navigation: NavItem[] = [
    { label: 'Dashboard', href: '/dashboard' },
    { label: 'Pengguna', href: '/users', permission: 'user.view' },
    { label: 'Role & Akses', href: '/roles', permission: 'role.view' },
];

export default function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const can = useCan();
    const { name, auth } = page.props;
    const toast = page.flash?.toast;

    const items = navigation.filter((item) => item.permission === undefined || can(item.permission));

    return (
        <div className="flex min-h-screen bg-gray-50 text-gray-900">
            <aside className="hidden w-60 shrink-0 flex-col border-r border-gray-200 bg-white md:flex">
                <div className="border-b border-gray-200 px-5 py-4 text-base font-semibold">{name}</div>
                <nav className="flex flex-1 flex-col gap-1 p-3">
                    {items.map((item) => {
                        const active = page.url === item.href || page.url.startsWith(`${item.href}/`);

                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`rounded-md px-3 py-2 text-sm font-medium ${
                                    active ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'
                                }`}
                            >
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="flex items-center justify-between border-b border-gray-200 bg-white px-6 py-3">
                    <span className="text-sm text-gray-500 md:hidden">{name}</span>
                    <div className="ml-auto flex items-center gap-4 text-sm">
                        <Link href="/password" className="text-gray-700 hover:text-gray-900">
                            {auth.user?.name}
                        </Link>
                        <Link href="/logout" method="post" as="button" className="text-gray-500 hover:text-gray-900">
                            Keluar
                        </Link>
                    </div>
                </header>

                <main className="flex-1 p-6">
                    {typeof toast === 'string' && (
                        <div role="status" className="mb-4 rounded-md bg-green-50 px-4 py-2 text-sm text-green-800">
                            {toast}
                        </div>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
