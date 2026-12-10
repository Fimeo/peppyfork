import { router } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { date, euros } from '@/lib/format';
import type { Invoice, Paginated } from '@/lib/types';
import { Badge, Empty, Icon, PageHeader, Pagination, paymentTabs, Stat, Tabs } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    invoices: Paginated<Invoice>;
    filters: { du: string; au: string; type: string; q: string };
    totals: { invoiced: number; credited: number; vat: number };
}

// signed shows a credit note's amounts as what it takes off.
const signed = (inv: Invoice, cents: number) => euros(inv.kind === 'credit_note' ? -cents : cents);

export default function InvoicesIndex({ invoices, filters, totals }: Props) {
    const [q, setQ] = useState(filters.q ?? '');
    const apply = (patch: Record<string, unknown>) =>
        router.get('/factures', { ...filters, page: undefined, ...patch }, { preserveState: true, preserveScroll: true, replace: true });
    const query = new URLSearchParams(Object.entries(filters).filter(([k, v]) => v && k !== 'q' && k !== 'type') as [string, string][]).toString();

    return (
        <AppLayout title="Factures & avoirs">
            <PageHeader
                title="Paiements"
                subtitle="Factures numérotées à chaque encaissement, avoirs à chaque remboursement ou annulation"
                actions={
                    <a href={`/factures/export?${query}`} className="btn">
                        <Icon name="download" className="size-4" /> Export comptable
                    </a>
                }
            />
            <Tabs tabs={paymentTabs} current="invoices" />
            <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-3">
                <Stat label="Facturé TTC" value={euros(totals.invoiced)} tone="volt" />
                <Stat label="Avoirs TTC" value={euros(totals.credited)} />
                <Stat label="TVA collectée" value={euros(totals.vat)} hint="Factures moins avoirs" />
            </div>
            <div className="mb-4 flex flex-wrap items-end gap-2">
                <form
                    className="min-w-52 flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({ q });
                    }}
                >
                    <input className="field" placeholder="Numéro, client ou e-mail…" value={q} onChange={(e) => setQ(e.target.value)} />
                </form>
                <label className="text-xs text-muted">
                    Du
                    <input type="date" className="field w-auto" value={filters.du ?? ''} onChange={(e) => apply({ du: e.target.value })} />
                </label>
                <label className="text-xs text-muted">
                    Au
                    <input type="date" className="field w-auto" value={filters.au ?? ''} onChange={(e) => apply({ au: e.target.value })} />
                </label>
                <select className="field w-auto" value={filters.type ?? ''} onChange={(e) => apply({ type: e.target.value })}>
                    <option value="">Factures et avoirs</option>
                    <option value="invoice">Factures</option>
                    <option value="credit_note">Avoirs</option>
                </select>
            </div>
            <div className="card overflow-hidden">
                {invoices.data.length === 0 ? (
                    <Empty>Aucune facture sur cette période.</Empty>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="tbl">
                            <thead>
                                <tr>
                                    <th>Date</th>
                                    <th>Numéro</th>
                                    <th>Client</th>
                                    <th className="text-right">HT</th>
                                    <th className="text-right">TVA</th>
                                    <th className="text-right">TTC</th>
                                    <th />
                                </tr>
                            </thead>
                            <tbody>
                                {invoices.data.map((inv) => (
                                    <tr key={inv.id}>
                                        <td className="whitespace-nowrap text-muted">{date(inv.issued_at)}</td>
                                        <td className="whitespace-nowrap">
                                            <a href={`/factures/${inv.id}`} className="font-semibold hover:text-volt-text">
                                                {inv.number}
                                            </a>{' '}
                                            {inv.kind === 'credit_note' && <Badge tone="warn">Avoir</Badge>}
                                            {inv.credited_invoice && <div className="text-xs text-muted">sur {inv.credited_invoice.number}{inv.reason && ` · ${inv.reason}`}</div>}
                                        </td>
                                        <td>
                                            {inv.customer_name}
                                            {inv.customer_email && <div className="text-xs text-muted">{inv.customer_email}</div>}
                                        </td>
                                        <td className="text-right whitespace-nowrap">{signed(inv, inv.total_excl_cents)}</td>
                                        <td className="text-right whitespace-nowrap text-muted">{signed(inv, inv.total_vat_cents)}</td>
                                        <td className="text-right font-semibold whitespace-nowrap">{signed(inv, inv.total_incl_cents)}</td>
                                        <td className="text-right whitespace-nowrap">
                                            <a href={`/factures/${inv.id}`} className="btn btn-sm">
                                                <Icon name="download" className="size-4" /> PDF
                                            </a>{' '}
                                            {inv.customer_email && (
                                                <button
                                                    className="btn btn-sm"
                                                    onClick={() => ask(`Envoyer ${inv.number} à ${inv.customer_email} ?`).then((ok) => ok && router.post(`/factures/${inv.id}/envoi`, {}, { preserveScroll: true }))}
                                                >
                                                    <Icon name="send" className="size-4" /> Envoyer
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
                <Pagination page={invoices} />
            </div>
        </AppLayout>
    );
}
