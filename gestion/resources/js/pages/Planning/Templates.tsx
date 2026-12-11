import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { useFeatures } from '@/lib/features';
import { fullName, todayISO } from '@/lib/format';
import type { ClassType, ScheduleTemplate, User } from '@/lib/types';
import { Badge, Card, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { revealOptions } from '@/lib/workout';
import { ask } from '@/lib/confirm';

interface Props {
    templates: ScheduleTemplate[];
    types: ClassType[];
    coaches: User[];
}

const weekdays = ['', 'Lundi', 'Mardi', 'Mercredi', 'Jeudi', 'Vendredi', 'Samedi', 'Dimanche'];

export default function Templates({ templates, types, coaches }: Props) {
    const [editing, setEditing] = useState<ScheduleTemplate | 'new' | null>(null);
    const [typeEditing, setTypeEditing] = useState<ClassType | 'new' | null>(null);
    const gen = useForm({ start: todayISO(), weeks: 4 });

    return (
        <AppLayout title="Planning type">
            <Link href="/planning" className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
                <Icon name="chevronLeft" className="size-4" /> Planning
            </Link>
            <PageHeader
                title="Planning type"
                subtitle="La semaine modèle à partir de laquelle les cours sont créés automatiquement chaque nuit, assez loin pour couvrir le planning publié aux adhérents."
                actions={
                    <button className="btn btn-primary" onClick={() => setEditing('new')}>
                        <Icon name="plus" className="size-4" /> Créneau
                    </button>
                }
            />

            <div className="grid grid-cols-1 gap-5 lg:grid-cols-3">
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:col-span-2 xl:grid-cols-3">
                    {[1, 2, 3, 4, 5, 6, 7].map((d) => {
                        const rows = templates.filter((t) => t.weekday === d);
                        return (
                            <Card key={d} title={weekdays[d]} padded={false}>
                                {rows.length === 0 && <p className="px-4 py-4 text-sm text-faint">Aucun créneau</p>}
                                <ul className="divide-y divide-line">
                                    {rows.map((t) => (
                                        <li key={t.id}>
                                            <button onClick={() => setEditing(t)} className={`flex w-full items-center gap-3 px-4 py-2.5 text-left hover:bg-surface-2 ${t.active ? '' : 'opacity-40'}`}>
                                                <span className="h-display w-12 text-lg">{t.start_time}</span>
                                                <span className="h-6 w-1 rounded" style={{ background: t.class_type?.color }} />
                                                <span className="min-w-0 flex-1">
                                                    <span className="block truncate text-sm font-semibold">{t.class_type?.name}</span>
                                                    <span className="block truncate text-xs text-muted">
                                                        {t.coach ? fullName(t.coach) : 'Sans coach'} · {t.capacity} pl. · {t.duration_min} min
                                                    </span>
                                                </span>
                                            </button>
                                        </li>
                                    ))}
                                </ul>
                            </Card>
                        );
                    })}
                </div>

                <div className="space-y-5">
                    <Card title="Générer les cours">
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                gen.post('/planning/generation', { preserveScroll: true });
                            }}
                            className="space-y-3"
                        >
                            <p className="text-sm text-muted">Crée les cours du planning type sur la période. Les cours déjà présents ne sont pas dupliqués.</p>
                            <div className="grid grid-cols-2 gap-3">
                                <Field label="À partir du" error={gen.errors.start}>
                                    <input type="date" className="field" value={gen.data.start} onChange={(e) => gen.setData('start', e.target.value)} />
                                </Field>
                                <Field label="Semaines" error={gen.errors.weeks}>
                                    <input type="number" min={1} max={12} className="field" value={gen.data.weeks} onChange={(e) => gen.setData('weeks', Number(e.target.value))} />
                                </Field>
                            </div>
                            <button className="btn btn-primary w-full" disabled={gen.processing}>
                                Générer
                            </button>
                        </form>
                    </Card>

                    <Card title="Types de cours" padded={false} actions={<button className="btn btn-sm" onClick={() => setTypeEditing('new')}>+ Type</button>}>
                        <ul className="divide-y divide-line">
                            {types.map((t) => (
                                <li key={t.id}>
                                    <button onClick={() => setTypeEditing(t)} className="flex w-full items-center gap-3 px-4 py-2.5 text-left hover:bg-surface-2">
                                        <span className="size-3 rounded-full" style={{ background: t.color }} />
                                        <span className="flex-1 text-sm font-semibold">{t.name}</span>
                                        <span className="text-xs text-muted">
                                            {t.default_capacity} pl. · {t.default_duration_min} min
                                        </span>
                                        {t.archived && <Badge>Archivé</Badge>}
                                    </button>
                                </li>
                            ))}
                        </ul>
                    </Card>
                </div>
            </div>

            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? 'Nouveau créneau' : 'Modifier le créneau'}>
                {editing !== null && <TemplateForm template={editing === 'new' ? undefined : editing} types={types.filter((t) => !t.archived)} coaches={coaches} onDone={() => setEditing(null)} />}
            </Modal>
            <Modal open={typeEditing !== null} onClose={() => setTypeEditing(null)} title={typeEditing === 'new' ? 'Nouveau type de cours' : 'Type de cours'}>
                {typeEditing !== null && <TypeForm type={typeEditing === 'new' ? undefined : typeEditing} onDone={() => setTypeEditing(null)} />}
            </Modal>
        </AppLayout>
    );
}

