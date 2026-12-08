import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import type { SharedProps } from '@/lib/types';
import { Icon, useBoxTheme } from '@/lib/ui';

const nav = [
    { href: '/espace', label: 'Planning', icon: 'calendar', match: ['/espace', '/espace/cours'] },
    { href: '/espace/checkin', label: 'Pointer', icon: 'qr', match: ['/espace/checkin'], checkin: true },
    { href: '/espace/performances', label: 'Perfs', icon: 'trophy', match: ['/espace/performances', '/espace/wods'] },
    { href: '/espace/actus', label: 'Actus', icon: 'megaphone', match: ['/espace/actus'] },
    { href: '/espace/galerie', label: 'Photos', icon: 'image', match: ['/espace/galerie'] },
    { href: '/espace/formules', label: 'Formules', icon: 'tag', match: ['/espace/formules'] },
    { href: '/espace/compte', label: 'Compte', icon: 'user', match: ['/espace/compte', '/espace/factures'] },
];

// MemberLayout is the members' own space, phone first: a top bar and tabs at the bottom...
export default function MemberLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    useBoxTheme();
    const { auth, box, status } = page.props;
    const flash = page.flash as { toast?: string; error?: string } | undefined;
    const [toast, setToast] = useState<{ text: string; error?: boolean } | null>(null);
    const path = page.url.split('?')[0];
    const tabs = nav.filter((n) => !n.checkin || box?.checkin);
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
                                className={`rounded-lg px-3 py-2 text-sm font-semibold ${active(n.match) ? 'bg-volt text-black' : 'text-muted hover:text-ink'}`}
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
                {auth.user && <div className="mb-1 text-sm text-muted">Salut {auth.user.first_name} 👋</div>}
                {children}
            </main>
            <nav
                className="fixed inset-x-0 bottom-0 z-30 grid border-t border-line bg-surface md:hidden"
                style={{ gridTemplateColumns: `repeat(${tabs.length}, minmax(0, 1fr))` }}
            >
                {tabs.map((n) => (
                    <Link
                        key={n.href}
                        href={n.href}
                        className={`flex flex-col items-center gap-1 py-3 text-xs ${active(n.match) ? 'text-volt' : 'text-muted'}`}
                    >
                        <Icon name={n.icon} className="size-5" />
                        {n.label}
                    </Link>
                ))}
            </nav>
            {toast && (
                <div className="fixed inset-x-4 bottom-24 z-[60] flex justify-center md:bottom-6">
                    <div
                        className={`card flex items-center gap-2 px-4 py-3 text-sm shadow-2xl ${toast.error ? 'border-danger text-danger' : 'border-volt'}`}
                    >
                        <Icon
                            name={toast.error ? 'alert' : 'check'}
                            className={`size-4 ${toast.error ? '' : 'text-volt'}`}
                        />
                        {toast.text}
                    </div>
                </div>
            )}
        </div>
    );
}
