import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { date, euros } from '@/lib/format';
import type { Offer, PromoCode } from '@/lib/types';
import { Badge, Empty, Field, Icon, Modal, PageHeader } from '@/lib/ui';

const discount = (p: Pick<PromoCode, 'discount_kind' | 'discount_value'>) =>
    p.discount_kind === 'percent' ? `−${p.discount_value} %` : `−${euros(p.discount_value)}`;

export default function PromoCodes({ codes, offers }: { codes: PromoCode[]; offers: Offer[] }) {
    const [editing, setEditing] = useState<PromoCode | 'new' | null>(null);
    const offerName = (id: number) => offers.find((o) => o.id === id)?.name ?? 'Ancienne formule';
    return (
        <AppLayout title="Codes promo">
            <PageHeader
                title="Codes promo"
                subtitle="Réduction sur le premier paiement d'une formule (le premier mois d'un abonnement), en ligne ou à l'accueil."
                actions={
                    <>
                        <Link href="/formules" className="btn">
                            Formules
                        </Link>
                        <button className="btn btn-primary" onClick={() => setEditing('new')}>
                            <Icon name="plus" className="size-4" /> Code promo
                        </button>
                    </>
                }
            />
            {codes.length === 0 ? (
                <Empty>Aucun code promo pour l'instant.</Empty>
            ) : (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {codes.map((p) => (
                        <button
                            key={p.id}
                            onClick={() => setEditing(p)}
                            className={`card p-5 text-left transition hover:border-volt-text/60 ${p.active ? '' : 'opacity-50'}`}
                        >
                            <div className="flex items-start justify-between gap-2">
                                <h2 className="h-display text-2xl">{p.code}</h2>
                                {p.active ? <Badge tone="volt">Actif</Badge> : <Badge>Désactivé</Badge>}
                            </div>
                            <div className="h-display mt-1 text-3xl text-volt-text">{discount(p)}</div>
                            {p.description && <p className="mt-1 text-xs text-faint">{p.description}</p>}
                            <ul className="mt-3 space-y-1 text-sm text-muted">
                                <li>
                                    {p.starts_on || p.ends_on
                                        ? `Valable ${p.starts_on ? `du ${date(p.starts_on)} ` : ''}${p.ends_on ? `jusqu'au ${date(p.ends_on)}` : ''}`
                                        : 'Sans date limite'}
                                </li>
                                <li>
                                    {p.offer_ids.length === 0
                                        ? 'Toutes les formules'
                                        : p.offer_ids.map(offerName).join(', ')}
                                </li>
                                {p.once_per_member && <li>Une fois par adhérent</li>}
                                {p.first_subscription_only && <li>Premier abonnement seulement</li>}
                            </ul>
                            <div className="mt-4 border-t border-line pt-3 text-sm">
                                <span className="font-semibold">{p.subscriptions_count ?? 0}</span>
                                {p.max_uses ? ` / ${p.max_uses}` : ''} <span className="text-muted">utilisation(s)</span>
                            </div>
                        </button>
                    ))}
                </div>
            )}
            <Modal
                open={editing !== null}
                onClose={() => setEditing(null)}
                title={editing === 'new' ? 'Nouveau code promo' : 'Modifier le code promo'}
            >
                {editing !== null && (
                    <PromoForm
                        promo={editing === 'new' ? undefined : editing}
                        offers={offers}
                        onDone={() => setEditing(null)}
                    />
                )}
            </Modal>
        </AppLayout>
    );
}

