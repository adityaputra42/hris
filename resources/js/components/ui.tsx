import { Link } from '@inertiajs/react';
import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode } from 'react';

import type { PaginatorLink } from '@/types';

type ButtonVariant = 'primary' | 'secondary' | 'danger';

const buttonStyles: Record<ButtonVariant, string> = {
    primary: 'bg-primary-600 text-white hover:bg-primary-700 disabled:bg-primary-300',
    secondary: 'border border-gray-300 bg-white text-gray-700 hover:bg-gray-50 disabled:text-gray-400',
    danger: 'border border-red-200 bg-white text-red-700 hover:bg-red-50 disabled:text-red-300',
};

const buttonBase = 'inline-flex items-center justify-center rounded-md px-3 py-1.5 text-sm font-medium transition';

export function Button({
    variant = 'primary',
    className = '',
    ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant }) {
    return <button {...props} className={`${buttonBase} ${buttonStyles[variant]} ${className}`} />;
}

export function ButtonLink({
    href,
    variant = 'primary',
    children,
}: {
    href: string;
    variant?: ButtonVariant;
    children: ReactNode;
}) {
    return (
        <Link href={href} className={`${buttonBase} ${buttonStyles[variant]}`}>
            {children}
        </Link>
    );
}

export function Card({ children, className = '' }: { children: ReactNode; className?: string }) {
    return <div className={`rounded-lg border border-gray-200 bg-white shadow-sm ${className}`}>{children}</div>;
}

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: string;
    actions?: ReactNode;
}) {
    return (
        <div className="mb-6 flex items-start justify-between gap-4">
            <div>
                <h1 className="text-xl font-semibold text-gray-900">{title}</h1>
                {description && <p className="mt-1 text-sm text-gray-500">{description}</p>}
            </div>
            {actions && <div className="flex items-center gap-2">{actions}</div>}
        </div>
    );
}

export function Field({
    label,
    error,
    hint,
    children,
}: {
    label: string;
    error?: string;
    hint?: string;
    children: ReactNode;
}) {
    return (
        <label className="block">
            <span className="mb-1 block text-sm font-medium text-gray-700">{label}</span>
            {children}
            {hint && !error && <span className="mt-1 block text-xs text-gray-500">{hint}</span>}
            {error && <span className="mt-1 block text-xs text-red-600">{error}</span>}
        </label>
    );
}

export function TextInput({ className = '', ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return (
        <input
            {...props}
            className={`w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm focus:border-primary-600 focus:ring-1 focus:ring-primary-600 focus:outline-none disabled:bg-gray-50 ${className}`}
        />
    );
}

export function Checkbox({ label, ...props }: Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> & { label: string }) {
    return (
        <label className="flex items-center gap-2 text-sm text-gray-700">
            <input type="checkbox" {...props} className="size-4 rounded border-gray-300 text-primary-600" />
            {label}
        </label>
    );
}

export function Badge({ children, tone = 'gray' }: { children: ReactNode; tone?: 'gray' | 'green' | 'red' | 'blue' }) {
    const tones = {
        gray: 'bg-gray-100 text-gray-700',
        blue: 'bg-primary-100 text-primary-800',
        green: 'bg-green-100 text-green-800',
        red: 'bg-red-100 text-red-700',
    };

    return (
        <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${tones[tone]}`}>{children}</span>
    );
}

function linkLabel(label: string): string {
    if (label.includes('Previous')) {
        return 'Sebelumnya';
    }

    if (label.includes('Next')) {
        return 'Berikutnya';
    }

    return label;
}

export function Pagination({ links }: { links: PaginatorLink[] }) {
    if (links.length <= 3) {
        return null;
    }

    return (
        <nav className="flex flex-wrap items-center gap-1 p-3">
            {links.map((link, index) =>
                link.url === null ? (
                    <span key={index} className="px-2 py-1 text-sm text-gray-400">
                        {linkLabel(link.label)}
                    </span>
                ) : (
                    <Link
                        key={index}
                        href={link.url}
                        preserveScroll
                        className={`rounded-md px-2 py-1 text-sm ${
                            link.active ? 'bg-primary-600 text-white' : 'text-gray-700 hover:bg-gray-100'
                        }`}
                    >
                        {linkLabel(link.label)}
                    </Link>
                ),
            )}
        </nav>
    );
}

export function OptionSelect({
    value,
    options,
    onChange,
    disabled,
    placeholder = '-',
}: {
    value: number | string | null;
    options: { value: number | string; label: string }[];
    onChange: (value: number | string | null) => void;
    disabled?: boolean;
    placeholder?: string;
}) {
    return (
        <select
            disabled={disabled}
            value={value === null ? '' : String(value)}
            onChange={(event) => {
                const chosen = options.find((option) => String(option.value) === event.target.value);
                onChange(chosen === undefined ? null : chosen.value);
            }}
            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm text-gray-900 shadow-sm focus:border-primary-600 focus:ring-1 focus:ring-primary-600 focus:outline-none disabled:bg-gray-50"
        >
            <option value="">{placeholder}</option>
            {options.map((option) => (
                <option key={option.value} value={option.value}>
                    {option.label}
                </option>
            ))}
        </select>
    );
}
