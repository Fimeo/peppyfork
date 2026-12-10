import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import CommTabs from '@/components/CommTabs';
import AppLayout from '@/layouts/AppLayout';
import { dateTime } from '@/lib/format';
import type { EmailTemplate, Offer, Paginated, SentEmail } from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal, PageHeader, Pagination, statusTone } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Definition {
    key: string;
    label: string;
    setting: string;
    placeholders: string[];
}

interface Props {
    templates: EmailTemplate[];
    definitions: Definition[];
    sent: Paginated<SentEmail>;
    filters: { statut: string; q: string };
    offers: Offer[];
}

export default function Emails({ templates, definitions, sent, filters, offers }: Props) {
    const [editing, setEditing] = useState<{ tpl: EmailTemplate; def: Definition } | null>(null);
    const [campaign, setCampaign] = useState(false);
    const [reading, setReading] = useState<SentEmail | null>(null);
    return (
        <AppLayout title="E-mails">
            <PageHeader
                title="E-mails"
                subtitle="Les e-mails automatiques de la box, modifiables, et ceux envoyés."
                actions={
                    <button className="btn btn-primary" onClick={() => setCampaign(true)}>
                        <Icon name="send" className="size-4" /> Envoyer un e-mail groupé
                    </button>
                }
            />
            <CommTabs current="emails" />
            <div className="grid grid-cols-1 gap-5 lg:grid-cols-5">
                <Card title="Modèles" padded={false} className="lg:col-span-2">
                    <ul className="divide-y divide-line">
                        {definitions.map((d) => {
                            const tpl = templates.find((t) => t.key === d.key);
                            if (!tpl) return null;
                            return (
                                <li key={d.key}>
                                    <button onClick={() => setEditing({ tpl, def: d })} className="flex w-full items-center justify-between gap-2 px-4 py-2.5 text-left hover:bg-surface-2">
                                        <span className="min-w-0">
                                            <span className="block truncate text-sm font-semibold">{d.label}</span>
                                            <span className="block truncate text-xs text-muted">{tpl.subject}</span>
                                        </span>
                                        {tpl.enabled ? <Badge tone="ok">Actif</Badge> : <Badge>Coupé</Badge>}
                                    </button>
                                </li>
                            );
                        })}
                    </ul>
                </Card>
                <Card title="Envoyés" padded={false} className="lg:col-span-3">
                    <div className="flex gap-2 border-b border-line p-3">
                        <select className="field w-auto" value={filters.statut} onChange={(e) => router.get('/emails', { ...filters, statut: e.target.value }, { preserveState: true, preserveScroll: true })}>
                            <option value="">Tous</option>
                            <option value="sent">Envoyés</option>
                            <option value="queued">En file</option>
                            <option value="failed">Échecs</option>
                        </select>
                        <input className="field" placeholder="Destinataire ou objet…" defaultValue={filters.q} onKeyDown={(e) => e.key === 'Enter' && router.get('/emails', { ...filters, q: (e.target as HTMLInputElement).value }, { preserveState: true })} />
                    </div>
                    {sent.data.length === 0 && <Empty>Aucun e-mail.</Empty>}
                    <ul className="divide-y divide-line text-sm">
                        {sent.data.map((e) => (
                            <li key={e.id}>
                                <button onClick={() => setReading(e)} className="flex w-full items-center justify-between gap-2 px-4 py-2.5 text-left hover:bg-surface-2">
                                    <span className="min-w-0">
                                        <span className="block truncate font-semibold">{e.subject}</span>
                                        <span className="block truncate text-xs text-muted">
                                            {e.to_email} · {dateTime(e.created_at)}
                                        </span>
                                    </span>
                                    <Badge tone={statusTone[e.status]}>{e.status === 'sent' ? 'Envoyé' : e.status === 'failed' ? 'Échec' : 'En file'}</Badge>
                                </button>
                            </li>
                        ))}
                    </ul>
                    <Pagination page={sent} />
                </Card>
            </div>
            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing?.def.label ?? ''} wide>
                {editing && <TemplateForm tpl={editing.tpl} def={editing.def} onDone={() => setEditing(null)} />}
            </Modal>
            <Modal open={campaign} onClose={() => setCampaign(false)} title="E-mail groupé">
                {campaign && <CampaignForm offers={offers} onDone={() => setCampaign(false)} />}
            </Modal>
            <Modal open={reading !== null} onClose={() => setReading(null)} title={reading?.subject ?? ''}>
                {reading && (
                    <div className="space-y-3 text-sm">
                        <p className="text-muted">
                            À {reading.to_email} · {dateTime(reading.created_at)}
                        </p>
                        {reading.error && <p className="rounded-lg bg-danger/10 p-3 text-danger">{reading.error}</p>}
                        <p className="rounded-lg bg-surface-2 p-4 whitespace-pre-line">{reading.body}</p>
                    </div>
                )}
            </Modal>
        </AppLayout>
    );
}

