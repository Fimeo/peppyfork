import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { useFeatures } from '@/lib/features';
import { euros } from '@/lib/format';
import type { DunningStep, Payment } from '@/lib/types';
import { Badge, Field, Modal } from '@/lib/ui';
import { ask } from '@/lib/confirm';

// InvoiceLinks lists the invoice and credit notes of a payment, each opening its PDF...
export function InvoiceLinks({ payment }: { payment: Payment }) {
    const has = useFeatures();
    if (!payment.invoices?.length || !has('invoices')) return null;
    return (
        <div className="flex flex-wrap gap-x-2 text-xs">
            {payment.invoices.map((inv) => (
                <a key={inv.id} href={`/factures/${inv.id}`} className={`hover:text-volt-text ${inv.kind === 'credit_note' ? 'text-warn' : 'text-muted'}`}>
                    {inv.kind === 'credit_note' ? 'Avoir ' : 'Facture '}
                    {inv.number}
                </a>
            ))}
        </div>
    );
}

// refundable is what the payment's invoices still hold once their credit notes are taken off.
const refundable = (payment: Payment) =>
    (payment.invoices ?? []).reduce((sum, inv) => sum + (inv.kind === 'credit_note' ? -inv.total_incl_cents : inv.total_incl_cents), 0);

// RefundButton gives back all or part of a paid payment, with a credit note...
export function RefundButton({ payment }: { payment: Payment }) {
    const [open, setOpen] = useState(false);
    const left = refundable(payment);
    const form = useForm({ amount_cents: left, reason: '' });
    if (left <= 0) {
        return (
            <button
                className="btn btn-sm"
                onClick={() => ask('Marquer ce paiement comme remboursé ?').then((ok) => ok && router.patch(`/paiements/${payment.id}`, { status: 'refunded' }, { preserveScroll: true }))}
            >
                Rembourser
            </button>
        );
    }
    return (
        <>
            <button className="btn btn-sm" onClick={() => setOpen(true)}>
                Rembourser
            </button>
            <Modal open={open} onClose={() => setOpen(false)} title="Rembourser le paiement">
                <form
                    className="space-y-3 text-left"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post(`/paiements/${payment.id}/remboursements`, { preserveScroll: true, onSuccess: () => setOpen(false) });
                    }}
                >
                    <p className="text-sm text-muted">
                        Un avoir est émis sur la facture pour le montant remboursé. Une fois tout remboursé ({euros(left)}), le paiement passe en « Remboursé ».
                    </p>
                    <Field label="Montant remboursé (€)" error={form.errors.amount_cents}>
                        <input
                            type="number"
                            step="0.01"
                            min="0.01"
                            max={left / 100}
                            className="field"
                            value={form.data.amount_cents / 100 || ''}
                            onChange={(e) => form.setData('amount_cents', Math.round(Number(e.target.value) * 100))}
                            required
                        />
                    </Field>
                    <Field label="Motif (imprimé sur l'avoir)" error={form.errors.reason}>
                        <input className="field" value={form.data.reason} placeholder="ex. Blessure, geste commercial…" onChange={(e) => form.setData('reason', e.target.value)} />
                    </Field>
                    <div className="flex justify-end">
                        <button className="btn btn-primary" disabled={form.processing}>
                            Rembourser
                        </button>
                    </div>
                </form>
            </Modal>
        </>
    );
}

// DunningStage tells where a refused payment stands in its follow-up...
export function DunningStage({ payment, steps, suspendDays }: { payment: Payment; steps: DunningStep[]; suspendDays: number }) {
    if (payment.status !== 'failed' || !payment.failed_at) return null;
    const days = Math.max(0, Math.floor((Date.now() - new Date(payment.failed_at).getTime()) / 86_400_000));
    const next = steps[payment.dunning_stage];
    return (
        <div className="mt-1 flex flex-wrap gap-1 text-[11px] text-muted">
            <span>J+{days}</span>
            {steps.length > 0 && (
                <span>
                    · {payment.dunning_stage === 0 ? 'aucune relance' : `relance ${payment.dunning_stage}/${steps.length}`}
                    {next && ` · prochaine à J+${next.days}`}
                </span>
            )}
            {suspendDays > 0 && days >= suspendDays && <Badge tone="danger">Réservations suspendues</Badge>}
        </div>
    );
}
