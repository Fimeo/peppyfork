import { Link, usePage } from '@inertiajs/react';
import { useEffect, type ReactNode } from 'react';

import { useFeatures } from './features';
import type { BoxTheme, Feature, Paginated } from './types';

const paths: Record<string, string> = {
    home: 'M3 10.5 12 3l9 7.5V21a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1z',
    calendar: 'M7 2v3M17 2v3M3 9h18M5 5h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2z',
    dumbbell: 'M6 5v14M18 5v14M3 8v8M21 8v8M6 12h12',
    users: 'M16 19v-1a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v1M9 10a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM22 19v-1a4 4 0 0 0-3-3.87M16 4.13a3 3 0 0 1 0 5.75',
    card: 'M2 7a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2zM2 10h20M6 15h4',
    tag: 'M20.6 13.4 13.4 20.6a2 2 0 0 1-2.8 0L3 13V3h10l7.6 7.6a2 2 0 0 1 0 2.8zM7.5 7.5h.01',
    bag: 'M6 7h12l1 14H5zM9 7V5a3 3 0 0 1 6 0v2',
    mail: 'M3 6h18v12H3zM3 6l9 7 9-7',
    megaphone: 'M3 11v2a1 1 0 0 0 1 1h2l5 4V6L6 10H4a1 1 0 0 0-1 1zM15 8a5 5 0 0 1 0 8M18 5a9 9 0 0 1 0 14',
    bell: 'M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.3 21a1.94 1.94 0 0 0 3.4 0',
    team: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1',
    clock: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM12 6v6l4 2',
    history: 'M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3 3',
    settings:
        'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z',
    user: 'M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z',
    logout: 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9',
    plus: 'M12 5v14M5 12h14',
    eye: 'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
    board: 'M3 4h18v12H3zM8 20h8M12 16v4',
    x: 'M18 6 6 18M6 6l12 12',
    qr: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h3v3h-3zM18 18h3v3h-3zM14 20h2M20 14v2',
    pin: 'M12 22s7-6.5 7-12a7 7 0 0 0-14 0c0 5.5 7 12 7 12zM12 12a2 2 0 1 0 0-4 2 2 0 0 0 0 4z',
    chevronLeft: 'M15 18l-6-6 6-6',
    chevronRight: 'M9 18l6-6-6-6',
    check: 'M20 6 9 17l-5-5',
    menu: 'M3 6h18M3 12h18M3 18h18',
    search: 'M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16zM21 21l-4.35-4.35',
    help: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01',
    alert: 'M12 9v4M12 17h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z',
    trash: 'M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6',
    edit: 'M12 20h9M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4z',
    download: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
    send: 'M22 2 11 13M22 2l-7 20-4-9-9-4z',
    lock: 'M5 11h14v10H5zM8 11V7a4 4 0 0 1 8 0v4',
    euro: 'M18 7a7 7 0 1 0 0 10M4 10h10M4 14h10',
    pause: 'M6 4h4v16H6zM14 4h4v16h-4z',
    play: 'M5 3l14 9-14 9z',
    more: 'M12 13a1 1 0 1 0 0-2 1 1 0 0 0 0 2zM19 13a1 1 0 1 0 0-2 1 1 0 0 0 0 2zM5 13a1 1 0 1 0 0-2 1 1 0 0 0 0 2z',
    trophy: 'M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0zM7 6H4v2a3 3 0 0 0 3 3M17 6h3v2a3 3 0 0 1-3 3',
    copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
    grip: 'M9 5h.01M9 12h.01M9 19h.01M15 5h.01M15 12h.01M15 19h.01',
    arrowUp: 'M12 19V5M5 12l7-7 7 7',
    arrowDown: 'M12 5v14M19 12l-7 7-7-7',
    image: 'M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1zM3 16l5-5 5 5M13 14l3-3 5 5M15.5 8.5h.01',
    chart: 'M3 3v18h18M7 15l4-4 3 3 5-6',
    box: 'M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16zM3.3 7 12 12l8.7-5M12 22V12',
};

export function Icon({ name, className = 'size-5' }: { name: keyof typeof paths | string; className?: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
            className={className}
            aria-hidden
        >
            <path d={paths[name] ?? paths.box} />
        </svg>
    );
}