function TemplateForm({ tpl, def, onDone }: { tpl: EmailTemplate; def: Definition; onDone: () => void }) {
    const form = useForm({ subject: tpl.subject, body: tpl.body, enabled: tpl.enabled, reset: false });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/emails/modeles/${tpl.id}`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            {def.setting && <p className="rounded-lg bg-surface-2 p-3 text-xs text-muted">Cet e-mail part aussi selon le réglage « notifications » dans Paramètres.</p>}
            <Field label="Objet" error={form.errors.subject}>
                <input className="field" value={form.data.subject} onChange={(e) => form.setData('subject', e.target.value)} />
            </Field>
            <Field label="Texte" error={form.errors.body}>
                <textarea className="field font-mono text-sm" rows={9} value={form.data.body} onChange={(e) => form.setData('body', e.target.value)} />
            </Field>
            <div className="flex flex-wrap gap-1">
                {def.placeholders.map((p) => (
                    <button type="button" key={p} className="rounded-md bg-surface-3 px-2 py-0.5 font-mono text-xs text-volt-text" onClick={() => form.setData('body', form.data.body + `{{${p}}}`)}>
                        {`{{${p}}}`}
                    </button>
                ))}
            </div>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.enabled} onChange={(e) => form.setData('enabled', e.target.checked)} className="accent-volt-text" /> E-mail actif
            </label>
            <div className="flex flex-wrap justify-between gap-2">
                <div className="flex gap-2">
                    <button type="button" className="btn" onClick={() => router.post('/emails/test', { key: tpl.key }, { preserveScroll: true })}>
                        M'envoyer un test
                    </button>
                    <button
                        type="button"
                        className="btn"
                        onClick={async () => {
                            if (!(await ask('Remplacer ce modèle par le texte d’origine ?'))) return;
                            form.transform((d) => ({ ...d, reset: true }));
                            form.put(`/emails/modeles/${tpl.id}`, { preserveScroll: true, onSuccess: onDone });
                        }}
                    >
                        Texte d'origine
                    </button>
                </div>
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}

function CampaignForm({ offers, onDone }: { offers: Offer[]; onDone: () => void }) {
    const form = useForm({ segment: 'active', offer_id: offers[0]?.id ?? 0, subject: '', message: '' });
    return (
        <form
            onSubmit={async (e) => {
                e.preventDefault();
                if (await ask({ message: 'Envoyer cet e-mail maintenant ?', confirm: 'Envoyer' })) form.post('/emails/campagnes', { preserveScroll: true, onSuccess: (page) => !page.flash.error && onDone() });
            }}
            className="space-y-3"
        >
            <Field label="Destinataires" error={form.errors.segment}>
                <select className="field" value={form.data.segment} onChange={(e) => form.setData('segment', e.target.value)}>
                    <option value="active">Tous les adhérents actifs</option>
                    <option value="inactive">Adhérents actifs absents depuis 14 jours</option>
                    <option value="past_due">Adhérents en impayé</option>
                    <option value="offer">Adhérents d'une formule…</option>
                    <option value="staff">L'équipe (coachs et admins)</option>
                </select>
            </Field>
            {form.data.segment === 'offer' && (
                <Field label="Formule">
                    <select className="field" value={form.data.offer_id} onChange={(e) => form.setData('offer_id', Number(e.target.value))}>
                        {offers.map((o) => (
                            <option key={o.id} value={o.id}>
                                {o.name}
                            </option>
                        ))}
                    </select>
                </Field>
            )}
            <Field label="Objet" error={form.errors.subject}>
                <input className="field" value={form.data.subject} onChange={(e) => form.setData('subject', e.target.value)} required />
            </Field>
            <Field label="Message" error={form.errors.message} hint="« Bonjour {prénom}, » est ajouté automatiquement.">
                <textarea className="field" rows={7} value={form.data.message} onChange={(e) => form.setData('message', e.target.value)} required />
            </Field>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    <Icon name="send" className="size-4" /> Envoyer
                </button>
            </div>
        </form>
    );
}
