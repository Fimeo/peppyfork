import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import MemberPicker, { type MemberOption } from '@/components/MemberPicker';
import AppLayout from '@/layouts/AppLayout';
import { date, euros, fullName, methodLabel, paymentStatusLabel } from '@/lib/format';
import type { Paginated, Payment } from '@/lib/types';
import { Badge, Empty, Field, Icon, Modal, PageHeader, Pagination, Stat, statusTone } from '@/lib/ui';

interface Props {
    payments: Paginated<Payment>;
    filters: { statut: string; mois: string; methode: string; q: string };
    totals: { paid: number; pending: number; failed: number; refunded: number };
}

function months() {
    const out: { value: string; label: string }[] = [];
    const d = new Date();
    d.setDate(1);
    for (let i = 0; i < 18; i++) {
        out.push({ value: `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`, label: new Intl.DateTimeFormat('fr-FR', { month: 'long', year: 'numeric' }).format(d) });
        d.setMonth(d.getMonth() - 1);
    }
    return out;
}

export default function PaymentsIndex({ payments, filters, totals }: Props) {
    const [adding, setAdding] = useState(false);
    const [q, setQ] = useState(filters.q ?? '');
    const apply = (patch: Record<string, unknown>) => router.get('/paiements', { ...filters, page: undefined, ...patch }, { preserveState: true, preserveScroll: true, replace: true });
    const query = new URLSearchParams(Object.entries(filters).filter(([, v]) => v) as [string, string][]).toString();

    return (
        <AppLayout title="Paiements">
            <PageHeader
                title="Paiements"
                subtitle="Abonnements, cartes, drop-ins et boutique"
                actions={
                    <>
                        <a href={`/paiements/export?${query}`} className="btn">
                            <Icon name="download" className="size-4" /> Export CSV
                        </a>
                        <button className="btn btn-primary" onClick={() => setAdding(true)}>
                            <Icon name="plus" className="size-4" /> Paiement
                        </button>
                    </>
                }
            />
            <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Stat label="Encaissé" value={euros(totals.paid)} tone="volt" />
                <Stat label="À encaisser" value={euros(totals.pending)} tone={totals.pending ? 'warn' : undefined} />
                <Stat label="Échoués" value={euros(totals.failed)} tone={totals.failed ? 'danger' : undefined} />
                <Stat label="Remboursés" value={euros(totals.refunded)} />
            </div>
            <div className="mb-4 flex flex-wrap gap-2">
                <form
                    className="min-w-52 flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({ q });
                    }}
                >
                    <input className="field" placeholder="Adhérent ou libellé…" value={q} onChange={(e) => setQ(e.target.value)} />
                </form>
                <select className="field w-auto" value={filters.mois} onChange={(e) => apply({ mois: e.target.value })}>
                    <option value="">Tous les mois</option>
                    {months().map((m) => (
                        <option key={m.value} value={m.value}>
                            {m.label}
                        </option>
                    ))}
                </select>
                <select className="field w-auto" value={filters.statut} onChange={(e) => apply({ statut: e.target.value })}>
                    <option value="">Tous statuts</option>
                    {Object.entries(paymentStatusLabel).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v}
                        </option>
                    ))}
                </select>
                <select className="field w-auto" value={filters.methode} onChange={(e) => apply({ methode: e.target.value })}>
                    <option value="">Tous moyens</option>
                    {Object.entries(methodLabel).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v}
                        </option>
                    ))}
                </select>
            </div>
            <div className="card overflow-hidden">
                {payments.data.length === 0 ? (
                    <Empty>Aucun paiement.</Empty>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="tbl">
                            <thead>
                                <tr>
                                    <th>Date</th>
                                    <th>Adhérent</th>
                                    <th>Libellé</th>
                                    <th>Moyen</th>
                                    <th className="text-right">Montant</th>
                                    <th>Statut</th>
                                    <th />
                                </tr>
                            </thead>
                            <tbody>
                                {payments.data.map((p) => (
                                    <tr key={p.id}>
                                        <td className="whitespace-nowrap text-muted">{date(p.paid_at ?? p.due_date ?? p.created_at)}</td>
                                        <td className="whitespace-nowrap">
                                            {p.user ? (
                                                <Link href={`/adherents/${p.user_id}`} className="font-semibold hover:text-volt">
                                                    {fullName(p.user)}
                                                </Link>
                                            ) : (
                                                <span className="text-muted">Client de passage</span>
                                            )}
                                        </td>
                                        <td>
                                            {p.label}
                                            {p.failure_reason && <div className="text-xs text-danger">{p.failure_reason}</div>}
                                        </td>
                                        <td className="whitespace-nowrap text-muted">{methodLabel[p.method] ?? (p.method || '—')}</td>
                                        <td className="text-right font-semibold whitespace-nowrap">{euros(p.amount_cents)}</td>
                                        <td>
                                            <Badge tone={statusTone[p.status]}>{p.status === 'pending' && p.provider_ref ? 'Prélèvement en cours' : paymentStatusLabel[p.status]}</Badge>
                                        </td>
                                        <td className="text-right whitespace-nowrap">
                                            {p.status === 'failed' && p.method === 'sepa' && (
                                                <>
                                                    <button className="btn btn-sm" onClick={() => router.patch(`/paiements/${p.id}`, { status: 'pending' }, { preserveScroll: true })}>
                                                        Prélever à nouveau
                                                    </button>{' '}
                                                </>
                                            )}
                                            {((p.status === 'pending' && !p.provider_ref) || p.status === 'failed') && (
                                                <>
                                                    <button className="btn btn-sm" onClick={() => router.patch(`/paiements/${p.id}`, { status: 'paid', method: p.method || 'card' }, { preserveScroll: true })}>
                                                        Encaisser
                                                    </button>{' '}
                                                    <button className="btn btn-sm" onClick={() => confirm('Annuler ce paiement ?') && router.patch(`/paiements/${p.id}`, { status: 'cancelled' }, { preserveScroll: true })}>
                                                        Annuler
                                                    </button>
                                                </>
                                            )}
                                            {p.status === 'paid' && (
                                                <button className="btn btn-sm" onClick={() => confirm('Marquer ce paiement comme remboursé ?') && router.patch(`/paiements/${p.id}`, { status: 'refunded' }, { preserveScroll: true })}>
                                                    Rembourser
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
                <Pagination page={payments} />
            </div>
            <Modal open={adding} onClose={() => setAdding(false)} title="Enregistrer un paiement">
                {adding && <PaymentForm onDone={() => setAdding(false)} />}
            </Modal>
        </AppLayout>
    );
}

function PaymentForm({ onDone }: { onDone: () => void }) {
    const [member, setMember] = useState<MemberOption | null>(null);
    const form = useForm({ user_id: null as number | null, label: '', amount_cents: 0, method: 'card', status: 'paid', due_date: '' });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({ ...d, user_id: member?.id ?? null, due_date: d.due_date || null }));
                form.post('/paiements', { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <div className="col-span-2">
                <span className="label">Adhérent (optionnel)</span>
                {member ? (
                    <div className="flex items-center justify-between rounded-lg bg-surface-2 px-3 py-2 text-sm">
                        {member.first_name} {member.last_name}
                        <button type="button" className="text-muted" onClick={() => setMember(null)}>
                            <Icon name="x" className="size-4" />
                        </button>
                    </div>
                ) : (
                    <MemberPicker onPick={setMember} />
                )}
            </div>
            <Field label="Libellé" error={form.errors.label} className="col-span-2">
                <input className="field" value={form.data.label} onChange={(e) => form.setData('label', e.target.value)} required placeholder="ex. Coaching privé, location salle…" />
            </Field>
            <Field label="Montant (€)" error={form.errors.amount_cents}>
                <input type="number" step="0.01" min="0" className="field" value={form.data.amount_cents / 100 || ''} onChange={(e) => form.setData('amount_cents', Math.round(Number(e.target.value) * 100))} required />
            </Field>
            <Field label="Moyen" error={form.errors.method}>
                <select className="field" value={form.data.method} onChange={(e) => form.setData('method', e.target.value)}>
                    {['card', 'cash', 'transfer', 'check', 'sepa', 'online'].map((m) => (
                        <option key={m} value={m}>
                            {methodLabel[m]}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Statut">
                <select className="field" value={form.data.status} onChange={(e) => form.setData('status', e.target.value)}>
                    <option value="paid">Encaissé</option>
                    <option value="pending">À encaisser</option>
                </select>
            </Field>
            <Field label="Échéance">
                <input type="date" className="field" value={form.data.due_date} onChange={(e) => form.setData('due_date', e.target.value)} />
            </Field>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
