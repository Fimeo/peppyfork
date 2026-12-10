import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import CommTabs from '@/components/CommTabs';
import AppLayout from '@/layouts/AppLayout';
import { dateTime, fullName, relative } from '@/lib/format';
import type { ReminderRule, User } from '@/lib/types';
import { Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface RuleView extends ReminderRule {
    targets: { user: User; reason: string }[];
    sent_30: number;
}

const kindLabel: Record<string, string> = {
    inactive: "Pas venu depuis X jours",
    frequency_drop: 'Fréquence en baisse',
    expiring: 'Abonnement qui se termine dans X jours',
    trial_followup: "X jours après la séance d'essai",
    birthday: 'Anniversaire',
};

export default function Reminders({ rules, templates }: { rules: RuleView[]; templates: string[] }) {
    const [editing, setEditing] = useState<ReminderRule | 'new' | null>(null);
    const [open, setOpen] = useState<number | null>(rules[0]?.id ?? null);
    return (
        <AppLayout title="Relances">
            <PageHeader
                title="Relances automatiques"
                subtitle="Envoyées chaque matin à 10 h aux adhérents concernés. Un même adhérent n'est pas relancé deux fois pendant le délai de repos."
                actions={
                    <button className="btn btn-primary" onClick={() => setEditing('new')}>
                        <Icon name="plus" className="size-4" /> Règle
                    </button>
                }
            />
            <CommTabs current="reminders" />
            <div className="space-y-3">
                {rules.map((r) => (
                    <section key={r.id} className={`card ${r.active ? '' : 'opacity-60'}`}>
                        <header className="flex flex-wrap items-center justify-between gap-3 p-4">
                            <button className="min-w-0 flex-1 text-left" onClick={() => setOpen(open === r.id ? null : r.id)}>
                                <div className="flex flex-wrap items-center gap-2">
                                    <h2 className="h-display text-xl">{r.name}</h2>
                                    {r.active ? <Badge tone="ok">Active</Badge> : <Badge>En pause</Badge>}
                                </div>
                                <div className="text-xs text-muted">
                                    {kindLabel[r.kind]}
                                    {r.kind !== 'birthday' && ` · ${r.days} j`}
                                    {r.kind === 'frequency_drop' && ` · baisse ≥ ${r.drop_percent} %`} · repos {r.cooldown_days} j · modèle « {r.template_key} »
                                    {r.last_run_at && ` · dernier envoi ${relative(r.last_run_at)}`} · {r.sent_30} envoi(s) sur 30 j
                                </div>
                            </button>
                            <div className="flex items-center gap-2">
                                <span className="h-display text-3xl text-warn">{r.targets.length}</span>
                                <span className="text-xs text-muted">à relancer</span>
                                <button className="btn btn-sm" onClick={() => setEditing(r)}>
                                    <Icon name="edit" className="size-3.5" />
                                </button>
                                <button
                                    className="btn btn-sm btn-primary"
                                    disabled={r.targets.length === 0}
                                    onClick={() => ask(`Envoyer ${r.targets.length} e-mail(s) maintenant ?`).then((ok) => ok && router.post(`/relances/${r.id}/envoi`, {}, { preserveScroll: true }))}
                                >
                                    <Icon name="send" className="size-3.5" /> Envoyer
                                </button>
                            </div>
                        </header>
                        {open === r.id && r.targets.length > 0 && (
                            <ul className="divide-y divide-line border-t border-line text-sm">
                                {r.targets.map((t) => (
                                    <li key={t.user.id}>
                                        <Link href={`/adherents/${t.user.id}`} className="flex items-center justify-between gap-2 px-4 py-2 hover:bg-surface-2">
                                            <span className="font-semibold">{fullName(t.user)}</span>
                                            <span className="text-xs text-muted">{t.reason}</span>
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                ))}
            </div>
            <p className="mt-4 text-xs text-faint">Les e-mails envoyés sont visibles dans l'onglet « Modèles & envois » et sur la fiche de chaque adhérent. Dernière mise à jour : {dateTime(new Date().toISOString())}</p>
            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? 'Nouvelle règle' : 'Modifier la règle'}>
                {editing !== null && <RuleForm rule={editing === 'new' ? undefined : editing} templates={templates} onDone={() => setEditing(null)} />}
            </Modal>
        </AppLayout>
    );
}

function RuleForm({ rule, templates, onDone }: { rule?: ReminderRule; templates: string[]; onDone: () => void }) {
    const form = useForm({
        name: rule?.name ?? '',
        kind: rule?.kind ?? 'inactive',
        days: rule?.days ?? 14,
        drop_percent: rule?.drop_percent ?? 50,
        cooldown_days: rule?.cooldown_days ?? 21,
        template_key: rule?.template_key ?? 'reminder_inactive',
        active: rule?.active ?? true,
    });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (rule) form.put(`/relances/${rule.id}`, { preserveScroll: true, onSuccess: onDone });
                else form.post('/relances', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Nom" error={form.errors.name} className="col-span-2">
                <input className="field" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
            </Field>
            <Field label="Déclencheur" className="col-span-2" error={form.errors.kind}>
                <select className="field" value={form.data.kind} onChange={(e) => form.setData('kind', e.target.value as ReminderRule['kind'])}>
                    {Object.entries(kindLabel).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Jours (X)" error={form.errors.days} hint={form.data.kind === 'frequency_drop' ? 'Période comparée à la précédente' : undefined}>
                <input type="number" className="field" value={form.data.days} onChange={(e) => form.setData('days', Number(e.target.value))} />
            </Field>
            {form.data.kind === 'frequency_drop' ? (
                <Field label="Baisse minimale (%)" error={form.errors.drop_percent}>
                    <input type="number" className="field" value={form.data.drop_percent} onChange={(e) => form.setData('drop_percent', Number(e.target.value))} />
                </Field>
            ) : (
                <span />
            )}
            <Field label="Repos entre 2 relances (j)" error={form.errors.cooldown_days}>
                <input type="number" className="field" value={form.data.cooldown_days} onChange={(e) => form.setData('cooldown_days', Number(e.target.value))} />
            </Field>
            <Field label="Modèle d'e-mail" error={form.errors.template_key}>
                <select className="field" value={form.data.template_key} onChange={(e) => form.setData('template_key', e.target.value)}>
                    {templates.map((t) => (
                        <option key={t}>{t}</option>
                    ))}
                </select>
            </Field>
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.active} onChange={(e) => form.setData('active', e.target.checked)} className="accent-volt-text" /> Envoi automatique chaque jour
            </label>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
