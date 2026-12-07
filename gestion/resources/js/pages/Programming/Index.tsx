import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';

import WorkoutView from '@/components/WorkoutView';
import AppLayout from '@/layouts/AppLayout';
import { fullName, todayISO } from '@/lib/format';
import { scoreTypes } from '@/lib/performance';
import type { ClassType, ScoreType, SharedProps, Workout, WorkoutBlock, WorkoutVisibility } from '@/lib/types';
import { Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { benchmarks, blockKinds, formats, kindTitle, snippets, structures, visibilities } from '@/lib/workout';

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

const dayLabel = (iso: string) =>
    new Intl.DateTimeFormat('fr-FR', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(
        new Date(iso.slice(0, 10) + 'T12:00:00Z'),
    );

const visibility = (v: WorkoutVisibility) => visibilities.find((x) => x.key === v) ?? visibilities[0];

export default function Programming({ week, workouts, types }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [editing, setEditing] = useState<Workout | { date: string } | null>(null);
    const [copying, setCopying] = useState(false);
    const days = Array.from({ length: 7 }, (_, i) => addDays(week, i));
    const today = todayISO();
    const go = (semaine: string) => router.get('/programmation', { semaine });
    const counts = visibilities.map((v) => ({ ...v, n: workouts.filter((w) => w.visibility === v.key).length }));

    return (
        <AppLayout title="Programmation">
            <PageHeader
                title="Programmation"
                subtitle="Préparez les séances à l'avance : les coachs les voient dès qu'elles ne sont plus en brouillon, les adhérents seulement si vous les publiez."
                actions={
                    <div className="flex flex-wrap gap-2">
                        <div className="flex">
                            <button
                                className="btn rounded-r-none"
                                onClick={() => go(addDays(week, -7))}
                                aria-label="Semaine précédente"
                            >
                                <Icon name="chevronLeft" className="size-4" />
                            </button>
                            <button className="btn rounded-none border-x-0" onClick={() => go(today)}>
                                Cette semaine
                            </button>
                            <button
                                className="btn rounded-l-none"
                                onClick={() => go(addDays(week, 7))}
                                aria-label="Semaine suivante"
                            >
                                <Icon name="chevronRight" className="size-4" />
                            </button>
                        </div>
                        <button className="btn" onClick={() => setCopying(true)}>
                            Copier une semaine
                        </button>
                        <Link href={`/programmation/tableau?jour=${today}`} className="btn btn-primary">
                            Tableau du jour
                        </Link>
                    </div>
                }
            />

            <div className="mb-4 flex flex-wrap items-center gap-2 text-sm text-muted">
                <span>Semaine du {dayLabel(week)}</span>
                <span className="text-faint">·</span>
                {counts.map((c) => (
                    <Badge key={c.key} tone={c.tone}>
                        {c.n} {c.label.toLowerCase()}
                    </Badge>
                ))}
                {auth.user?.is_admin && workouts.length > 0 && (
                    <div className="ml-auto flex gap-2">
                        {counts[0].n > 0 && (
                            <button
                                className="btn btn-sm"
                                onClick={() =>
                                    router.put(
                                        '/programmation/semaine/publication',
                                        { week, visibility: 'coaches' },
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                Envoyer les brouillons aux coachs
                            </button>
                        )}
                        {counts[2].n < workouts.length && (
                            <button
                                className="btn btn-sm"
                                onClick={() =>
                                    confirm('Rendre toute la semaine visible aux adhérents ?') &&
                                    router.put(
                                        '/programmation/semaine/publication',
                                        { week, visibility: 'members' },
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                Publier la semaine aux adhérents
                            </button>
                        )}
                    </div>
                )}
            </div>

            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                {days.map((d) => {
                    const list = workouts.filter((w) => w.date.slice(0, 10) === d);
                    return (
                        <section key={d} className={`card flex flex-col ${d === today ? 'border-volt/60' : ''}`}>
                            <header className="flex items-center justify-between border-b border-line px-4 py-3">
                                <h2 className="h-display text-lg capitalize">{dayLabel(d)}</h2>
                                <div className="flex gap-1">
                                    {list.length > 0 && (
                                        <Link
                                            href={`/programmation/tableau?jour=${d}`}
                                            className="btn btn-sm"
                                            aria-label="Tableau"
                                        >
                                            <Icon name="eye" className="size-4" />
                                        </Link>
                                    )}
                                    <button
                                        className="btn btn-sm"
                                        onClick={() => setEditing({ date: d })}
                                        aria-label="Programmer"
                                    >
                                        <Icon name="plus" className="size-4" />
                                    </button>
                                </div>
                            </header>
                            <div className="flex-1 space-y-3 p-4">
                                {list.length === 0 && (
                                    <button
                                        onClick={() => setEditing({ date: d })}
                                        className="w-full rounded-xl border border-dashed border-line p-4 text-sm text-faint hover:border-volt/50 hover:text-muted"
                                    >
                                        + Programmer ce jour
                                    </button>
                                )}
                                {list.map((w) => (
                                    <button
                                        key={w.id}
                                        onClick={() => setEditing(w)}
                                        className="block w-full rounded-xl bg-surface-2 p-3 text-left hover:bg-surface-3"
                                    >
                                        <div className="mb-2 flex flex-wrap items-center gap-2">
                                            {w.class_type && <Badge>{w.class_type.name}</Badge>}
                                            <Badge tone={visibility(w.visibility).tone}>
                                                {visibility(w.visibility).label}
                                            </Badge>
                                        </div>
                                        <WorkoutView workout={w} coachNotes={false} />
                                        {w.author && (
                                            <div className="mt-2 text-xs text-faint">par {fullName(w.author)}</div>
                                        )}
                                    </button>
                                ))}
                            </div>
                        </section>
                    );
                })}
            </div>

            <Modal
                open={editing !== null}
                onClose={() => setEditing(null)}
                title={editing && 'id' in editing ? 'Modifier la séance' : 'Nouvelle séance'}
                wide
            >
                {editing && (
                    <WorkoutForm
                        key={'id' in editing ? editing.id : editing.date}
                        workout={'id' in editing ? editing : undefined}
                        date={editing.date}
                        types={types}
                        onDone={() => setEditing(null)}
                    />
                )}
            </Modal>
            <Modal open={copying} onClose={() => setCopying(false)} title="Copier une semaine">
                <CopyForm week={week} onDone={() => setCopying(false)} />
            </Modal>
        </AppLayout>
    );
}

function CopyForm({ week, onDone }: { week: string; onDone: () => void }) {
    const form = useForm({ from: addDays(week, -7), to: week });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post('/programmation/copies', { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <p className="text-sm text-muted">
                Les séances sont copiées en brouillon, jour par jour. Les jours déjà programmés sont laissés tels quels.
            </p>
            <div className="grid grid-cols-2 gap-3">
                <Field label="Semaine du" error={form.errors.from}>
                    <input
                        type="date"
                        className="field"
                        value={form.data.from}
                        onChange={(e) => form.setData('from', e.target.value)}
                    />
                </Field>
                <Field label="Vers la semaine du" error={form.errors.to}>
                    <input
                        type="date"
                        className="field"
                        value={form.data.to}
                        onChange={(e) => form.setData('to', e.target.value)}
                    />
                </Field>
            </div>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Copier
                </button>
            </div>
        </form>
    );
}

function WorkoutForm({
    workout,
    date,
    types,
    onDone,
}: {
    workout?: Workout;
    date: string;
    types: ClassType[];
    onDone: () => void;
}) {
    const { auth } = usePage<SharedProps>().props;
    const form = useForm({
        date: date.slice(0, 10),
        class_type_id: (workout ? workout.class_type_id : (types[0]?.id ?? null)) as number | null,
        title: workout?.title ?? '',
        blocks: (workout?.blocks ?? []) as WorkoutBlock[],
        coach_notes: workout?.coach_notes ?? '',
        visibility: (workout?.visibility ?? 'coaches') as WorkoutVisibility,
        score_type: (workout?.score_type ?? null) as ScoreType | null,
    });
    const areas = useRef<(HTMLTextAreaElement | null)[]>([]);
    const blocks = form.data.blocks;
    const setBlocks = (next: WorkoutBlock[]) => form.setData('blocks', next);
    const setBlock = (i: number, patch: Partial<WorkoutBlock>) =>
        setBlocks(blocks.map((b, j) => (j === i ? { ...b, ...patch } : b)));
    const move = (i: number, by: number) => {
        const next = [...blocks];
        const [b] = next.splice(i, 1);
        next.splice(i + by, 0, b);
        setBlocks(next);
    };

    const insert = (i: number, text: string) => {
        const block = blocks[i];
        const filled = text.replace('{cap}', String(block.time_cap_min ?? 10));
        const area = areas.current[i];
        const at = area ? area.selectionStart : block.content.length;
        const before = block.content.slice(0, at);
        const glue = before && !before.endsWith('\n') && !filled.startsWith('\n') ? '\n' : '';
        setBlock(i, { content: before + glue + filled + block.content.slice(at) });
        requestAnimationFrame(() => area?.focus());
    };

    const pickFormat = (i: number, key: string) => {
        const f = formats.find((x) => x.key === key)!;
        const block = blocks[i];
        const cap = block.time_cap_min ?? f.cap ?? null;
        const patch: Partial<WorkoutBlock> = { format: block.format === key ? '' : key, time_cap_min: cap };
        if (!block.content.trim() && block.format !== key && f.template)
            patch.content = f.template.replace('{cap}', String(cap ?? 10));
        setBlock(i, patch);
    };

    const pickKind = (i: number, kind: string) => {
        const block = blocks[i];
        const keepTitle = block.title && block.title !== kindTitle(block.kind);
        setBlock(i, { kind, title: keepTitle ? block.title : kindTitle(kind) });
    };

    const addBenchmark = (name: string) => {
        const b = benchmarks.find((x) => x.name === name);
        if (!b) return;
        const block: WorkoutBlock = {
            kind: 'metcon',
            title: 'WOD',
            format: b.format,
            time_cap_min: b.cap,
            content: b.content,
        };
        const i = blocks.findIndex((x) => x.kind === 'metcon' && !x.content.trim());
        setBlocks(i >= 0 ? blocks.map((x, j) => (j === i ? block : x)) : [...blocks, block]);
        if (!form.data.title)
            form.setData((d) => ({
                ...d,
                title: b.name,
                blocks: i >= 0 ? d.blocks.map((x, j) => (j === i ? block : x)) : [...d.blocks, block],
            }));
    };

    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const opts = { preserveScroll: true, onSuccess: onDone };
                if (workout) form.put(`/programmation/${workout.id}`, opts);
                else form.post('/programmation', opts);
            }}
            className="space-y-4"
        >
            <div className="grid gap-3 sm:grid-cols-3">
                <Field label="Titre" error={form.errors.title}>
                    <input
                        className="field"
                        value={form.data.title}
                        onChange={(e) => form.setData('title', e.target.value)}
                        required
                        placeholder="ex. Engine day"
                    />
                </Field>
                <Field label="Date" error={form.errors.date}>
                    <input
                        type="date"
                        className="field"
                        value={form.data.date}
                        onChange={(e) => form.setData('date', e.target.value)}
                    />
                </Field>
                <Field label="Type de cours" error={form.errors.class_type_id}>
                    <select
                        className="field"
                        value={form.data.class_type_id ?? ''}
                        onChange={(e) => form.setData('class_type_id', e.target.value ? Number(e.target.value) : null)}
                    >
                        <option value="">Tous les cours</option>
                        {types.map((t) => (
                            <option key={t.id} value={t.id}>
                                {t.name}
                            </option>
                        ))}
                    </select>
                </Field>
            </div>

            <div>
                <div className="label mb-1.5">Visible par</div>
                <div className="grid gap-2 sm:grid-cols-3">
                    {visibilities.map((v) => (
                        <button
                            key={v.key}
                            type="button"
                            onClick={() => form.setData('visibility', v.key)}
                            className={`rounded-xl border p-3 text-left ${form.data.visibility === v.key ? 'border-volt bg-volt/10' : 'border-line hover:border-faint'}`}
                        >
                            <div className="font-semibold">{v.label}</div>
                            <div className="text-xs text-muted">{v.hint}</div>
                        </button>
                    ))}
                </div>
            </div>

            {blocks.length === 0 && (
                <div className="rounded-xl border border-dashed border-line p-4">
                    <div className="label mb-2">Partir d'une structure</div>
                    <div className="flex flex-wrap gap-2">
                        {structures.map((s) => (
                            <button
                                key={s.name}
                                type="button"
                                className="btn btn-sm"
                                onClick={() => setBlocks(s.blocks.map((b) => ({ ...b })))}
                            >
                                {s.name}
                            </button>
                        ))}
                    </div>
                </div>
            )}

            {blocks.map((b, i) => (
                <div key={i} className="rounded-xl border border-line bg-surface-2/40 p-3">
                    <div className="mb-2 flex flex-wrap items-center gap-2">
                        <select
                            className="field w-auto py-1.5 text-sm font-semibold"
                            value={b.kind}
                            onChange={(e) => pickKind(i, e.target.value)}
                            aria-label="Type de bloc"
                        >
                            {blockKinds.map((k) => (
                                <option key={k.kind} value={k.kind}>
                                    {k.title}
                                </option>
                            ))}
                        </select>
                        <input
                            className="field min-w-0 flex-1 py-1.5 text-sm"
                            value={b.title}
                            onChange={(e) => setBlock(i, { title: e.target.value })}
                            aria-label="Titre du bloc"
                        />
                        <label className="flex items-center gap-1.5 text-xs text-muted">
                            Cap
                            <input
                                type="number"
                                min="1"
                                max="120"
                                className="field w-16 py-1.5 text-sm"
                                value={b.time_cap_min ?? ''}
                                onChange={(e) =>
                                    setBlock(i, { time_cap_min: e.target.value ? Number(e.target.value) : null })
                                }
                                aria-label="Time cap en minutes"
                            />
                            min
                        </label>
                        <div className="flex">
                            <button
                                type="button"
                                className="btn btn-sm rounded-r-none px-2"
                                disabled={i === 0}
                                onClick={() => move(i, -1)}
                                aria-label="Monter"
                            >
                                ↑
                            </button>
                            <button
                                type="button"
                                className="btn btn-sm rounded-none border-x-0 px-2"
                                disabled={i === blocks.length - 1}
                                onClick={() => move(i, 1)}
                                aria-label="Descendre"
                            >
                                ↓
                            </button>
                            <button
                                type="button"
                                className="btn btn-sm rounded-l-none px-2"
                                onClick={() => setBlocks(blocks.filter((_, j) => j !== i))}
                                aria-label="Retirer le bloc"
                            >
                                <Icon name="trash" className="size-4" />
                            </button>
                        </div>
                    </div>
                    <div className="mb-2 flex gap-1.5 overflow-x-auto pb-1">
                        {formats.map((f) => (
                            <button
                                key={f.key}
                                type="button"
                                onClick={() => pickFormat(i, f.key)}
                                className={`shrink-0 rounded-full border px-2.5 py-1 text-xs font-semibold ${b.format === f.key ? 'border-volt bg-volt text-black' : 'border-line text-muted hover:text-ink'}`}
                            >
                                {f.label}
                            </button>
                        ))}
                    </div>
                    <textarea
                        ref={(el) => {
                            areas.current[i] = el;
                        }}
                        className="field font-mono text-sm"
                        rows={Math.max(3, b.content.split('\n').length + 1)}
                        value={b.content}
                        onChange={(e) => setBlock(i, { content: e.target.value })}
                        placeholder={'Un mouvement par ligne, ex.\n21-15-9\nThrusters 43/30 kg\nTractions'}
                    />
                    <div className="mt-1.5 flex flex-wrap gap-1">
                        {snippets.map((s) => (
                            <button
                                key={s}
                                type="button"
                                onClick={() => insert(i, s)}
                                className="rounded-md bg-surface-3 px-2 py-0.5 text-[11px] text-muted hover:text-ink"
                            >
                                + {s.replace('{cap}', String(b.time_cap_min ?? 'X'))}
                            </button>
                        ))}
                    </div>
                </div>
            ))}

            <div className="flex flex-wrap items-center gap-2">
                <span className="label">Ajouter</span>
                {blockKinds.map((k) => (
                    <button
                        key={k.kind}
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setBlocks([...blocks, { kind: k.kind, title: k.title, content: '' }])}
                    >
                        + {k.title}
                    </button>
                ))}
                <select
                    className="field w-auto py-1.5 text-sm"
                    value=""
                    onChange={(e) => addBenchmark(e.target.value)}
                    aria-label="Benchmark"
                >
                    <option value="">Benchmark…</option>
                    {benchmarks.map((b) => (
                        <option key={b.name} value={b.name}>
                            {b.name}
                        </option>
                    ))}
                </select>
            </div>

            <Field
                label="Score des adhérents"
                hint="Les adhérents venus au cours notent leur score et voient le classement du jour, si leur formule montre les inscrits."
            >
                <select
                    className="field"
                    value={form.data.score_type ?? ''}
                    onChange={(e) => form.setData('score_type', (e.target.value || null) as ScoreType | null)}
                >
                    <option value="">Pas de score</option>
                    {scoreTypes.map((s) => (
                        <option key={s.key} value={s.key}>
                            {s.label}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Notes pour les coachs (scaling, consignes, matériel) — jamais montrées aux adhérents">
                <textarea
                    className="field"
                    rows={2}
                    value={form.data.coach_notes}
                    onChange={(e) => form.setData('coach_notes', e.target.value)}
                />
            </Field>
            {form.errors.blocks && <p className="text-xs text-danger">{form.errors.blocks}</p>}
            <div className="flex justify-between gap-2">
                {workout && (auth.user?.role !== 'coach' || workout.author_id === auth.user?.id) ? (
                    <button
                        type="button"
                        className="btn btn-danger"
                        onClick={() =>
                            confirm('Supprimer cette séance ?') &&
                            router.delete(`/programmation/${workout.id}`, { onSuccess: onDone })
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