function PromoForm({ promo, offers, onDone }: { promo?: PromoCode; offers: Offer[]; onDone: () => void }) {
    const form = useForm({
        code: promo?.code ?? '',
        description: promo?.description ?? '',
        discount_kind: promo?.discount_kind ?? ('percent' as PromoCode['discount_kind']),
        discount_value: promo?.discount_value ?? 10,
        starts_on: promo?.starts_on ?? null,
        ends_on: promo?.ends_on ?? null,
        max_uses: promo?.max_uses ?? null,
        once_per_member: promo?.once_per_member ?? true,
        first_subscription_only: promo?.first_subscription_only ?? false,
        offer_ids: promo?.offer_ids ?? [],
        active: promo?.active ?? true,
    });
    const percent = form.data.discount_kind === 'percent';
    const toggleOffer = (id: number) =>
        form.setData(
            'offer_ids',
            form.data.offer_ids.includes(id) ? form.data.offer_ids.filter((x) => x !== id) : [...form.data.offer_ids, id],
        );
    const check = (key: 'once_per_member' | 'first_subscription_only' | 'active', label: string) => (
        <label className="col-span-2 flex items-center gap-2 text-sm">
            <input
                type="checkbox"
                checked={form.data[key]}
                onChange={(e) => form.setData(key, e.target.checked)}
                className="accent-volt-text"
            />
            {label}
        </label>
    );
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (promo) form.put(`/formules/codes-promo/${promo.id}`, { onSuccess: onDone });
                else form.post('/formules/codes-promo', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Code" error={form.errors.code} hint="Lettres, chiffres, - et _">
                <input
                    className="field uppercase"
                    value={form.data.code}
                    onChange={(e) => form.setData('code', e.target.value.toUpperCase())}
                    required
                    maxLength={40}
                />
            </Field>
            <Field label="Description" error={form.errors.description}>
                <input
                    className="field"
                    value={form.data.description}
                    onChange={(e) => form.setData('description', e.target.value)}
                    placeholder="ex. Rentrée 2027"
                />
            </Field>
            <Field label="Réduction" error={form.errors.discount_kind}>
                <select
                    className="field"
                    value={form.data.discount_kind}
                    onChange={(e) => form.setData('discount_kind', e.target.value as PromoCode['discount_kind'])}
                >
                    <option value="percent">Pourcentage</option>
                    <option value="amount">Montant fixe</option>
                </select>
            </Field>
            <Field label={percent ? 'Pourcentage (%)' : 'Montant (€)'} error={form.errors.discount_value}>
                <input
                    type="number"
                    min={percent ? 1 : 0.01}
                    max={percent ? 100 : undefined}
                    step={percent ? 1 : 0.01}
                    className="field"
                    value={percent ? form.data.discount_value : form.data.discount_value / 100}
                    onChange={(e) =>
                        form.setData(
                            'discount_value',
                            percent ? Number(e.target.value) : Math.round(Number(e.target.value) * 100),
                        )
                    }
                />
            </Field>
            <Field label="Valable du" error={form.errors.starts_on}>
                <input
                    type="date"
                    className="field"
                    value={form.data.starts_on ?? ''}
                    onChange={(e) => form.setData('starts_on', e.target.value || null)}
                />
            </Field>
            <Field label="Jusqu'au" error={form.errors.ends_on}>
                <input
                    type="date"
                    className="field"
                    value={form.data.ends_on ?? ''}
                    onChange={(e) => form.setData('ends_on', e.target.value || null)}
                />
            </Field>
            <Field label="Utilisations max" error={form.errors.max_uses} hint="Vide = sans limite" className="col-span-2">
                <input
                    type="number"
                    min={1}
                    className="field"
                    value={form.data.max_uses ?? ''}
                    onChange={(e) => form.setData('max_uses', e.target.value === '' ? null : Number(e.target.value))}
                />
            </Field>
            <fieldset className="col-span-2 rounded-xl border border-line p-3">
                <legend className="label px-1">Formules concernées</legend>
                <p className="mb-2 text-xs text-faint">Aucune cochée = toutes les formules.</p>
                <div className="grid grid-cols-1 gap-1 sm:grid-cols-2">
                    {offers.map((o) => (
                        <label key={o.id} className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.offer_ids.includes(o.id)}
                                onChange={() => toggleOffer(o.id)}
                                className="accent-volt-text"
                            />
                            {o.name}
                        </label>
                    ))}
                </div>
                {form.errors.offer_ids && <p className="mt-1 text-xs text-danger">{form.errors.offer_ids}</p>}
            </fieldset>
            {check('once_per_member', 'Une seule utilisation par adhérent')}
            {check('first_subscription_only', 'Réservé à un premier abonnement (hors essai et drop-in)')}
            {check('active', 'Actif')}
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