function TemplateForm({ template, types, coaches, onDone }: { template?: ScheduleTemplate; types: ClassType[]; coaches: User[]; onDone: () => void }) {
    const form = useForm({
        class_type_id: template?.class_type_id ?? types[0]?.id ?? 0,
        weekday: template?.weekday ?? 1,
        start_time: template?.start_time ?? '18:00',
        duration_min: template?.duration_min ?? types[0]?.default_duration_min ?? 60,
        capacity: template?.capacity ?? types[0]?.default_capacity ?? 12,
        coach_id: template?.coach_id ?? null,
        active: template?.active ?? true,
        apply_to_upcoming: true,
        notify_members: true,
    });
    const moves = !!template && (form.data.weekday !== template.weekday || form.data.start_time !== template.start_time);
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        const opts = { preserveScroll: true, onSuccess: onDone };
        if (template) form.put(`/planning/modeles/${template.id}`, opts);
        else form.post('/planning/modeles', opts);
    };
    return (
        <form onSubmit={submit} className="grid grid-cols-2 gap-3">
            <Field label="Type" className="col-span-2" error={form.errors.class_type_id}>
                <select className="field" value={form.data.class_type_id} onChange={(e) => form.setData('class_type_id', Number(e.target.value))}>
                    {types.map((t) => (
                        <option key={t.id} value={t.id}>
                            {t.name}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Jour" error={form.errors.weekday}>
                <select className="field" value={form.data.weekday} onChange={(e) => form.setData('weekday', Number(e.target.value))}>
                    {weekdays.slice(1).map((d, i) => (
                        <option key={d} value={i + 1}>
                            {d}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Heure" error={form.errors.start_time}>
                <input type="time" className="field" value={form.data.start_time} onChange={(e) => form.setData('start_time', e.target.value)} />
            </Field>
            <Field label="Durée (min)" error={form.errors.duration_min}>
                <input type="number" className="field" value={form.data.duration_min} onChange={(e) => form.setData('duration_min', Number(e.target.value))} />
            </Field>
            <Field label="Jauge" error={form.errors.capacity}>
                <input type="number" className="field" value={form.data.capacity} onChange={(e) => form.setData('capacity', Number(e.target.value))} />
            </Field>
            <Field label="Coach" className="col-span-2" error={form.errors.coach_id}>
                <select className="field" value={form.data.coach_id ?? ''} onChange={(e) => form.setData('coach_id', e.target.value ? Number(e.target.value) : null)}>
                    <option value="">—</option>
                    {coaches.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.first_name} {c.last_name}
                        </option>
                    ))}
                </select>
            </Field>
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.active} onChange={(e) => form.setData('active', e.target.checked)} className="accent-volt-text" /> Actif
            </label>
            <label className="col-span-2 flex items-start gap-2 rounded-xl bg-surface-2 px-3 py-2.5 text-sm">
                <input type="checkbox" checked={form.data.apply_to_upcoming} onChange={(e) => form.setData('apply_to_upcoming', e.target.checked)} className="mt-0.5 accent-volt-text" />
                <span>
                    {template ? 'Appliquer aussi aux séances déjà générées' : 'Créer tout de suite les séances à venir'}
                    <span className="block text-xs text-muted">
                        {template
                            ? "Les séances à venir de ce créneau suivent le changement, sauf celles modifiées à la main sur leur page. Désactivé : les séances sans inscrit sont retirées."
                            : 'Sinon elles apparaîtront à la prochaine génération, chaque nuit.'}
                    </span>
                </span>
            </label>
            {moves && form.data.apply_to_upcoming && form.data.active && (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.data.notify_members} onChange={(e) => form.setData('notify_members', e.target.checked)} className="accent-volt-text" />
                    Prévenir par e-mail les inscrits des séances déplacées
                </label>
            )}
            <div className="col-span-2 flex justify-between gap-2">
                {template ? (
                    <button type="button" className="btn btn-danger" onClick={() =>
                            ask(
                                form.data.apply_to_upcoming
                                    ? 'Retirer ce créneau du planning type et ses séances à venir sans inscrit ?'
                                    : 'Retirer ce créneau du planning type ? Les séances déjà générées restent.',
                            ).then((ok) => ok && router.delete(`/planning/modeles/${template.id}`, { data: { apply_to_upcoming: form.data.apply_to_upcoming }, onSuccess: onDone }))
                        }>
                        Supprimer
                    </button>
                ) : (
                    <span />
                )}
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}

function TypeForm({ type, onDone }: { type?: ClassType; onDone: () => void }) {
    const form = useForm({
        name: type?.name ?? '',
        color: type?.color ?? '#d8ff3e',
        description: type?.description ?? '',
        default_capacity: type?.default_capacity ?? 12,
        default_duration_min: type?.default_duration_min ?? 60,
        archived: type?.archived ?? false,
        open_to_trials: type?.open_to_trials ?? true,
        wod_reveal: type?.wod_reveal ?? '',
    });
    const has = useFeatures();
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (type) form.put(`/types-cours/${type.id}`, { onSuccess: onDone });
                else form.post('/types-cours', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Nom" error={form.errors.name}>
                <input className="field" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
            </Field>
            <Field label="Couleur" error={form.errors.color}>
                <input type="color" className="field h-[38px] p-1" value={form.data.color} onChange={(e) => form.setData('color', e.target.value)} />
            </Field>
            <Field label="Jauge par défaut" error={form.errors.default_capacity}>
                <input type="number" className="field" value={form.data.default_capacity} onChange={(e) => form.setData('default_capacity', Number(e.target.value))} />
            </Field>
            <Field label="Durée par défaut (min)" error={form.errors.default_duration_min}>
                <input type="number" className="field" value={form.data.default_duration_min} onChange={(e) => form.setData('default_duration_min', Number(e.target.value))} />
            </Field>
            <Field label="Description" className="col-span-2" error={form.errors.description}>
                <textarea className="field" rows={2} value={form.data.description} onChange={(e) => form.setData('description', e.target.value)} />
            </Field>
            {has('programming') && (
                <Field label="Les adhérents voient le WOD" className="col-span-2" error={form.errors.wod_reveal}>
                    <select
                        className="field"
                        value={form.data.wod_reveal}
                        onChange={(e) => form.setData('wod_reveal', e.target.value as ClassType['wod_reveal'])}
                    >
                        <option value="">Comme le reste de la box (paramètres)</option>
                        {revealOptions.map((o) => (
                            <option key={o.value} value={o.value}>
                                {o.label}
                            </option>
                        ))}
                    </select>
                </Field>
            )}
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.open_to_trials} onChange={(e) => form.setData('open_to_trials', e.target.checked)} className="accent-volt-text" />{' '}
                Proposé pour les séances d'essai (formulaire public)
            </label>
            {type && (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.data.archived} onChange={(e) => form.setData('archived', e.target.checked)} className="accent-volt-text" /> Archivé
                </label>
            )}
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
