import { router, useForm } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import { useFeatures } from '@/lib/features';
import type { BoxSettings, DunningStep } from '@/lib/types';
import { Card, Field, Icon, PageHeader, settingsTabs, Tabs, Toggle } from '@/lib/ui';

interface Props {
    box: BoxSettings;
    templates: { key: string; label: string }[];
    vatExemptMention: string;
    paymentAccount: { needed: boolean; connected: boolean; ready: boolean; provider: string };
}

// Rates are kept in hundredths of a percent: 2000 is 20 %, 550 is 5,5 %.
const rates = [
    [2000, '20 %'],
    [1000, '10 %'],
    [550, '5,5 %'],
    [210, '2,1 %'],
    [0, '0 %'],
] as const;

export default function BillingSettings({ box, templates, vatExemptMention, paymentAccount }: Props) {
    const has = useFeatures();
    const form = useForm({
        legal_name: box.legal_name,
        legal_form: box.legal_form,
        siret: box.siret,
        vat_number: box.vat_number,
        vat_exempt: box.vat_exempt,
        vat_rate_services: box.vat_rate_services,
        vat_rate_goods: box.vat_rate_goods,
        invoice_footer: box.invoice_footer,
        invoice_email: box.invoice_email,
        dunning_steps: (box.dunning_steps ?? []) as DunningStep[],
        dunning_suspend_days: box.dunning_suspend_days,
    });
    const errors = form.errors as Record<string, string | undefined>;
    const steps = form.data.dunning_steps;
    const setStep = (i: number, patch: Partial<DunningStep>) =>
        form.setData(
            'dunning_steps',
            steps.map((s, j) => (j === i ? { ...s, ...patch } : s)),
        );
    const text = (
        key: 'legal_name' | 'legal_form' | 'siret' | 'vat_number',
        label: string,
        hint?: string,
        placeholder?: string,
    ) => (
        <Field label={label} error={errors[key]} hint={hint}>
            <input
                className="field"
                value={form.data[key]}
                placeholder={placeholder}
                onChange={(e) => form.setData(key, e.target.value)}
            />
        </Field>
    );
    const rate = (key: 'vat_rate_services' | 'vat_rate_goods', label: string, hint: string) => (
        <Field label={label} error={errors[key]} hint={hint}>
            <select
                className="field"
                value={form.data[key]}
                disabled={form.data.vat_exempt}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            >
                {rates.map(([v, l]) => (
                    <option key={v} value={v}>
                        {l}
                    </option>
                ))}
            </select>
        </Field>
    );

    return (
        <AppLayout title="Facturation & relances">
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/parametres/facturation', { preserveScroll: true });
                }}
            >
                <PageHeader
                    title="Paramètres de la box"
                    actions={
                        <button className="btn btn-primary" disabled={form.processing}>
                            Enregistrer
                        </button>
                    }
                />
                <Tabs tabs={settingsTabs} current="billing" />
                {paymentAccount.needed && <PaymentAccountCard account={paymentAccount} />}
                <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
                    <Card title="Mentions légales des factures">
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                            {text(
                                'legal_name',
                                'Raison sociale',
                                'Laissée vide, le nom de la box est utilisé',
                                'ex. Les Docks Fitness SAS',
                            )}
                            {text('siret', 'SIRET', '14 chiffres')}
                            <div className="sm:col-span-2">
                                {text(
                                    'legal_form',
                                    'Forme juridique, capital, RCS',
                                    undefined,
                                    'ex. SAS au capital de 10 000 € · RCS Lyon 912 345 678',
                                )}
                            </div>
                            <Field
                                label="Pied de page des factures"
                                error={errors.invoice_footer}
                                className="sm:col-span-2"
                                hint="Conditions de paiement, coordonnées bancaires…"
                            >
                                <textarea
                                    className="field min-h-20"
                                    value={form.data.invoice_footer}
                                    onChange={(e) => form.setData('invoice_footer', e.target.value)}
                                />
                            </Field>
                        </div>
                        <p className="mt-3 text-xs text-muted">
                            L'adresse, l'e-mail et le téléphone viennent de l'onglet « La box ». Chaque facture garde
                            une copie de ces mentions telles qu'elles étaient le jour où elle a été émise.
                        </p>
                    </Card>
                    <Card title="TVA">
                        <Toggle
                            checked={form.data.vat_exempt}
                            onChange={(v) => form.setData('vat_exempt', v)}
                            label="Franchise en base de TVA"
                        />
                        <p className="mb-3 text-xs text-muted">
                            Les factures portent alors la mention « {vatExemptMention} », sans TVA.
                        </p>
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                            {!form.data.vat_exempt &&
                                text('vat_number', 'N° de TVA intracommunautaire', undefined, 'FR…')}
                            {rate(
                                'vat_rate_services',
                                'Taux des abonnements et séances',
                                'Accès à la box, cours, frais d’inscription',
                            )}
                            {rate('vat_rate_goods', 'Taux de la boutique', 'Articles vendus en caisse')}
                        </div>
                        <div className="mt-3 border-t border-line pt-3">
                            <Toggle
                                checked={form.data.invoice_email}
                                onChange={(v) => form.setData('invoice_email', v)}
                                label="Envoyer chaque facture et avoir par e-mail au client"
                            />
                            <p className="text-xs text-muted">
                                Avec le modèle « Facture ou avoir », PDF en pièce jointe. On peut aussi l'envoyer à la
                                main depuis Factures & avoirs.
                            </p>
                        </div>
                    </Card>
                    {has('dunning') && (
                        <Card title="Relance des paiements refusés" className="lg:col-span-2">
                            <p className="mb-3 text-sm text-muted">
                                Chaque étape envoie son e-mail une seule fois, le nombre de jours indiqué après le
                                refus. Un paiement réglé ou remis en attente sort des relances. Les textes se modifient
                                (ou se désactivent) dans E-mails & relances.
                            </p>
                            <div className="space-y-2">
                                {steps.map((s, i) => (
                                    <div key={i} className="flex flex-wrap items-end gap-2">
                                        <Field
                                            label={`Étape ${i + 1} : J +`}
                                            error={errors[`dunning_steps.${i}.days`]}
                                            className="w-28"
                                        >
                                            <input
                                                type="number"
                                                min={1}
                                                max={120}
                                                className="field"
                                                value={s.days}
                                                onChange={(e) => setStep(i, { days: Number(e.target.value) })}
                                            />
                                        </Field>
                                        <Field
                                            label="E-mail"
                                            error={errors[`dunning_steps.${i}.template`]}
                                            className="min-w-56 flex-1"
                                        >
                                            <select
                                                className="field"
                                                value={s.template}
                                                onChange={(e) => setStep(i, { template: e.target.value })}
                                            >
                                                {templates.map((t) => (
                                                    <option key={t.key} value={t.key}>
                                                        {t.label}
                                                    </option>
                                                ))}
                                            </select>
                                        </Field>
                                        <button
                                            type="button"
                                            className="btn mb-0.5"
                                            aria-label="Retirer l'étape"
                                            onClick={() =>
                                                form.setData(
                                                    'dunning_steps',
                                                    steps.filter((_, j) => j !== i),
                                                )
                                            }
                                        >
                                            <Icon name="trash" className="size-4" />
                                        </button>
                                    </div>
                                ))}
                                {steps.length < 5 && (
                                    <button
                                        type="button"
                                        className="btn btn-sm"
                                        onClick={() =>
                                            form.setData('dunning_steps', [
                                                ...steps,
                                                {
                                                    days: (steps.at(-1)?.days ?? 0) + 7,
                                                    template:
                                                        templates[Math.min(steps.length, templates.length - 1)]?.key ??
                                                        '',
                                                },
                                            ])
                                        }
                                    >
                                        <Icon name="plus" className="size-4" /> Ajouter une étape
                                    </button>
                                )}
                            </div>
                            <div className="mt-4 border-t border-line pt-3">
                                <Field
                                    label="Suspendre les nouvelles réservations après (jours)"
                                    error={errors.dunning_suspend_days}
                                    hint="0 pour ne jamais suspendre. L'adhérent voit pourquoi dans son espace, la suspension se lève dès que le paiement est réglé, et l'accueil peut toujours forcer une inscription."
                                    className="max-w-md"
                                >
                                    <input
                                        type="number"
                                        min={0}
                                        max={120}
                                        className="field"
                                        value={form.data.dunning_suspend_days}
                                        onChange={(e) => form.setData('dunning_suspend_days', Number(e.target.value))}
                                    />
                                </Field>
                            </div>
                        </Card>
                    )}
                </div>
            </form>
        </AppLayout>
    );
}

