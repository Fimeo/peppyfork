import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import { useFeatures } from '@/lib/features';
import type { Feature, SharedProps } from '@/lib/types';
import { Icon, useBoxTheme } from '@/lib/ui';
import { ConfirmHost } from '@/lib/confirm';

interface NavItem {
    href: string;
    label: string;
    icon: string;
    admin?: boolean;
    match?: string[];
    // feature hides the item while the box has it off; without, the label drops what it brings...
    feature?: Feature;
    without?: [Feature, string];
}

const groups: { title?: string; items: NavItem[] }[] = [
    {
        items: [
            { href: '/', label: "Aujourd'hui", icon: 'home' },
            {
                href: '/planning',
                label: 'Planning',
                icon: 'calendar',
                match: ['/planning', '/cours', '/creneaux-types'],
            },
            { href: '/programmation', label: 'Programmation', icon: 'dumbbell', feature: 'programming' },
            { href: '/taches', label: 'Tâches', icon: 'check', feature: 'tasks' },
        ],
    },
    {
        title: 'Communauté',
        items: [
            { href: '/adherents', label: 'Adhérents', icon: 'users' },
            { href: '/prospects', label: 'Prospects', icon: 'user', feature: 'prospects' },
            { href: '/feed', label: 'Feed', icon: 'megaphone', feature: 'feed' },
            { href: '/galerie', label: 'Galerie', icon: 'image', feature: 'gallery' },
            { href: '/mouvements', label: 'Mouvements & perfs', icon: 'trophy', feature: 'performances' },
        ],
    },
    {
        title: 'Ventes',
        items: [
            {
                href: '/paiements',
                label: 'Paiements & factures',
                icon: 'card',
                admin: true,
                match: ['/paiements', '/factures'],
                without: ['invoices', 'Paiements'],
            },
            {
                href: '/formules',
                label: 'Formules & codes promo',
                icon: 'tag',
                admin: true,
                without: ['online_sales', 'Formules'],
            },
            { href: '/boutique', label: 'Boutique & stock', icon: 'bag', feature: 'shop' },
        ],
    },
    {
        title: 'Pilotage',
        items: [
            { href: '/statistiques', label: 'Statistiques', icon: 'chart', admin: true, feature: 'statistics' },
            {
                href: '/emails',
                label: 'E-mails & relances',
                icon: 'mail',
                admin: true,
                match: ['/emails', '/relances'],
                without: ['reminders', 'E-mails'],
            },
            { href: '/equipe', label: 'Équipe', icon: 'team', admin: true },
            { href: '/heures', label: 'Temps de travail', icon: 'clock', feature: 'time_tracking' },
            { href: '/historique', label: 'Historique', icon: 'history', admin: true },
            { href: '/parametres', label: 'Paramètres', icon: 'settings', admin: true },
            { href: '/aide', label: 'Aide', icon: 'help' },
        ],
    },
];

// The phone's bottom bar shows the first four of these that the box and the user have...
const mobilePreferred = ['/', '/planning', '/adherents', '/boutique', '/programmation', '/feed', '/paiements'];

