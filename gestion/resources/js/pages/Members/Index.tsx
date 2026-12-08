import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import MemberForm from '@/components/MemberForm';
import AppLayout from '@/layouts/AppLayout';
import { date, relative, subStatusLabel } from '@/lib/format';
import type { Offer, SharedProps } from '@/lib/types';
import { Badge, Empty, Icon, Modal, PageHeader, statusTone } from '@/lib/ui';

interface Row {
    id: number;
    first_name: string;
    last_name: string;
    email: string;
    phone: string;
    offer_name: string | null;
    sub_status: string | null;
    end_date: string | null;
    last_visit: string | null;
    visits_30: number;
    medical_certificate_until: string | null;
    has_iban: boolean;
}

interface Props {
    members: { data: Row[]; current_page: number; last_page: number; total: number; from: number; to: number };
    filters: { q: string; statut: string; formule: number };
    offers: Offer[];
    counts: Record<string, number>;
}

const tabs = [
    { key: 'actifs', label: 'Actifs' },
    { key: 'inactifs', label: 'Absents +14 j' },
    { key: 'impayes', label: 'Impayés' },
    { key: 'sans', label: 'Sans formule' },
    { key: 'archives', label: 'Archivés' },
];

export default function MembersIndex({ members, filters, offers, counts }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [q, setQ] = useState(filters.q ?? '');
    const [creating, setCreating] = useState(() => typeof window !== 'undefined' && new URLSearchParams(window.location.search).has('nouveau'));
    const apply = (patch: Record<string, unknown>) => router.get('/adherents', { ...filters, page: undefined, ...patch }, { preserveState: true, preserveScroll: true, replace: true });

    useEffect(() => {
        if (q === (filters.q ?? '')) return;
        const t = setTimeout(() => apply({ q }), 300);
        return () => clearTimeout(t);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [q]);

    const today = new Date().toISOString().slice(0, 10);

    return (
        <AppLayout title="Adhérents">
            <PageHeader
                title="Adhérents"
                subtitle={`${members.total} résultat(s)`}
                actions={
                    auth.user!.is_admin && (
                        <button className="btn btn-primary" onClick={() => setCreating(true)}>
                            <Icon name="plus" className="size-4" /> Nouveau compte
                        </button>
                    )
                }
            />

            <div className="mb-4 flex gap-1 overflow-x-auto">
                {tabs.map((t) => (
                    <button
                        key={t.key}
                        onClick={() => apply({ statut: t.key })}
                        className={`rounded-full px-3 py-1.5 text-sm font-semibold whitespace-nowrap ${filters.statut === t.key ? 'bg-volt text-volt-ink' : 'bg-surface text-muted hover:text-ink'}`}
                    >
                        {t.label} <span className="opacity-60">{counts[t.key]}</span>
                    </button>
                ))}
            </div>

            <div className="mb-4 flex flex-wrap gap-2">
                <div className="relative min-w-60 flex-1">
                    <Icon name="search" className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint" />
                    <input className="field pl-9" placeholder="Nom, e-mail ou téléphone…" value={q} onChange={(e) => setQ(e.target.value)} />
                </div>
                <select className="field w-auto" value={filters.formule || ''} onChange={(e) => apply({ formule: e.target.value || undefined })}>
                    <option value="">Toutes les formules</option>
                    {offers.map((o) => (
                        <option key={o.id} value={o.id}>
                            {o.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="card overflow-hidden">
                {members.data.length === 0 ? (
                    <Empty>Aucun adhérent ne correspond.</Empty>
                ) : (
                    <>
                        {/* Phones */}
                        <ul className="divide-y divide-line md:hidden">
                            {members.data.map((m) => (
                                <li key={m.id}>
                                    <Link href={`/adherents/${m.id}`} className="flex items-center justify-between gap-3 px-4 py-3">
                                        <span className="min-w-0">
                                            <span className="block truncate font-semibold">
                                                {m.first_name} {m.last_name}
                                            </span>
                                            <span className="block truncate text-xs text-muted">
                                                {m.offer_name ?? 'Sans formule'} · {m.last_visit ? `vu ${relative(m.last_visit)}` : 'jamais venu'}
                                            </span>
                                        </span>
                                        {m.sub_status && <Badge tone={statusTone[m.sub_status]}>{subStatusLabel[m.sub_status]}</Badge>}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                        {/* Tablets and desktops */}
                        <div className="hidden overflow-x-auto md:block">
                            <table className="tbl">
                                <thead>
                                    <tr>
                                        <th>Adhérent</th>
                                        <th>Formule</th>
                                        <th>Statut</th>
                                        <th>Dernière venue</th>
                                        <th className="text-right">30 j</th>
                                        <th>Certificat</th>
                                        <th>IBAN</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {members.data.map((m) => (
                                        <tr key={m.id} className="cursor-pointer" onClick={() => router.visit(`/adherents/${m.id}`)}>
                                            <td>
                                                <div className="font-semibold">
                                                    {m.first_name} {m.last_name}
                                                </div>
                                                <div className="text-xs text-muted">{m.email}</div>
                                            </td>
                                            <td className="text-muted">
                                                {m.offer_name ?? '—'}
                                                {m.end_date && <div className="text-xs">jusqu'au {date(m.end_date)}</div>}
                                            </td>
                                            <td>{m.sub_status ? <Badge tone={statusTone[m.sub_status]}>{subStatusLabel[m.sub_status]}</Badge> : <Badge>Aucune</Badge>}</td>
                                            <td className="text-muted">{m.last_visit ? relative(m.last_visit) : 'Jamais'}</td>
                                            <td className="text-right font-semibold">{m.visits_30}</td>
                                            <td>
                                                {m.medical_certificate_until ? (
                                                    <span className={m.medical_certificate_until < today ? 'text-danger' : 'text-muted'}>{date(m.medical_certificate_until)}</span>
                                                ) : (
                                                    <span className="text-faint">—</span>
                                                )}
                                            </td>
                                            <td>{m.has_iban ? <Icon name="check" className="size-4 text-ok" /> : <span className="text-faint">—</span>}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                        {members.last_page > 1 && (
                            <div className="flex items-center justify-between border-t border-line px-4 py-3 text-sm text-muted">
                                <span>
                                    {members.from}–{members.to} sur {members.total}
                                </span>
                                <div className="flex gap-2">
                                    <button className="btn btn-sm" disabled={members.current_page <= 1} onClick={() => apply({ page: members.current_page - 1 })}>
                                        <Icon name="chevronLeft" className="size-4" />
                                    </button>
                                    <span className="px-2 py-1">
                                        {members.current_page} / {members.last_page}
                                    </span>
                                    <button className="btn btn-sm" disabled={members.current_page >= members.last_page} onClick={() => apply({ page: members.current_page + 1 })}>
                                        <Icon name="chevronRight" className="size-4" />
                                    </button>
                                </div>
                            </div>
                        )}
                    </>
                )}
            </div>

            <Modal open={creating} onClose={() => setCreating(false)} title="Nouveau compte adhérent" wide>
                {creating && <MemberForm onDone={() => setCreating(false)} />}
            </Modal>
        </AppLayout>
    );
}
