import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import { useFeatures } from '@/lib/features';
import type { Feature, SharedProps } from '@/lib/types';
import { Icon, useBoxTheme } from '@/lib/ui';
import { ConfirmHost } from '@/lib/confirm';

const nav: { href: string; label: string; icon: string; match: string[]; checkin?: boolean; feature?: Feature }[] = [
    { href: '/espace', label: 'Planning', icon: 'calendar', match: ['/espace', '/espace/cours'] },
    { href: '/espace/checkin', label: 'Pointer', icon: 'qr', match: ['/espace/checkin'], checkin: true },
    { href: '/espace/performances', label: 'Perfs', icon: 'trophy', match: ['/espace/performances', '/espace/wods'], feature: 'performances' },
    { href: '/espace/actus', label: 'Actus', icon: 'megaphone', match: ['/espace/actus'], feature: 'feed' },
    { href: '/espace/galerie', label: 'Photos', icon: 'image', match: ['/espace/galerie'], feature: 'gallery' },
    { href: '/espace/formules', label: 'Formules', icon: 'tag', match: ['/espace/formules'], feature: 'online_sales' },
    { href: '/espace/compte', label: 'Compte & factures', icon: 'user', match: ['/espace/compte', '/espace/factures'] },
    { href: '/espace/aide', label: 'Aide', icon: 'help', match: ['/espace/aide'] },
];

// MemberLayout is the members' own space, phone first: a top bar and tabs at the bottom...
export default function MemberLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    useBoxTheme();
    const { auth, box, status } = page.props;
    const flash = page.flash as { toast?: string; error?: string } | undefined;
    const [toast, setToast] = useState<{ text: string; error?: boolean } | null>(null);
    const path = page.url.split('?')[0];
    const has = useFeatures();
    const tabs = nav
        .filter((n) => (!n.checkin || box?.checkin) && (!n.feature || has(n.feature)))
        .map((n) => (n.href === '/espace/compte' && !has('invoices') ? { ...n, label: 'Compte' } : n));
    // On phones: up to four tabs and "Plus", with check-in as the round button in the middle when the box uses it.
    const others = tabs.filter((t) => !t.checkin).map((t) => t.href);
    const main = box?.checkin ? [...others.slice(0, 2), '/espace/checkin', ...others.slice(2, 3)] : others.slice(0, 4);
    const bar = main.map((href) => tabs.find((t) => t.href === href)!);
    const rest = tabs.filter((t) => !main.includes(t.href));
    const [more, setMore] = useState(false);
    useEffect(() => router.on('navigate', () => setMore(false)), []);
    const active = (match: string[]) =>
        match[0] === '/espace' && match.length === 2
            ? path === '/espace' || path.startsWith('/espace/cours')
            : match.some((m) => path.startsWith(m));

    useEffect(() => {
        const text = flash?.toast ?? flash?.error ?? status;
        if (text) {
            setToast({ text, error: !!flash?.error });
            const t = setTimeout(() => setToast(null), 3500);
            return () => clearTimeout(t);
        }
    }, [flash, status]);

    return (
        <div className="min-h-screen bg-bg pb-24 text-ink md:pb-10">
            <Head title={title} />
            <header className="sticky top-0 z-30 border-b border-line bg-bg/90 backdrop-blur">
                <div className="mx-auto flex max-w-3xl items-center justify-between gap-3 px-4 py-3">
                    <Link href="/espace" className="flex items-center gap-3">
                        {box?.logo_url ? (
                            <img src={box.logo_url} alt="" className="size-9 rounded-lg object-cover" />
                        ) : (
                            <div className="size-9 rounded-lg bg-volt" />
                        )}
                        <span className="h-display text-lg">{box?.name}</span>
                    </Link>
                    <nav className="hidden gap-1 md:flex">
                        {tabs.map((n) => (
                            <Link
                                key={n.href}
                                href={n.href}
                                className={`rounded-lg px-3 py-2 text-sm font-semibold ${active(n.match) ? 'bg-volt text-volt-ink' : 'text-muted hover:text-ink'}`}
                            >
                                {n.label}
                            </Link>
                        ))}
                    </nav>
                    <button
                        className="text-sm text-muted hover:text-ink"
                        onClick={() => router.post('/deconnexion')}
                        aria-label="Déconnexion"
                    >
                        <Icon name="logout" className="size-5" />
                    </button>
                </div>
            </header>
            <main className="mx-auto max-w-3xl px-4 py-5">
                {auth.user && <div className="mb-1 text-sm text-muted">Salut {auth.user.first_name}</div>}
                {children}
                <ConfirmHost />
            </main>
            <nav
                aria-label="Navigation"
                className="safe-bottom fixed inset-x-0 bottom-0 z-30 grid border-t border-line bg-surface md:hidden"
                style={{ gridTemplateColumns: `repeat(${bar.length + 1}, minmax(0, 1fr))` }}
            >
                {bar.map((n) =>
                    n.checkin ? (
                        <Link key={n.href} href={n.href} aria-label={n.label} className="flex items-center justify-center py-1.5">
                            <span className="flex size-12 items-center justify-center rounded-full bg-volt text-volt-ink shadow-md">
                                <Icon name={n.icon} className="size-6" />
                            </span>
                        </Link>
                    ) : (
                        <Link
                            key={n.href}
                            href={n.href}
                            aria-current={active(n.match) ? 'page' : undefined}
                            className={`flex flex-col items-center gap-1 py-3 text-xs ${active(n.match) ? 'font-semibold text-volt-text' : 'text-muted'}`}
                        >
                            <Icon name={n.icon} className="size-5" />
                            {n.label}
                        </Link>
                    ),
                )}
                <button
                    onClick={() => setMore(true)}
                    className={`flex flex-col items-center gap-1 py-3 text-xs ${rest.some((n) => active(n.match)) ? 'font-semibold text-volt-text' : 'text-muted'}`}
                >
                    <Icon name="menu" className="size-5" />
                    Plus
                </button>
            </nav>
            {more && (
                <div className="fixed inset-0 z-50 bg-black/50 md:hidden" onClick={() => setMore(false)}>
                    <div
                        className="absolute inset-x-0 bottom-0 rounded-t-3xl border-t border-line bg-surface p-4 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="mx-auto mb-3 h-1 w-10 rounded-full bg-surface-3" />
                        <div className="grid grid-cols-3 gap-2">
                            {rest.map((n) => (
                                <Link
                                    key={n.href}
                                    href={n.href}
                                    className="flex flex-col items-center gap-2 rounded-2xl bg-surface-2 px-2 py-4 text-center text-xs font-semibold"
                                >
                                    <Icon name={n.icon} className="size-6 text-volt-text" />
                                    {n.label}
                                </Link>
                            ))}
                            <button
                                onClick={() => router.post('/deconnexion')}
                                className="flex flex-col items-center gap-2 rounded-2xl bg-surface-2 px-2 py-4 text-xs font-semibold"
                            >
                                <Icon name="logout" className="size-6 text-danger" />
                                Déconnexion
                            </button>
                        </div>
                    </div>
                </div>
            )}
            {toast && (
                <div className="fixed inset-x-4 bottom-24 z-[60] flex justify-center md:bottom-6">
                    <div
                        className={`card flex items-center gap-2 px-4 py-3 text-sm shadow-2xl ${toast.error ? 'border-danger text-danger' : 'border-volt-text'}`}
                    >
                        <Icon
                            name={toast.error ? 'alert' : 'check'}
                            className={`size-4 ${toast.error ? '' : 'text-volt-text'}`}
                        />
                        {toast.text}
                    </div>
                </div>
            )}
        </div>
    );
}