function isActive(item: NavItem, url: string) {
    const path = url.split('?')[0];
    if (item.href === '/') return path === '/';
    return (item.match ?? [item.href]).some((m) => path === m || path.startsWith(m + '/'));
}

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    useBoxTheme();
    const { auth, box, status, tasks_due: tasksDue = 0 } = page.props;
    const counter = (item: NavItem) => (item.href === '/taches' && tasksDue > 0 ? tasksDue : 0);
    const flash = page.flash as { toast?: string; error?: string } | undefined;
    const user = auth.user!;
    const has = useFeatures();
    const shown = (items: NavItem[]) =>
        items
            .filter((i) => (!i.admin || user.is_admin) && (!i.feature || has(i.feature)))
            .map((i) => (i.without && !has(i.without[0]) ? { ...i, label: i.without[1] } : i));
    const items = shown(groups.flatMap((g) => g.items));
    const mobileMain = mobilePreferred.filter((href) => items.some((i) => i.href === href)).slice(0, 4);
    const [more, setMore] = useState(false);
    const [toast, setToast] = useState<{ text: string; error?: boolean } | null>(null);

    useEffect(() => {
        const text = flash?.toast ?? flash?.error ?? status;
        if (text) {
            setToast({ text, error: !!flash?.error });
            const t = setTimeout(() => setToast(null), flash?.error ? 6000 : 3500);
            return () => clearTimeout(t);
        }
    }, [flash, status]);

    useEffect(() => router.on('navigate', () => setMore(false)), []);

    const logo = box?.logo_url ? (
        <img src={box.logo_url} alt="" className="size-9 rounded-lg object-cover" />
    ) : (
        <span className="h-display flex size-9 items-center justify-center rounded-lg bg-volt text-lg text-volt-ink">
            {(box?.name ?? 'B').slice(0, 1)}
        </span>
    );

    return (
        <div className="min-h-dvh">
            <Head title={`${title} · ${box?.name ?? 'Chalk'}`} />

            {/* Sidebar: rail on tablets, full on desktop */}
            <aside className="fixed inset-y-0 left-0 z-30 hidden w-[72px] flex-col border-r border-line bg-surface md:flex xl:w-64">
                <Link href="/" className="flex items-center gap-3 px-4 py-4">
                    {logo}
                    <span className="hidden min-w-0 xl:block">
                        <span className="h-display block truncate text-lg">{box?.name}</span>
                        <span className="block text-[11px] tracking-widest text-muted uppercase">Gestion</span>
                    </span>
                </Link>
                <nav aria-label="Menu principal" className="flex-1 space-y-4 overflow-y-auto px-3 py-2">
                    {groups.map((group, g) => {
                        const visible = shown(group.items);
                        if (!visible.length) return null;
                        return (
                            <div key={g} className="space-y-0.5">
                                {group.title && (
                                    <>
                                        <p className="hidden px-3 pb-1 text-[11px] font-semibold tracking-wider text-faint uppercase xl:block">
                                            {group.title}
                                        </p>
                                        <div className="mx-3 mb-2 border-t border-line xl:hidden" />
                                    </>
                                )}
                                {visible.map((item) => {
                                    const active = isActive(item, page.url);
                                    return (
                                        <Link
                                            key={item.href}
                                            href={item.href}
                                            title={item.label}
                                            aria-current={active ? 'page' : undefined}
                                            className={`relative flex items-center gap-3 rounded-xl px-3 py-2 text-sm font-medium transition ${active ? 'bg-volt text-volt-ink' : 'text-ink/80 hover:bg-surface-2 hover:text-ink'}`}
                                        >
                                            <Icon name={item.icon} className="size-5 shrink-0" />
                                            <span className="hidden truncate xl:inline">{item.label}</span>
                                            {counter(item) > 0 && (
                                                <span
                                                    className="absolute top-1 left-7 min-w-4 rounded-full bg-danger px-1 text-center text-[10px] leading-4 font-bold text-white xl:static xl:ml-auto"
                                                    aria-label={`${counter(item)} tâche(s) à faire`}
                                                >
                                                    {counter(item)}
                                                </span>
                                            )}
                                        </Link>
                                    );
                                })}
                            </div>
                        );
                    })}
                </nav>
                <div className="border-t border-line p-3">
                    <Link
                        href="/compte"
                        className="flex items-center gap-3 rounded-xl px-2 py-2 hover:bg-surface-2"
                        title="Mon compte"
                    >
                        <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface-3 text-xs font-bold">
                            {user.first_name[0]}
                            {user.last_name[0]}
                        </span>
                        <span className="hidden min-w-0 xl:block">
                            <span className="block truncate text-sm font-semibold">
                                {user.first_name} {user.last_name}
                            </span>
                            <span className="block text-xs text-muted">
                                {{ owner: 'Gérant', admin: 'Admin', coach: 'Coach', member: '' }[user.role]}
                            </span>
                        </span>
                    </Link>
                    <Link
                        href="/deconnexion"
                        method="post"
                        as="button"
                        className="mt-1 flex w-full items-center gap-3 rounded-xl px-3 py-2 text-sm text-muted hover:bg-surface-2 hover:text-ink"
                        title="Déconnexion"
                    >
                        <Icon name="logout" className="size-5 shrink-0" />
                        <span className="hidden xl:inline">Déconnexion</span>
                    </Link>
                </div>
            </aside>

            {/* Top bar on phones */}
            <header className="sticky top-0 z-30 flex items-center gap-3 border-b border-line bg-bg/90 px-4 py-3 backdrop-blur md:hidden">
                {logo}
                <span className="h-display truncate text-xl">{box?.name}</span>
            </header>

            <main className="px-4 pt-5 pb-28 sm:px-6 md:pb-10 md:pl-[96px] xl:pl-[280px] xl:pr-8">
                <div className="mx-auto max-w-7xl">{children}</div>
                <ConfirmHost />
            </main>

            {/* Bottom navigation on phones */}
            <nav
                className="safe-bottom fixed inset-x-0 bottom-0 z-40 grid border-t border-line bg-surface/95 backdrop-blur md:hidden"
                style={{ gridTemplateColumns: `repeat(${mobileMain.length + 1}, minmax(0, 1fr))` }}
            >
                {mobileMain.map((href) => {
                    const item = items.find((i) => i.href === href)!;
                    const active = isActive(item, page.url);
                    return (
                        <Link
                            key={href}
                            href={href}
                            className={`flex flex-col items-center gap-1 py-2.5 text-[10px] font-semibold ${active ? 'text-volt-text' : 'text-muted'}`}
                        >
                            <Icon name={item.icon} className="size-5" />
                            {item.label.split(' ')[0]}
                        </Link>
                    );
                })}
                <button
                    onClick={() => setMore(true)}
                    className="relative flex flex-col items-center gap-1 py-2.5 text-[10px] font-semibold text-muted"
                >
                    {tasksDue > 0 && <span className="absolute top-2 right-1/3 size-2 rounded-full bg-danger" />}
                    <Icon name="menu" className="size-5" />
                    Plus
                </button>
            </nav>

            {more && (
                <div className="fixed inset-0 z-50 bg-black/70 md:hidden" onClick={() => setMore(false)}>
                    <div
                        className="absolute inset-x-0 bottom-0 rounded-t-3xl border-t border-line bg-surface p-4 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="mx-auto mb-3 h-1 w-10 rounded-full bg-surface-3" />
                        <div className="grid grid-cols-3 gap-2">
                            {items
                                .filter((i) => !mobileMain.includes(i.href))
                                .concat([{ href: '/compte', label: 'Mon compte', icon: 'user' }])
                                .map((item) => (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className="flex flex-col items-center gap-2 rounded-2xl bg-surface-2 px-2 py-4 text-center text-xs font-semibold"
                                    >
                                        <Icon name={item.icon} className="size-6 text-volt-text" />
                                        {item.label}
                                        {counter(item) > 0 && ` (${counter(item)})`}
                                    </Link>
                                ))}
                            <Link
                                href="/deconnexion"
                                method="post"
                                as="button"
                                className="flex flex-col items-center gap-2 rounded-2xl bg-surface-2 px-2 py-4 text-xs font-semibold"
                            >
                                <Icon name="logout" className="size-6 text-danger" />
                                Déconnexion
                            </Link>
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
