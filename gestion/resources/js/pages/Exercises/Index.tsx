import { router, useForm, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { categories, scoreTypeLabel, scoreTypes } from '@/lib/performance';
import type { Exercise, ExerciseCategory, ScoreType, SharedProps } from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal, PageHeader, Toggle } from '@/lib/ui';
import { ask } from '@/lib/confirm';

export default function Exercises({ exercises }: { exercises: Exercise[] }) {
    const { auth } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
    const [editing, setEditing] = useState<Exercise | 'new' | null>(null);
    const close = () => setEditing(null);
    const active = exercises.filter((e) => !e.archived);
    const archived = exercises.filter((e) => e.archived);

    return (
        <AppLayout title="Mouvements">
            <PageHeader
                title="Mouvements & benchmarks"
                subtitle="Le catalogue sur lequel les adhérents notent leurs performances. Le type de score décide du sens d'un record : plus lourd, plus rapide, plus de reps…"
                actions={
                    <button className="btn btn-primary" onClick={() => setEditing('new')}>
                        <Icon name="plus" className="size-4" /> Ajouter
                    </button>
                }
            />
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
                {categories.map((c) => {
                    const list = active.filter((e) => e.category === c.key);
                    if (list.length === 0) return null;
                    return (
                        <Card key={c.key} title={c.label} padded={false}>
                            <ExerciseList list={list} onEdit={isAdmin ? setEditing : undefined} />
                        </Card>
                    );
                })}
            </div>
            {active.length === 0 && <Empty>Le catalogue est vide.</Empty>}
            {archived.length > 0 && (
                <Card title="Archivés" className="mt-4" padded={false}>
                    <ExerciseList list={archived} onEdit={isAdmin ? setEditing : undefined} />
                </Card>
            )}
            <Modal
                open={editing !== null}
                onClose={close}
                title={editing === 'new' ? 'Nouveau mouvement' : 'Modifier le mouvement'}
            >
                {editing && (
                    <ExerciseForm
                        key={editing === 'new' ? 'new' : editing.id}
                        exercise={editing === 'new' ? undefined : editing}
                        onDone={close}
                    />
                )}
            </Modal>
        </AppLayout>
    );
}

function ExerciseList({ list, onEdit }: { list: Exercise[]; onEdit?: (e: Exercise) => void }) {
    return (
        <ul className="divide-y divide-line text-sm">
            {list.map((e) => (
                <li key={e.id} className="flex items-center justify-between gap-2 px-4 py-2.5">
                    <span className="min-w-0">
                        <span className="block truncate font-semibold">{e.name}</span>
                        <span className="block truncate text-xs text-muted">
                            {scoreTypeLabel(e.score_type)}
                            {e.description && ` · ${e.description}`}
                        </span>
                    </span>
                    <span className="flex shrink-0 items-center gap-2">
                        {!!e.performances_count && <Badge>{e.performances_count} perf.</Badge>}
                        {onEdit && (
                            <button className="btn btn-sm" onClick={() => onEdit(e)} aria-label="Modifier">
                                <Icon name="edit" className="size-4" />
                            </button>
                        )}
                    </span>
                </li>
            ))}
        </ul>
    );
}

function ExerciseForm({ exercise, onDone }: { exercise?: Exercise; onDone: () => void }) {
    const form = useForm({
        name: exercise?.name ?? '',
        category: (exercise?.category ?? 'strength') as ExerciseCategory,
        score_type: (exercise?.score_type ?? 'load') as ScoreType,
        description: exercise?.description ?? '',
        archived: exercise?.archived ?? false,
    });
    const used = !!exercise?.performances_count;
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (exercise) form.put(`/mouvements/${exercise.id}`, { preserveScroll: true, onSuccess: onDone });
        else form.post('/mouvements', { preserveScroll: true, onSuccess: onDone });
    };

    return (
        <form onSubmit={submit} className="space-y-4">
            <Field label="Nom" error={form.errors.name}>
                <input
                    className="field"
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    placeholder="Back Squat, Fran, 2 km rameur…"
                    autoFocus
                />
            </Field>
            <div className="grid grid-cols-2 gap-3">
                <Field label="Catégorie" error={form.errors.category}>
                    <select
                        className="field"
                        value={form.data.category}
                        onChange={(e) => form.setData('category', e.target.value as ExerciseCategory)}
                    >
                        {categories.map((c) => (
                            <option key={c.key} value={c.key}>
                                {c.label}
                            </option>
                        ))}
                    </select>
                </Field>
                <Field
                    label="Score"
                    error={form.errors.score_type}
                    hint={
                        used
                            ? 'Déjà utilisé : le type ne peut plus changer'
                            : scoreTypes.find((s) => s.key === form.data.score_type)?.hint
                    }
                >
                    <select
                        className="field"
                        value={form.data.score_type}
                        disabled={used}
                        onChange={(e) => form.setData('score_type', e.target.value as ScoreType)}
                    >
                        {scoreTypes.map((s) => (
                            <option key={s.key} value={s.key}>
                                {s.label}
                            </option>
                        ))}
                    </select>
                </Field>
            </div>
            <Field label="Description (facultatif)" error={form.errors.description}>
                <input
                    className="field"
                    value={form.data.description}
                    onChange={(e) => form.setData('description', e.target.value)}
                    placeholder="21-15-9 thrusters et tractions"
                />
            </Field>
            {exercise && (
                <Toggle
                    checked={form.data.archived}
                    onChange={(v) => form.setData('archived', v)}
                    label="Archivé (n'est plus proposé aux adhérents)"
                />
            )}
            <div className="flex justify-between gap-2">
                {exercise && !used ? (
                    <button
                        type="button"
                        className="btn btn-danger"
                        onClick={() =>
                            ask(`Supprimer « ${exercise.name} » ?`).then((ok) => ok && router.delete(`/mouvements/${exercise.id}`, { onSuccess: onDone }))
                        }
                    >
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