// The box's own Stripe account, where the members' payments land (Stripe Connect): the owner opens
// it on Stripe's pages, and online payment opens once Stripe has checked it.
function PaymentAccountCard({ account }: { account: Props['paymentAccount'] }) {
    const [label, text] = account.ready
        ? ['Actif', `Les paiements en ligne des adhérents arrivent sur le compte ${account.provider} de la box.`]
        : account.connected
          ? [
                'En vérification',
                `${account.provider} vérifie le compte de la box. S'il manque une information, reprends l'inscription.`,
            ]
          : [
                'Non relié',
                `Relie le compte ${account.provider} de la box pour que les adhérents paient en ligne : l'argent arrive directement sur ce compte.`,
            ];
    return (
        <Card title="Paiement en ligne" className="mb-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="min-w-0 basis-64 grow">
                    <div className={`text-sm font-semibold ${account.ready ? 'text-volt-text' : 'text-muted'}`}>
                        {label}
                    </div>
                    <p className="text-sm text-muted">{text}</p>
                </div>
                {!account.ready && (
                    <button
                        type="button"
                        className="btn btn-primary"
                        onClick={() => router.post('/parametres/paiement-en-ligne')}
                    >
                        {account.connected ? "Reprendre l'inscription" : `Relier un compte ${account.provider}`}
                    </button>
                )}
            </div>
        </Card>
    );
}
