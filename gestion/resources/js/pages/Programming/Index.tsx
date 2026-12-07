import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { fullName, todayISO } from '@/lib/format';
import type { ClassType, Workout, WorkoutBlock } from '@/lib/types';
import { Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';

interface Props {
    week: string;
    workouts: Workout[];
    types: ClassType[];
}

function addDays(iso: string, n: number) {
    const d = new Date(iso.slice(0, 10) + 'T12:00:00Z');
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

const dayLabel = (iso: string) => new Intl.DateTimeFormat('fr-FR', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(new Date(iso.slice(0, 10) + 'T12:00:00Z'));

export default function Programming({ week, workouts, types }: Props) {
    const [editing, setEditing] = useState<Workout | { date: string } | null>(null);
    const days = Array.from({ length: 7 }, (_, i) => addDays(week, i));
    const today = todayISO();
    const go = (semaine: string) => router.get('/programmation', { semaine });

    return (
        <AppLayout title="Programmation">
            <PageHeader
                title="Programmation"
                subtitle="Les WODs de la semaine, visibles par les coachs sur chaque cours."
                actions={
                    <div className="flex">
                        <button className="btn rounded-r-none" onClick={() => go(addDays(week, -7))} aria-label="Semaine précédente">
                            <Icon name="chevronLeft" className="size-4" />
                        </button>
                        <button className="btn rounded-none border-x-0" onClick={() => go(today)}>
                            Cette semaine
                        </button>
                        <button className="btn rounded-l-none" onClick={() => go(addDays(week, 7))} aria-label="Semaine suivante">
                            <Icon name="chevronRight" className="size-4" />
                        </button>
                    </div>
                }
            />
            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                {days.map((d) => {
                    const list = workouts.filter((w) => w.date.slice(0, 10) === d);
                    return (
                        <section key={d} className={`card flex flex-col ${d === today ? 'border-volt/60' : ''}`}>
                            <header className="flex items-center justify-between border-b border-line px-4 py-3">
                                <h2 className="h-display text-lg capitalize">{dayLabel(d)}</h2>
                                <button className="btn btn-sm" onClick={() => setEditing({ date: d })}>
                                    <Icon name="plus" className="size-4" />
                                </button>
                            </header>
                            <div className="flex-1 space-y-4 p-4">
                                {list.length === 0 && <p className="text-sm text-faint">Rien de programmé.</p>}
                                {list.map((w) => (
                                    <button key={w.id} onClick={() => setEditing(w)} className="block w-full rounded-xl bg-surface-2 p-3 text-left hover:bg-surface-3">
                                        <div className="mb-2 flex flex-wrap items-center gap-2">
                                            <span className="h-display text-xl">{w.title}</span>
                                            {w.class_type && <Badge>{w.class_type.name}</Badge>}
                                            {!w.published && <Badge tone="warn">Brouillon</Badge>}
                                        </div>
                                        {(w.blocks ?? []).map((b, i) => (
                                            <div key={i} className="mb-2">
                                                <div className="text-[11px] font-semibold tracking-wider text-volt uppercase">{b.title}</div>
                                                <p className="text-sm whitespace-pre-line text-muted">{b.content}</p>
                                            </div>
                                        ))}
                                        {w.author && <div className="text-xs text-faint">par {fullName(w.author)}</div>}
                                    </button>
                                ))}
                            </div>
                        </section>
                    );
                })}
            </div>

            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing && 'id' in editing ? 'Modifier la séance' : 'Nouvelle séance'} wide>
                {editing && <WorkoutForm workout={'id' in editing ? editing : undefined} date={'id' in editing ? editing.date : editing.date} types={types} onDone={() => setEditing(null)} />}
            </Modal>
        </AppLayout>
    );
}

const kinds = [
    { kind: 'warmup', title: 'Échauffement' },
    { kind: 'strength', title: 'Force' },
    { kind: 'skill', title: 'Technique' },
    { kind: 'metcon', title: 'WOD' },
    { kind: 'cooldown', title: 'Retour au calme' },
];

function WorkoutForm({ workout, date, types, onDone }: { workout?: Workout; date: string; types: ClassType[]; onDone: () => void }) {
    const form = useForm({
        date: date.slice(0, 10),
        class_type_id: (workout ? workout.class_type_id : (types[0]?.id ?? null)) as number | null,
        title: workout?.title ?? '',
        blocks: (workout?.blocks ?? [
            { kind: 'warmup', title: 'Échauffement', content: '' },
            { kind: 'strength', title: 'Force', content: '' },
            { kind: 'metcon', title: 'WOD', content: '' },
        ]) as WorkoutBlock[],
        coach_notes: workout?.coach_notes ?? '',
        published: workout?.published ?? true,
    });
    const setBlock = (i: number, patch: Partial<WorkoutBlock>) => form.setData('blocks', form.data.blocks.map((b, j) => (j === i ? { ...b, ...patch } : b)));
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const opts = { preserveScroll: true, onSuccess: onDone };
                if (workout) form.put(`/programmation/${workout.id}`, opts);
                else form.post('/programmation', opts);
            }}
            className="space-y-3"
        >
            <div className="grid gap-3 sm:grid-cols-3">
                <Field label="Titre" error={form.errors.title} className="sm:col-span-1">
                    <input className="field" value={form.data.title} onChange={(e) => form.setData('title', e.target.value)} required placeholder="ex. Fran" />
                </Field>
                <Field label="Date" error={form.errors.date}>
                    <input type="date" className="field" value={form.data.date} onChange={(e) => form.setData('date', e.target.value)} />
                </Field>
                <Field label="Type de cours" error={form.errors.class_type_id}>
                    <select className="field" value={form.data.class_type_id ?? ''} onChange={(e) => form.setData('class_type_id', e.target.value ? Number(e.target.value) : null)}>
                        <option value="">Tous les cours</option>
                        {types.map((t) => (
                            <option key={t.id} value={t.id}>
                                {t.name}
                            </option>
                        ))}
                    </select>
                </Field>
            </div>
            {form.data.blocks.map((b, i) => (
                <div key={i} className="rounded-xl border border-line p-3">
                    <div className="mb-2 flex gap-2">
                        <input className="field" value={b.title} onChange={(e) => setBlock(i, { title: e.target.value })} />
                        <button type="button" className="btn btn-sm" onClick={() => form.setData('blocks', form.data.blocks.filter((_, j) => j !== i))} aria-label="Retirer le bloc">
                            <Icon name="trash" className="size-4" />
                        </button>
                    </div>
                    <textarea className="field font-mono text-sm" rows={3} value={b.content} onChange={(e) => setBlock(i, { content: e.target.value })} />
                </div>
            ))}
            <div className="flex flex-wrap gap-2">
                {kinds.map((k) => (
                    <button key={k.kind} type="button" className="btn btn-sm" onClick={() => form.setData('blocks', [...form.data.blocks, { ...k, content: '' }])}>
                        + {k.title}
                    </button>
                ))}
            </div>
            <Field label="Notes pour les coachs (scaling, consignes)">
                <textarea className="field" rows={2} value={form.data.coach_notes} onChange={(e) => form.setData('coach_notes', e.target.value)} />
            </Field>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.published} onChange={(e) => form.setData('published', e.target.checked)} className="accent-[#d8ff3e]" /> Publié (visible par les adhérents)
            </label>
            <div className="flex justify-between gap-2">
                {workout ? (
                    <button type="button" className="btn btn-danger" onClick={() => confirm('Supprimer cette séance ?') && router.delete(`/programmation/${workout.id}`, { onSuccess: onDone })}>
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
