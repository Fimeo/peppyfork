import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { useFeatures } from '@/lib/features';
import { bookingRules, euros, offerKindLabel } from '@/lib/format';
import type { Offer } from '@/lib/types';
import { Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';

export default function OffersIndex({
    offers,
    prices,
}: {
    offers: Offer[];
    prices: { dropin: number; trial: number };
}) {
    const has = useFeatures();
    const [editing, setEditing] = useState<Offer | 'new' | null>(null);
    const name = (id: number | null) => {
        const o = offers.find((x) => x.id === id);
        return o && `${o.name} à ${euros(o.price_cents)}`;
    };
    const sections: [string, string, Offer[]][] = [
        ['Proposées aux nouveaux adhérents', '', offers.filter((o) => o.active)],
        [
            'Anciennes formules',
            'Plus proposées, mais conservées par les abonnés qui les ont. Elles restent attribuables à la main, comme tarif spécial.',
            offers.filter((o) => !o.active && (o.subscriptions_count ?? 0) > 0),
        ],
        [
            'Archivées',
            'Plus proposées et sans abonné en cours.',
            offers.filter((o) => !o.active && !o.subscriptions_count),
        ],
    ];
    return (
        <AppLayout title="Formules">
            <PageHeader
                title="Formules"
                subtitle={`Abonnements, cartes et offres d'essai. Prix par défaut hors formule : drop-in ${euros(prices.dropin)}, essai ${euros(prices.trial)} (dans Paramètres).`}
                actions={
                    <>
                        {has('online_sales') && (
                            <Link href="/formules/codes-promo" className="btn">
                                <Icon name="euro" className="size-4" /> Codes promo
                            </Link>
                        )}
                        <button className="btn btn-primary" onClick={() => setEditing('new')}>
                            <Icon name="plus" className="size-4" /> Formule
                        </button>
                    </>
                }
            />
            {sections
                .filter(([, , list]) => list.length > 0)
                .map(([title, hint, list]) => (
                    <section key={title} className="mb-8">
                        <h2 className="label">{title}</h2>
                        {hint && <p className="mb-3 text-xs text-faint">{hint}</p>}
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
                            {list.map((o) => (
                                <button
                                    key={o.id}
                                    onClick={() => setEditing(o)}
                                    className={`card p-5 text-left transition hover:border-volt-text/60 ${o.active ? '' : 'opacity-50'}`}
                                >
                                    <div className="flex items-start justify-between gap-2">
                                        <div>
                                            <Badge
                                                tone={
                                                    o.kind === 'membership'
                                                        ? 'volt'
                                                        : o.kind === 'pack'
                                                          ? 'info'
                                                          : 'muted'
                                                }
                                            >
                                                {offerKindLabel[o.kind]}
                                            </Badge>
                                            <h2 className="h-display mt-2 text-2xl">{o.name}</h2>
                                        </div>
                                        {!o.active ? (
                                            <Badge>Plus proposée</Badge>
                                        ) : (
                                            o.sold_online && <Badge tone="info">En ligne</Badge>
                                        )}
                                    </div>
                                    <div className="h-display mt-3 text-4xl text-volt-text">
                                        {euros(o.price_cents)}
                                        {o.kind === 'membership' && <span className="text-lg text-muted"> /mois</span>}
                                    </div>
                                    <ul className="mt-3 space-y-1 text-sm text-muted">
                                        {o.registration_fee_cents > 0 && (
                                            <li>+ {euros(o.registration_fee_cents)} de frais d'inscription</li>
                                        )}
                                        {o.commitment_months > 0 && <li>Engagement {o.commitment_months} mois</li>}
                                        {bookingRules(o).map((r) => (
                                            <li key={r}>{r}</li>
                                        ))}
                                        {o.sessions_count && <li>{o.sessions_count} séance(s)</li>}
                                        {o.validity_days && <li>Valable {o.validity_days} jours</li>}
                                    </ul>
                                    {o.description && <p className="mt-3 text-xs text-faint">{o.description}</p>}
                                    <div className="mt-4 border-t border-line pt-3 text-sm">
                                        <span className="font-semibold">{o.subscriptions_count ?? 0}</span>{' '}
                                        <span className="text-muted">en cours</span>
                                        {o.replaced_by_id && (
                                            <span className="text-muted">
                                                {' '}
                                                · remplacée par {name(o.replaced_by_id) ?? 'une nouvelle version'}
                                            </span>
                                        )}
                                    </div>
                                </button>
                            ))}
                        </div>
                    </section>
                ))}
            <Modal
                open={editing !== null}
                onClose={() => setEditing(null)}
                title={editing === 'new' ? 'Nouvelle formule' : 'Modifier la formule'}
            >
                {editing !== null && (
                    <OfferForm offer={editing === 'new' ? undefined : editing} onDone={() => setEditing(null)} />
                )}
            </Modal>
        </AppLayout>
    );
}

function OfferForm({ offer, onDone }: { offer?: Offer; onDone: () => void }) {
    const form = useForm({
        name: offer?.name ?? '',
        kind: offer?.kind ?? 'membership',
        description: offer?.description ?? '',
        price_cents: offer?.price_cents ?? 0,
        registration_fee_cents: offer?.registration_fee_cents ?? 0,
        max_sessions: offer?.max_sessions ?? null,
        quota_period: offer?.quota_period ?? ('week' as 'week' | 'month'),
        max_future_bookings: offer?.max_future_bookings ?? null,
        show_workout: offer?.show_workout ?? true,
        show_attendees: offer?.show_attendees ?? true,
        sessions_count: offer?.sessions_count ?? null,
        validity_days: offer?.validity_days ?? null,
        commitment_months: offer?.commitment_months ?? 0,
        active: offer?.active ?? true,
        sold_online: offer?.sold_online ?? false,
        position: offer?.position ?? 10,
    });
    const num = (
        key: 'max_sessions' | 'max_future_bookings' | 'sessions_count' | 'validity_days',
        label: string,
        hint?: string,
    ) => (
        <Field label={label} error={form.errors[key]} hint={hint}>
            <input
                type="number"
                min={1}
                className="field"
                value={form.data[key] ?? ''}
                onChange={(e) => form.setData(key, e.target.value === '' ? null : Number(e.target.value))}
            />
        </Field>
    );
    const money = (key: 'price_cents' | 'registration_fee_cents', label: string) => (
        <Field label={label} error={form.errors[key]}>
            <input
                type="number"
                step="0.01"
                min={0}
                className="field"
                value={form.data[key] / 100}
                onChange={(e) => form.setData(key, Math.round(Number(e.target.value) * 100))}
            />
        </Field>
    );
    const k = form.data.kind;
    const holders = offer?.subscriptions_count ?? 0;
    // A formula members already hold changes through a new version, unless the box corrects it for all...
    const [mode, setMode] = useState<'version' | 'all'>(holders > 0 && !offer?.replaced_by_id ? 'version' : 'all');
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (offer && mode === 'version') form.post(`/formules/${offer.id}/versions`, { onSuccess: onDone });
                else if (offer) form.put(`/formules/${offer.id}`, { onSuccess: onDone });
                else form.post('/formules', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Nom" error={form.errors.name} className="col-span-2">
                <input
                    className="field"
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    required
                />
            </Field>
            <Field label="Type" error={form.errors.kind} className="col-span-2">
                <select
                    className="field"
                    value={k}
                    onChange={(e) => form.setData('kind', e.target.value as Offer['kind'])}
                >
                    {Object.entries(offerKindLabel).map(([value, label]) => (
                        <option key={value} value={value}>
                            {label}
                        </option>
                    ))}
                </select>
            </Field>
            {money('price_cents', k === 'membership' ? 'Prix mensuel (€)' : 'Prix (€)')}
            {money('registration_fee_cents', "Frais d'inscription (€)")}
            {k === 'membership' && (
                <Field label="Engagement (mois)" error={form.errors.commitment_months}>
                    <input
                        type="number"
                        min={0}
                        className="field"
                        value={form.data.commitment_months}
                        onChange={(e) => form.setData('commitment_months', Number(e.target.value))}
                    />
                </Field>
            )}
            {k !== 'membership' && num('sessions_count', 'Nombre de séances')}
            {k !== 'membership' && num('validity_days', 'Validité (jours)')}
            <fieldset className="col-span-2 grid grid-cols-2 gap-3 rounded-xl border border-line p-3">
                <legend className="label px-1">Règles de réservation</legend>
                {num('max_sessions', 'Séances max', 'Vide = illimité')}
                <Field label="Par" error={form.errors.quota_period}>
                    <select
                        className="field"
                        value={form.data.quota_period}
                        onChange={(e) => form.setData('quota_period', e.target.value as 'week' | 'month')}
                    >
                        <option value="week">semaine</option>
                        <option value="month">mois</option>
                    </select>
                </Field>
                <div className="col-span-2">
                    {num(
                        'max_future_bookings',
                        "Réservations à l'avance en même temps",
                        'Vide = pas de limite. Ex. 2 : il faut avoir fait une séance pour en réserver une 3e.',
                    )}
                </div>
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.show_workout}
                        onChange={(e) => form.setData('show_workout', e.target.checked)}
                        className="accent-volt-text"
                    />{' '}
                    Voit le WOD à l'avance (s'il est publié aux adhérents)
                </label>
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.show_attendees}
                        onChange={(e) => form.setData('show_attendees', e.target.checked)}
                        className="accent-volt-text"
                    />{' '}
                    Voit qui est inscrit aux cours
                </label>
                <p className="col-span-2 text-xs text-faint">
                    Ces règles s'appliquent quand l'adhérent réserve lui-même et quand l'accueil l'inscrit sans cocher «
                    Forcer ».
                </p>
            </fieldset>
            <Field label="Description" className="col-span-2">
                <textarea
                    className="field"
                    rows={2}
                    value={form.data.description}
                    onChange={(e) => form.setData('description', e.target.value)}
                />
            </Field>
            <Field label="Ordre d'affichage">
                <input
                    type="number"
                    className="field"
                    value={form.data.position}
                    onChange={(e) => form.setData('position', Number(e.target.value))}
                />
            </Field>
            <label className="flex items-end gap-2 pb-2 text-sm">
                <input
                    type="checkbox"
                    checked={form.data.active}
                    onChange={(e) => form.setData('active', e.target.checked)}
                    className="accent-volt-text"
                />{' '}
                En vente
            </label>
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    checked={form.data.sold_online}
                    onChange={(e) => form.setData('sold_online', e.target.checked)}
                    className="accent-volt-text"
                />{' '}
                Vendable en ligne : les adhérents l'achètent et la paient depuis leur espace
            </label>
            {offer && holders > 0 && !offer.replaced_by_id && (
                <fieldset className="col-span-2 space-y-2 rounded-xl border border-line p-3 text-sm">
                    <legend className="label px-1">{holders} abonné(s) ont cette formule</legend>
                    <label className="flex items-start gap-2">
                        <input
                            type="radio"
                            checked={mode === 'version'}
                            onChange={() => setMode('version')}
                            className="mt-1 accent-volt-text"
                        />
                        <span>
                            Nouvelle version pour les nouveaux adhérents
                            <span className="block text-xs text-faint">
                                Les abonnés actuels gardent l'ancienne formule, son tarif et ses règles. L'ancienne
                                n'est plus proposée.
                            </span>
                        </span>
                    </label>
                    <label className="flex items-start gap-2">
                        <input
                            type="radio"
                            checked={mode === 'all'}
                            onChange={() => setMode('all')}
                            className="mt-1 accent-volt-text"
                        />
                        <span>
                            Corriger pour tout le monde
                            <span className="block text-xs text-faint">
                                Nom, description et règles de réservation s'appliquent aussi aux abonnés actuels. Leur
                                tarif ne change pas.
                            </span>
                        </span>
                    </label>
                </fieldset>
            )}
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
