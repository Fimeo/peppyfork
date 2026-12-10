import { router } from '@inertiajs/react';
import { useState } from 'react';

import MemberLayout from '@/layouts/MemberLayout';
import { bookingRules, classLabel, euros, offerKindLabel } from '@/lib/format';
import type { ClassSession, Offer } from '@/lib/types';
import { Badge, Card, Empty, Field } from '@/lib/ui';

interface Quote {
    first_cents: number;
    fee_cents: number;
    discount_cents: number;
    total_cents: number;
    code?: string;
}

interface Props {
    items: { offer: Offer; quote: Quote; promo_error?: string }[];
    code: string;
    classes: ClassSession[];
    can_trial: boolean;
    prices: { dropin: number; trial: number };
}

// MemberShop is where members buy a formula the box sells online, a drop-in or their trial, and
// pay it on the payment page...
export default function MemberShop({ items, code, classes, can_trial, prices }: Props) {
    const [typed, setTyped] = useState(code);
    const [processing, setProcessing] = useState(false);
    const open = classes.filter((c) => (c.bookings_count ?? 0) < c.capacity);
    const [classId, setClassId] = useState<number>(open[0]?.id ?? 0);

    const buy = (data: Record<string, string | number>) =>
        router.post('/espace/achats', data, {
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
        });
    const apply = (value: string) =>
        router.get('/espace/formules', value ? { code: value } : {}, { preserveScroll: true, preserveState: true });

    return (
        <MemberLayout title="Formules">
            <h1 className="h-display mb-1 text-4xl">Formules</h1>
            <p className="mb-4 text-sm text-muted">
                {can_trial
                    ? "Choisis ta formule, un drop-in ou ta séance d'essai, et paie en ligne."
                    : 'Choisis ta formule ou un drop-in, et paie en ligne.'}
            </p>

            <form
                className="card mb-5 flex items-end gap-2 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    apply(typed.trim());
                }}
            >
                <Field label="Code promo" className="flex-1">
                    <input
                        className="field uppercase"
                        value={typed}
                        onChange={(e) => setTyped(e.target.value)}
                        placeholder="ex. BIENVENUE"
                        maxLength={40}
                    />
                </Field>
                <button className="btn">Appliquer</button>
                {code && (
                    <button
                        type="button"
                        className="btn btn-ghost"
                        onClick={() => {
                            setTyped('');
                            apply('');
                        }}
                    >
                        Retirer
                    </button>
                )}
            </form>

            <h2 className="label">Formules</h2>
            {items.length === 0 ? (
                <Empty>La box ne vend pas encore de formule en ligne : passe à l'accueil.</Empty>
            ) : (
                <div className="mb-6 grid grid-cols-1 gap-3 sm:grid-cols-2">
                    {items.map(({ offer, quote, promo_error }) => (
                        <div key={offer.id} className="card flex flex-col p-4">
                            <Badge tone={offer.kind === 'membership' ? 'volt' : 'info'}>{offerKindLabel[offer.kind]}</Badge>
                            <h3 className="h-display mt-2 text-2xl">{offer.name}</h3>
                            <div className="h-display mt-1 text-3xl text-volt-text">
                                {euros(offer.price_cents)}
                                {offer.kind === 'membership' && <span className="text-base text-muted"> /mois</span>}
                            </div>
                            <ul className="mt-2 space-y-0.5 text-xs text-muted">
                                {offer.commitment_months > 0 && <li>Engagement {offer.commitment_months} mois</li>}
                                {bookingRules(offer).map((r) => (
                                    <li key={r}>{r}</li>
                                ))}
                                {offer.sessions_count && <li>{offer.sessions_count} séance(s)</li>}
                                {offer.validity_days && <li>Valable {offer.validity_days} jours</li>}
                            </ul>
                            {offer.description && <p className="mt-2 text-xs text-faint">{offer.description}</p>}
                            <dl className="mt-3 space-y-1 rounded-lg bg-surface-2 p-3 text-sm">
                                {quote.first_cents !== offer.price_cents && (
                                    <Line label="Premier mois (prorata)" cents={quote.first_cents} />
                                )}
                                {quote.fee_cents > 0 && <Line label="Frais d'inscription" cents={quote.fee_cents} />}
                                {quote.discount_cents > 0 && (
                                    <Line label={`Code ${quote.code}`} cents={-quote.discount_cents} />
                                )}
                                <div className="flex justify-between border-t border-line pt-1 font-semibold">
                                    <dt>À payer aujourd'hui</dt>
                                    <dd>{euros(quote.total_cents)}</dd>
                                </div>
                            </dl>
                            {promo_error && <p className="mt-2 text-xs text-warn">{promo_error}</p>}
                            <button
                                className="btn btn-primary mt-3"
                                disabled={processing}
                                onClick={() =>
                                    buy({ kind: 'offer', offer_id: offer.id, code: promo_error ? '' : (quote.code ?? '') })
                                }
                            >
                                {quote.total_cents > 0 || offer.kind === 'membership' ? 'Payer en ligne' : 'Obtenir'}
                            </button>
                        </div>
                    ))}
                </div>
            )}

            <Card title="Un cours à l'unité">
                {open.length === 0 ? (
                    <p className="text-sm text-muted">Aucun cours avec de la place dans les prochains jours.</p>
                ) : (
                    <div className="space-y-3">
                        <Field label="Cours">
                            <select className="field" value={classId} onChange={(e) => setClassId(Number(e.target.value))}>
                                {open.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {classLabel(c)} · {c.capacity - (c.bookings_count ?? 0)} place(s)
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <div className="flex flex-wrap gap-2">
                            <button
                                className="btn btn-primary"
                                disabled={processing || !classId}
                                onClick={() => buy({ kind: 'dropin', class_id: classId })}
                            >
                                Drop-in · {euros(prices.dropin)}
                            </button>
                            {can_trial && (
                                <button
                                    className="btn"
                                    disabled={processing || !classId}
                                    onClick={() => buy({ kind: 'trial', class_id: classId })}
                                >
                                    Séance d'essai · {prices.trial > 0 ? euros(prices.trial) : 'offerte'}
                                </button>
                            )}
                        </div>
                        <p className="text-xs text-faint">
                            La place est réservée dès que le paiement est confirmé. Les codes promo s'appliquent aux
                            formules.
                        </p>
                    </div>
                )}
            </Card>
        </MemberLayout>
    );
}

function Line({ label, cents }: { label: string; cents: number }) {
    return (
        <div className={`flex justify-between ${cents < 0 ? 'text-volt-text' : 'text-muted'}`}>
            <dt>{label}</dt>
            <dd>{cents < 0 ? `− ${euros(-cents)}` : euros(cents)}</dd>
        </div>
    );
}