export function PageHeader({ title, subtitle, actions }: { title: string; subtitle?: ReactNode; actions?: ReactNode }) {
    return (
        <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
            <div className="min-w-0">
                <h1 className="h-display text-3xl sm:text-4xl">{title}</h1>
                {subtitle && <p className="mt-1 text-sm text-muted">{subtitle}</p>}
            </div>
            {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
        </div>
    );
}

export function Card({
    title,
    actions,
    children,
    className = '',
    padded = true,
}: {
    title?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
    className?: string;
    padded?: boolean;
}) {
    return (
        <section className={`card ${className}`}>
            {(title || actions) && (
                <header className="flex flex-wrap items-center justify-between gap-2 border-b border-line px-4 py-3">
                    <h2 className="h-display text-lg tracking-wide">{title}</h2>
                    {actions}
                </header>
            )}
            <div className={padded ? 'p-4' : ''}>{children}</div>
        </section>
    );
}

export function Stat({
    label,
    value,
    hint,
    tone,
}: {
    label: string;
    value: ReactNode;
    hint?: ReactNode;
    tone?: 'volt' | 'danger' | 'warn';
}) {
    const color =
        tone === 'volt' ? 'text-volt-text' : tone === 'danger' ? 'text-danger' : tone === 'warn' ? 'text-warn' : '';
    return (
        <div className="card p-4">
            <div className="label">{label}</div>
            <div className={`h-display text-3xl ${color}`}>{value}</div>
            {hint && <div className="mt-1 text-xs text-muted">{hint}</div>}
        </div>
    );
}

const tones: Record<string, string> = {
    volt: 'bg-volt/15 text-volt-text',
    ok: 'bg-ok/15 text-ok',
    danger: 'bg-danger/15 text-danger',
    warn: 'bg-warn/15 text-warn',
    info: 'bg-info/15 text-info',
    muted: 'bg-surface-3 text-muted',
};

export function Badge({ tone = 'muted', children }: { tone?: keyof typeof tones | string; children: ReactNode }) {
    return (
        <span
            className={`inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-semibold whitespace-nowrap ${tones[tone] ?? tones.muted}`}
        >
            {children}
        </span>
    );
}

export const statusTone: Record<string, string> = {
    active: 'ok',
    paid: 'ok',
    booked: 'ok',
    present: 'ok',
    sent: 'ok',
    pending: 'warn',
    paused: 'info',
    waitlist: 'info',
    queued: 'info',
    past_due: 'danger',
    failed: 'danger',
    absent: 'danger',
    late_cancel: 'danger',
    cancelled: 'muted',
    expired: 'muted',
    refunded: 'muted',
};

export function Field({
    label,
    error,
    children,
    hint,
    className = '',
}: {
    label?: string;
    error?: string;
    children: ReactNode;
    hint?: ReactNode;
    className?: string;
}) {
    return (
        <label className={`block ${className}`}>
            {label && <span className="label">{label}</span>}
            {children}
            {hint && !error && <span className="mt-1 block text-xs text-faint">{hint}</span>}
            {error && <span className="mt-1 block text-xs text-danger">{error}</span>}
        </label>
    );
}

export function Modal({
    open,
    onClose,
    title,
    children,
    wide,
}: {
    open: boolean;
    onClose: () => void;
    title: string;
    children: ReactNode;
    wide?: boolean | 'xl';
}) {
    useEffect(() => {
        if (!open) return;
        const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [open, onClose]);
    if (!open) return null;
    return (
        <div
            className="fixed inset-0 z-50 flex items-end justify-center bg-black/70 text-left font-normal whitespace-normal backdrop-blur-sm sm:items-center sm:p-4"
            onClick={onClose}
        >
            <div
                className={`card max-h-[92dvh] w-full overflow-y-auto rounded-b-none sm:rounded-2xl ${wide === 'xl' ? 'sm:max-w-5xl' : wide ? 'sm:max-w-3xl' : 'sm:max-w-lg'}`}
                onClick={(e) => e.stopPropagation()}
                role="dialog"
                aria-label={title}
            >
                <header className="sticky top-0 z-10 flex items-center justify-between border-b border-line bg-surface px-4 py-3">
                    <h2 className="h-display text-xl">{title}</h2>
                    <button className="btn btn-sm" onClick={onClose} aria-label="Fermer">
                        <Icon name="x" className="size-4" />
                    </button>
                </header>
                <div className="p-4 pb-[max(1.25rem,env(safe-area-inset-bottom))]">{children}</div>
            </div>
        </div>
    );
}

export function Empty({ children }: { children: ReactNode }) {
    return <div className="px-4 py-10 text-center text-sm text-muted">{children}</div>;
}

export function Pagination<T>({ page }: { page: Paginated<T> }) {
    if (page.last_page <= 1) return null;
    return (
        <div className="flex items-center justify-between gap-2 border-t border-line px-4 py-3 text-sm text-muted">
            <span>
                {page.from}–{page.to} sur {page.total}
            </span>
            <div className="flex gap-2">
                {page.prev_page_url ? (
                    <Link href={page.prev_page_url} preserveScroll className="btn btn-sm">
                        <Icon name="chevronLeft" className="size-4" />
                    </Link>
                ) : null}
                <span className="px-2 py-1">
                    {page.current_page} / {page.last_page}
                </span>
                {page.next_page_url ? (
                    <Link href={page.next_page_url} preserveScroll className="btn btn-sm">
                        <Icon name="chevronRight" className="size-4" />
                    </Link>
                ) : null}
            </div>
        </div>
    );
}

export function Avatar({ name, color, size = 'size-8' }: { name: string; color?: string; size?: string }) {
    const parts = name.trim().split(/\s+/);
    const letters = ((parts[0]?.[0] ?? '') + (parts[1]?.[0] ?? '')).toUpperCase();
    return (
        <span
            className={`${size} inline-flex shrink-0 items-center justify-center rounded-full text-[11px] font-bold text-volt-ink`}
            style={{ background: color || '#9a9aa2' }}
        >
            {letters || '?'}
        </span>
    );
}

export function Toggle({
    checked,
    onChange,
    label,
}: {
    checked: boolean;
    onChange: (v: boolean) => void;
    label?: ReactNode;
}) {
    return (
        <label className="flex cursor-pointer items-center justify-between gap-3 py-1.5">
            {label && <span className="text-sm">{label}</span>}
            <button
                type="button"
                role="switch"
                aria-checked={checked}
                onClick={() => onChange(!checked)}
                className={`relative h-6 w-11 shrink-0 rounded-full transition ${checked ? 'bg-volt' : 'bg-surface-3'}`}
            >
                <span
                    className={`absolute top-0.5 size-5 rounded-full bg-bg transition ${checked ? 'left-[22px]' : 'left-0.5'}`}
                />
            </button>
        </label>
    );
}

export const settingsTabs = [
    { key: 'box', href: '/parametres', label: 'La box' },
    { key: 'billing', href: '/parametres/facturation', label: 'Facturation & relances' },
    { key: 'features', href: '/parametres/fonctionnalites', label: 'Fonctionnalités' },
];

export const paymentTabs = [
    { key: 'payments', href: '/paiements', label: 'Paiements' },
    { key: 'invoices', href: '/factures', label: 'Factures & avoirs', feature: 'invoices' as Feature },
];

export function Tabs({
    tabs,
    current,
}: {
    tabs: { href: string; label: string; key: string; feature?: Feature }[];
    current: string;
}) {
    const has = useFeatures();
    const shown = tabs.filter((t) => !t.feature || has(t.feature));
    if (shown.length < 2) return null;
    return (
        <nav className="mb-4 flex gap-1 overflow-x-auto border-b border-line">
            {shown.map((t) => (
                <Link
                    key={t.key}
                    href={t.href}
                    className={`-mb-px border-b-2 px-3 py-2 text-sm font-semibold whitespace-nowrap ${t.key === current ? 'border-volt-text text-ink' : 'border-transparent text-muted hover:text-ink'}`}
                >
                    {t.label}
                </Link>
            ))}
        </nav>
    );
}

// applyTheme puts the box's colours on the page: the root view sets them on a full load, this
// keeps them right after the box changes them, without a reload...
// luminance follows WCAG: below about 0.18 a colour reads better with white text on it...
export function luminance(hex: string) {
    const n = parseInt(hex.slice(1), 16);
    const c = (v: number) => {
        const x = v / 255;
        return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
    };
    return 0.2126 * c((n >> 16) & 255) + 0.7152 * c((n >> 8) & 255) + 0.0722 * c(n & 255);
}

// readable darkens a colour until text in it reaches 4.5:1 on white, as the server does...
export function readable(hex: string) {
    const n = parseInt(hex.slice(1), 16);
    let [r, g, b] = [(n >> 16) & 255, (n >> 8) & 255, n & 255];
    for (;;) {
        const c = '#' + [r, g, b].map((v) => Math.floor(v).toString(16).padStart(2, '0')).join('');
        if (luminance(c) <= 0.183) return c;
        [r, g, b] = [r * 0.92, g * 0.92, b * 0.92];
    }
}

export function themeOf(primary: string, secondary: string): BoxTheme {
    return {
        primary,
        secondary: readable(secondary),
        primary_ink: luminance(primary) < 0.179 ? '#ffffff' : '#0b0b0c',
        primary_text: readable(primary),
    };
}

export function applyTheme(theme: BoxTheme | undefined) {
    if (!theme) return;
    const root = document.documentElement.style;
    root.setProperty('--color-volt', theme.primary);
    root.setProperty('--color-volt-ink', theme.primary_ink);
    root.setProperty('--color-volt-text', theme.primary_text);
    root.setProperty('--color-info', theme.secondary);
}

export function useBoxTheme() {
    const theme = usePage<{ theme?: BoxTheme }>().props.theme;
    useEffect(() => applyTheme(theme), [theme?.primary, theme?.primary_ink, theme?.primary_text, theme?.secondary]);
}
