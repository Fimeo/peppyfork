import { Link, router, useForm, usePage } from '@inertiajs/react';
import {
    useEffect,
    useLayoutEffect,
    useMemo,
    useRef,
    useState,
    type KeyboardEvent,
    type ReactNode,
    type RefObject,
} from 'react';

import MediaManager from '@/components/MediaManager';
import WorkoutView from '@/components/WorkoutView';
import AppLayout from '@/layouts/AppLayout';
import { fullName, time, todayISO } from '@/lib/format';
import { scoreTypes } from '@/lib/performance';
import type {
    ClassSession,
    ClassType,
    MediaItem,
    ScoreType,
    SharedProps,
    Workout,
    WorkoutBlock,
    WorkoutTemplate,
    WorkoutVisibility,
} from '@/lib/types';
import { Badge, Icon, Modal } from '@/lib/ui';
import {
    addDays,
    blockKinds,
    dayLabel,
    formats,
    kindTitle,
    snippets,
    statuses,
    structures,
    templateCategories,
    visibilities,
    type WorkoutStatus,
} from '@/lib/workout';
import { ask } from '@/lib/confirm';

interface Locked {
    class_type_id: number | null;
    class_id: number | null;
}

interface Props {
    day: string;
    classes: ClassSession[];
    workouts: Workout[];
    locked: Locked[];
    types: ClassType[];
    from: string;
    sources: Workout[];
    media: MediaItem[];
    library: WorkoutTemplate[];
}

// A target is what a session is written for: a class type that day (all its classes), one class
// apart from its type, or, for older programming, every class of the day.
interface Target {
    key: string;
    label: string;
    color?: string;
    typeId: number | null;
    classId: number | null;
    classes: ClassSession[];
    workout?: Workout;
    locked: boolean;
    parent?: string;
}

const statusOf = (t: Target): WorkoutStatus => t.workout?.visibility ?? 'empty';

function buildTargets({ classes, workouts, locked, types }: Props, extra: number[]): Target[] {
    const typeOf = (id: number) =>
        types.find((t) => t.id === id) ??
        classes.find((c) => c.class_type_id === id)?.class_type ??
        workouts.find((w) => w.class_type_id === id)?.class_type;
    const ids: number[] = [];
    const add = (id: number | null | undefined) => id && !ids.includes(id) && ids.push(id);
    classes.forEach((c) => add(c.class_type_id));
    workouts.filter((w) => !w.class_id).forEach((w) => add(w.class_type_id));
    locked.filter((l) => !l.class_id).forEach((l) => add(l.class_type_id));
    extra.forEach(add);

    const targets: Target[] = [];
    for (const id of ids) {
        const type = typeOf(id);
        const own = classes.filter((c) => c.class_type_id === id);
        const parent: Target = {
            key: `type-${id}`,
            label: type?.name ?? 'Type archivé',
            color: type?.color,
            typeId: id,
            classId: null,
            classes: own,
            workout: workouts.find((w) => w.class_type_id === id && !w.class_id),
            locked: locked.some((l) => l.class_type_id === id && !l.class_id),
        };
        targets.push(parent);
        for (const c of own) {
            const workout = workouts.find((w) => w.class_id === c.id);
            const isLocked = locked.some((l) => l.class_id === c.id);
            if (workout || isLocked)
                targets.push({
                    key: `class-${c.id}`,
                    label: c.title ? `${time(c.starts_at)} · ${c.title}` : time(c.starts_at),
                    color: parent.color,
                    typeId: id,
                    classId: c.id,
                    classes: [c],
                    workout,
                    locked: isLocked,
                    parent: parent.key,
                });
        }
    }
    const all = workouts.find((w) => !w.class_type_id && !w.class_id);
    if (all || locked.some((l) => !l.class_type_id && !l.class_id))
        targets.push({
            key: 'all',
            label: 'Tous les cours',
            typeId: null,
            classId: null,
            classes: [],
            workout: all,
            locked: !all,
        });
    return targets;
}

function initialKey(url: string, targets: Target[]) {
    const query = new URLSearchParams(url.split('?')[1] ?? '');
    const wanted = query.get('cours')
        ? `class-${query.get('cours')}`
        : query.get('type')
          ? `type-${query.get('type')}`
          : null;
    return targets.find((t) => t.key === wanted)?.key ?? targets[0]?.key ?? null;
}

const leave = 'Des modifications ne sont pas enregistrées. Les abandonner ?';

export default function ProgrammingDay(props: Props) {
    const { day, classes, types } = props;
    const page = usePage<SharedProps>();
    const [extra, setExtra] = useState<number[]>(() => {
        const type = Number(new URLSearchParams(page.url.split('?')[1] ?? '').get('type'));
        return type ? [type] : [];
    });
    const targets = useMemo(() => buildTargets(props, extra), [props, extra]);
    const [selected, setSelected] = useState(() => initialKey(page.url, targets));
    const target = targets.find((t) => t.key === selected) ?? targets[0];
    const dirty = useRef(false);
    const confirmLeave = async () => !dirty.current || (await ask({ message: leave, confirm: 'Abandonner' }));

    useEffect(() => {
        const offBefore = router.on('before', (event) => {
            const visit = event.detail.visit;
            if (visit.method !== 'get' || visit.only.length > 0 || !dirty.current) return;
            // The dialog answers later: stop this visit and make it again once confirmed.
            confirmLeave().then((ok) => {
                if (!ok) return;
                dirty.current = false;
                router.visit(visit.url, { preserveScroll: visit.preserveScroll, preserveState: visit.preserveState });
            });
            return false;
        });
        const onUnload = (e: BeforeUnloadEvent) => {
            if (dirty.current) e.preventDefault();
        };
        window.addEventListener('beforeunload', onUnload);
        return () => {
            offBefore();
            window.removeEventListener('beforeunload', onUnload);
        };
    }, []);

    const select = async (key: string) => {
        if (key === target?.key || !(await confirmLeave())) return;
        dirty.current = false;
        setSelected(key);
    };

    const programApart = async (classId: number) => {
        if (!(await confirmLeave())) return;
        router.post(
            `/cours/${classId}/seance`,
            {},
            {
                preserveScroll: true,
                onSuccess: () => {
                    dirty.current = false;
                    setSelected(`class-${classId}`);
                },
            },
        );
    };

    const otherTypes = types.filter((t) => !targets.some((x) => x.typeId === t.id));

    return (
        <AppLayout title={`Programmation · ${dayLabel(day)}`}>
            <div className="mb-4 flex flex-wrap items-center gap-2">
                <Link href={`/programmation?semaine=${day}`} className="btn btn-sm" aria-label="Retour à la semaine">
                    <Icon name="chevronLeft" className="size-4" /> Semaine
                </Link>
                <h1 className="h-display mr-auto text-2xl capitalize sm:text-3xl">{dayLabel(day)}</h1>
                <div className="flex">
                    <Link
                        href={`/programmation/jours/${addDays(day, -1)}`}
                        className="btn btn-sm rounded-r-none"
                        aria-label="Jour précédent"
                    >
                        <Icon name="chevronLeft" className="size-4" />
                    </Link>
                    <Link href={`/programmation/jours/${todayISO()}`} className="btn btn-sm rounded-none border-x-0">
                        Aujourd'hui
                    </Link>
                    <Link
                        href={`/programmation/jours/${addDays(day, 1)}`}
                        className="btn btn-sm rounded-l-none"
                        aria-label="Jour suivant"
                    >
                        <Icon name="chevronRight" className="size-4" />
                    </Link>
                </div>
                <Link href={`/programmation/tableau?jour=${day}`} className="btn btn-sm">
                    <Icon name="board" className="size-4" /> Tableau
                </Link>
            </div>

            <div className="grid grid-cols-1 gap-4 lg:grid-cols-[220px_minmax(0,1fr)]">
                <aside className="min-w-0">
                    <nav
                        className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 lg:mx-0 lg:flex-col lg:gap-1 lg:overflow-visible lg:px-0"
                        aria-label="Types de cours du jour"
                    >
                        {targets.map((t) => (
                            <TargetItem
                                key={t.key}
                                target={t}
                                active={t.key === target?.key}
                                onSelect={() => select(t.key)}
                            />
                        ))}
                        {otherTypes.length > 0 && (
                            <select
                                className="field w-auto shrink-0 py-1.5 text-sm lg:mt-2 lg:w-full"
                                value=""
                                onChange={async (e) => {
                                    const id = Number(e.target.value);
                                    if (!id || !(await confirmLeave())) return;
                                    dirty.current = false;
                                    setExtra((x) => [...x, id]);
                                    setSelected(`type-${id}`);
                                }}
                                aria-label="Programmer un autre type de cours"
                            >
                                <option value="">+ Autre type…</option>
                                {otherTypes.map((t) => (
                                    <option key={t.id} value={t.id}>
                                        {t.name}
                                    </option>
                                ))}
                            </select>
                        )}
                    </nav>
                    {classes.length === 0 && (
                        <p className="mt-3 hidden text-xs text-faint lg:block">Aucun cours au planning ce jour-là.</p>
                    )}
                </aside>

                {target ? (
                    target.locked && !target.workout ? (
                        <div className="card p-6 text-sm text-muted">
                            Un autre coach prépare cette séance en brouillon. Elle apparaîtra ici dès qu'il l'enverra
                            aux coachs.
                        </div>
                    ) : (
                        <WorkoutEditor
                            key={`${target.key}-${target.workout?.id ?? 'new'}`}
                            day={day}
                            target={target}
                            targets={targets}
                            from={props.from}
                            sources={props.sources}
                            library={props.library}
                            media={props.media.filter((m) => target.workout && m.workout_id === target.workout.id)}
                            onDirty={(d) => (dirty.current = d)}
                            onProgramApart={programApart}
                            onSelect={select}
                        />
                    )
                ) : (
                    <div className="card p-6 text-sm text-muted">
                        Aucun cours au planning ce jour-là. Choisissez un type de cours pour programmer quand même une
                        séance.
                    </div>
                )}
            </div>
        </AppLayout>
    );
}

function TargetItem({ target, active, onSelect }: { target: Target; active: boolean; onSelect: () => void }) {
    const status = statuses[statusOf(target)];
    const apart = target.parent !== undefined;
    return (
        <button
            type="button"
            onClick={onSelect}
            aria-current={active ? 'true' : undefined}
            className={`shrink-0 rounded-xl border px-3 py-2 text-left transition lg:w-full ${apart ? 'lg:ml-4 lg:w-[calc(100%-1rem)]' : ''} ${
                active ? 'border-volt-text bg-volt/10' : 'border-line bg-surface hover:border-faint'
            }`}
        >
            <div className="flex min-w-0 items-center gap-2">
                {apart ? (
                    <span className="text-xs text-info">↳</span>
                ) : (
                    <span
                        className="size-2.5 shrink-0 rounded-full"
                        style={{ background: target.color ?? 'var(--color-faint)' }}
                    />
                )}
                <span className="min-w-0 truncate text-sm font-semibold">{target.label}</span>
                <span className="ml-auto shrink-0 pl-1">
                    <Badge tone={status.tone}>{target.locked && !target.workout ? 'Verrouillé' : status.label}</Badge>
                </span>
            </div>
            <div className="mt-0.5 hidden truncate text-xs text-faint lg:block">
                {apart && <span className="text-info">À part · </span>}
                {target.workout?.title ||
                    (target.classes.length
                        ? target.classes.map((c) => time(c.starts_at)).join(' · ')
                        : 'Aucun cours ce jour')}
            </div>
        </button>
    );
}

type FormData = {
    date: string;
    class_type_id: number | null;
    class_id: number | null;
    title: string;
    blocks: WorkoutBlock[];
    coach_notes: string;
    visibility: WorkoutVisibility;
    score_type: ScoreType | null;
    focus: string;
    exercise_id: number | null;
};

function WorkoutEditor({
    day,
    target,
    targets,
    from,
    sources,
    library,
    media,
    onDirty,
    onProgramApart,
    onSelect,
}: {
    day: string;
    target: Target;
    targets: Target[];
    from: string;
    sources: Workout[];
    library: WorkoutTemplate[];
    media: MediaItem[];
    onDirty: (dirty: boolean) => void;
    onProgramApart: (classId: number) => void;
    onSelect: (key: string) => void;
}) {
    const { auth } = usePage<SharedProps>().props;
    const workout = target.workout;
    const form = useForm<FormData>({
        date: day,
        class_type_id: target.typeId,
        class_id: target.classId,
        title: workout?.title ?? '',
        blocks: workout?.blocks ?? [],
        coach_notes: workout?.coach_notes ?? '',
        visibility: workout?.visibility ?? 'coaches',
        score_type: workout?.score_type ?? null,
        focus: workout?.focus ?? '',
        exercise_id: workout?.exercise_id ?? null,
    });
    const [focus, setFocus] = useState<number | null>(null);
    const [preview, setPreview] = useState(false);
    const [picking, setPicking] = useState(false);
    const [shelf, setShelf] = useState<'library' | 'days'>('library');
    const addButton = useRef<HTMLButtonElement>(null);
    const blocks = form.data.blocks;

    useEffect(() => {
        onDirty(form.isDirty);
    }, [form.isDirty]);

    const save = () => {
        if (form.processing) return;
        const options = { preserveScroll: true, preserveState: true, onSuccess: () => form.setDefaults() };
        if (workout) form.put(`/programmation/${workout.id}`, options);
        else form.post('/programmation', options);
    };
    const saveRef = useRef(save);
    saveRef.current = save;
    useEffect(() => {
        const onKey = (e: globalThis.KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
                e.preventDefault();
                saveRef.current();
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, []);

    const setBlocks = (next: WorkoutBlock[]) => form.setData('blocks', next);
    const setBlock = (i: number, patch: Partial<WorkoutBlock>) =>
        setBlocks(blocks.map((b, j) => (j === i ? { ...b, ...patch } : b)));
    const move = (i: number, to: number) => {
        if (to < 0 || to >= blocks.length || to === i) return;
        const next = [...blocks];
        const [b] = next.splice(i, 1);
        next.splice(to, 0, b);
        setBlocks(next);
        setFocus(to);
    };
    const addBlock = (block: WorkoutBlock) => {
        setBlocks([...blocks, block]);
        setFocus(blocks.length);
    };
    const addBenchmark = (t: WorkoutTemplate) => {
        form.setData((d) => ({
            ...d,
            blocks: [...d.blocks, ...t.blocks.map((b) => ({ ...b }))],
            title: d.title || t.name,
            focus: d.focus || t.focus,
            score_type: d.score_type ?? t.score_type,
            exercise_id: d.exercise_id ?? t.exercise_id,
        }));
        setFocus(blocks.length);
    };
    const startFrom = async (
        w: Pick<Workout, 'title' | 'focus' | 'score_type' | 'exercise_id'> & {
            blocks: WorkoutBlock[] | null;
            coach_notes?: string;
        },
    ) => {
        const filled = form.data.title || blocks.some((b) => b.content.trim());
        if (filled && !(await ask('Remplacer le contenu actuel par cette séance ?'))) return;
        form.setData((d) => ({
            ...d,
            title: w.title,
            focus: w.focus,
            blocks: (w.blocks ?? []).map((b) => ({ ...b })),
            coach_notes: w.coach_notes ?? d.coach_notes,
            score_type: w.score_type,
            exercise_id: w.exercise_id,
        }));
        setPicking(false);
    };
    const keep = () =>
        router.post(
            '/programmation/bibliotheque',
            {
                name: form.data.title,
                category: 'box',
                focus: form.data.focus,
                blocks: form.data.blocks as unknown as Record<string, string | number>[],
                score_type: form.data.score_type,
                exercise_id: form.data.exercise_id,
            },
            { preserveScroll: true, preserveState: true },
        );

    const isOwnClass = target.classId !== null;
    const apartCandidates = target.classes.filter((c) => !targets.some((t) => t.classId === c.id));
    const canDelete = workout && (auth.user?.role !== 'coach' || workout.author_id === auth.user?.id);
    const status = statuses[workout ? form.data.visibility : 'empty'];
    const previewed = { ...(workout ?? {}), ...form.data, id: workout?.id ?? 0 } as Workout;

    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                save();
            }}
            className="grid min-w-0 gap-4 min-[1360px]:grid-cols-[minmax(0,1fr)_340px]"
        >
            <div className="min-w-0 space-y-4">
                <div className="card p-3 sm:p-4">
                    <div className="flex flex-wrap items-start gap-2">
                        <div className="mr-auto min-w-0">
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="h-display text-xl">
                                    {isOwnClass
                                        ? `Cours de ${target.label}${target.classes[0]?.class_type ? ` · ${target.classes[0].class_type.name}` : ''}`
                                        : target.label}
                                </h2>
                                <Badge tone={status.tone}>{status.label}</Badge>
                                {form.isDirty && <span className="text-xs text-warn">Non enregistré</span>}
                            </div>
                            <p className="mt-0.5 text-xs text-muted">
                                {isOwnClass
                                    ? 'Séance de ce cours seulement, à la place de celle de son type.'
                                    : apartCandidates.length > 0
                                      ? `Pour ${apartCandidates.length > 1 ? `les ${apartCandidates.length} cours` : 'le cours'} de ${apartCandidates.map((c) => time(c.starts_at)).join(', ')}`
                                      : target.classes.length > 0
                                        ? 'Tous les cours de ce type ont leur propre séance.'
                                        : target.typeId
                                          ? 'Aucun cours de ce type au planning ce jour-là.'
                                          : 'Pour tous les cours du jour sans séance de leur type.'}
                                {workout?.author && ` · par ${fullName(workout.author)}`}
                            </p>
                        </div>
                        <button type="button" className="btn btn-sm" onClick={() => setPicking(true)}>
                            <Icon name="copy" className="size-4" /> Bibliothèque…
                        </button>
                        <button
                            type="button"
                            className="btn btn-sm min-[1360px]:hidden"
                            onClick={() => setPreview((p) => !p)}
                            aria-pressed={preview}
                        >
                            <Icon name="eye" className="size-4" /> {preview ? 'Éditer' : 'Aperçu'}
                        </button>
                    </div>
                    {!isOwnClass && (apartCandidates.length > 0 || target.classes.length > apartCandidates.length) && (
                        <div className="mt-3 flex flex-wrap items-center gap-1.5 border-t border-line pt-3">
                            {target.classes.map((c) => {
                                const apart = targets.find((t) => t.classId === c.id);
                                return apart ? (
                                    <button
                                        key={c.id}
                                        type="button"
                                        className="btn btn-sm border-info/40 text-info"
                                        onClick={() => onSelect(apart.key)}
                                    >
                                        {time(c.starts_at)} · à part
                                    </button>
                                ) : (
                                    <span key={c.id} className="rounded-lg bg-surface-2 px-2 py-1 text-xs text-muted">
                                        {time(c.starts_at)}
                                        {c.coach && ` · ${c.coach.first_name}`}
                                    </span>
                                );
                            })}
                            {apartCandidates.length > 0 && (
                                <select
                                    className="field ml-auto w-auto py-1 text-xs"
                                    value=""
                                    onChange={(e) => e.target.value && onProgramApart(Number(e.target.value))}
                                    aria-label="Programmer ce cours à part"
                                >
                                    <option value="">Programmer ce cours à part…</option>
                                    {apartCandidates.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {time(c.starts_at)}
                                            {c.coach ? ` · ${c.coach.first_name}` : ''}
                                        </option>
                                    ))}
                                </select>
                            )}
                        </div>
                    )}
                </div>

                <div className={`${preview ? 'hidden' : ''} space-y-4 min-[1360px]:block`}>
                    <div className="card space-y-3 p-3 sm:p-4">
                        <input
                            className="field h-display py-2 text-xl"
                            value={form.data.title}
                            onChange={(e) => form.setData('title', e.target.value)}
                            placeholder="Titre de la séance, ex. Engine day"
                            aria-label="Titre"
                            required
                        />
                        {form.errors.title && <p className="text-xs text-danger">{form.errors.title}</p>}
                        <input
                            className="field text-sm"
                            value={form.data.focus}
                            onChange={(e) => form.setData('focus', e.target.value)}
                            placeholder="Thème, ex. Jambes / tirage — visible avant que le détail soit dévoilé"
                            aria-label="Thème"
                            maxLength={120}
                        />
                        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
                            <Segmented
                                label="Visible par"
                                value={form.data.visibility}
                                options={visibilities.map((v) => ({ key: v.key, label: v.label, title: v.hint }))}
                                onChange={(v) => form.setData('visibility', v)}
                            />
                            <label className="flex items-center gap-2 text-xs text-muted">
                                Score des adhérents
                                <select
                                    className="field w-auto py-1 text-sm"
                                    value={form.data.score_type ?? ''}
                                    onChange={(e) =>
                                        form.setData('score_type', (e.target.value || null) as ScoreType | null)
                                    }
                                >
                                    <option value="">Pas de score</option>
                                    {scoreTypes.map((s) => (
                                        <option key={s.key} value={s.key}>
                                            {s.label}
                                        </option>
                                    ))}
                                </select>
                            </label>
                        </div>
                        <p className="text-xs text-faint">
                            {visibilities.find((v) => v.key === form.data.visibility)?.hint}
                        </p>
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
                                        onClick={() => {
                                            setBlocks(s.blocks.map((b) => ({ ...b })));
                                            setFocus(0);
                                        }}
                                    >
                                        {s.name}
                                    </button>
                                ))}
                            </div>
                        </div>
                    )}

                    <div className="space-y-3">
                        {blocks.map((b, i) => (
                            <BlockCard
                                key={i}
                                block={b}
                                index={i}
                                count={blocks.length}
                                focus={focus === i}
                                onFocused={() => setFocus(null)}
                                onChange={(patch) => setBlock(i, patch)}
                                onMove={(to) => move(i, to)}
                                onDuplicate={() => {
                                    setBlocks([...blocks.slice(0, i + 1), { ...b }, ...blocks.slice(i + 1)]);
                                    setFocus(i + 1);
                                }}
                                onRemove={() => setBlocks(blocks.filter((_, j) => j !== i))}
                                onAddRequest={() => addButton.current?.click()}
                                onDropBlock={(from) => move(from, i)}
                            />
                        ))}
                    </div>
                    {form.errors.blocks && <p className="text-xs text-danger">{form.errors.blocks}</p>}

                    <AddBlockMenu
                        buttonRef={addButton}
                        onAdd={addBlock}
                        benchmarks={library.filter((t) => t.category !== 'box')}
                        onBenchmark={addBenchmark}
                    />

                    <div className="card p-3 sm:p-4">
                        <div className="label mb-2">Photos de la séance (démos de mouvements, tableau)</div>
                        {workout ? (
                            <MediaManager owner={{ workout_id: workout.id }} media={media} />
                        ) : (
                            <p className="text-sm text-muted">Enregistre la séance pour y ajouter des photos.</p>
                        )}
                    </div>

                    <div className="card p-3 sm:p-4">
                        <label className="label" htmlFor="coach-notes">
                            Notes pour les coachs — jamais montrées aux adhérents
                        </label>
                        <AutoTextarea
                            id="coach-notes"
                            className="field text-sm"
                            value={form.data.coach_notes}
                            onChange={(v) => form.setData('coach_notes', v)}
                            placeholder="Scaling, consignes, matériel…"
                            minRows={2}
                        />
                    </div>
                </div>

                <div className={`${preview ? '' : 'hidden'} min-[1360px]:hidden`}>
                    <Preview workout={previewed} />
                </div>

                <div className="sticky bottom-20 z-10 flex flex-wrap items-center gap-2 rounded-xl border border-line bg-surface/95 p-2 backdrop-blur md:bottom-3">
                    {canDelete && (
                        <button
                            type="button"
                            className="btn btn-sm btn-danger"
                            onClick={() =>
                                ask(
                                    isOwnClass
                                        ? 'Ce cours reprendra la séance de son type. Continuer ?'
                                        : 'Supprimer cette séance ?',
                                ).then(
                                    (ok) =>
                                        ok &&
                                        router.delete(`/programmation/${workout.id}`, {
                                            preserveScroll: true,
                                            onSuccess: () => isOwnClass && target.parent && onSelect(target.parent),
                                        }),
                                )
                            }
                        >
                            <Icon name="trash" className="size-4" />{' '}
                            {isOwnClass ? 'Revenir à la séance du type' : 'Supprimer'}
                        </button>
                    )}
                    <button
                        type="button"
                        className="btn btn-sm"
                        onClick={keep}
                        disabled={!form.data.title || blocks.length === 0}
                        title="Garder cette séance pour la reprendre un autre jour"
                    >
                        <Icon name="plus" className="size-4" /> Garder
                        <span className="hidden sm:inline">dans la bibliothèque</span>
                    </button>
                    <span className="ml-auto hidden text-xs text-faint sm:inline">Ctrl / ⌘ + S</span>
                    <button
                        className="btn btn-primary ml-auto sm:ml-0"
                        disabled={form.processing || (!form.isDirty && !!workout)}
                    >
                        {form.isDirty || !workout ? (
                            'Enregistrer'
                        ) : (
                            <>
                                <Icon name="check" className="size-4" /> Enregistré
                            </>
                        )}
                    </button>
                </div>
            </div>

            <aside className="hidden min-w-0 min-[1360px]:block">
                <div className="sticky top-4">
                    <Preview workout={previewed} />
                </div>
            </aside>

            <Modal open={picking} onClose={() => setPicking(false)} title="Partir d'une séance">
                <Segmented
                    label="Source"
                    value={shelf}
                    options={[
                        { key: 'library', label: 'Bibliothèque' },
                        { key: 'days', label: 'Jours passés' },
                    ]}
                    onChange={setShelf}
                />
                <div className="mt-3">
                    {shelf === 'library' ? (
                        <LibraryPicker library={library} onPick={(t) => startFrom({ ...t, title: t.name })} />
                    ) : (
                        <SourcePicker from={from} sources={sources} onPick={startFrom} />
                    )}
                </div>
            </Modal>
        </form>
    );
}

function Segmented<T extends string>({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: T;
    options: { key: T; label: string; title?: string }[];
    onChange: (v: T) => void;
}) {
    return (
        <div className="flex items-center gap-2">
            <span className="text-xs text-muted">{label}</span>
            <div
                role="radiogroup"
                aria-label={label}
                className="inline-flex rounded-lg border border-line bg-surface-2 p-0.5"
            >
                {options.map((o) => (
                    <button
                        key={o.key}
                        type="button"
                        role="radio"
                        aria-checked={value === o.key}
                        title={o.title}
                        onClick={() => onChange(o.key)}
                        className={`rounded-md px-2.5 py-1 text-xs font-semibold ${value === o.key ? 'bg-volt text-volt-ink' : 'text-muted hover:text-ink'}`}
                    >
                        {o.label}
                    </button>
                ))}
            </div>
        </div>
    );
}

function AutoTextarea({
    value,
    onChange,
    minRows = 3,
    textareaRef,
    ...rest
}: {
    value: string;
    onChange: (v: string) => void;
    minRows?: number;
    textareaRef?: (el: HTMLTextAreaElement | null) => void;
    id?: string;
    className?: string;
    placeholder?: string;
    onKeyDown?: (e: KeyboardEvent<HTMLTextAreaElement>) => void;
    'aria-label'?: string;
}) {
    const ref = useRef<HTMLTextAreaElement | null>(null);
    useLayoutEffect(() => {
        const el = ref.current;
        if (!el) return;
        el.style.height = 'auto';
        el.style.height = `${el.scrollHeight + 2}px`;
    }, [value]);
    return (
        <textarea
            {...rest}
            ref={(el) => {
                ref.current = el;
                textareaRef?.(el);
            }}
            rows={minRows}
            value={value}
            onChange={(e) => onChange(e.target.value)}
            style={{ resize: 'none', overflow: 'hidden' }}
        />
    );
}

function BlockCard({
    block,
    index,
    count,
    focus,
    onFocused,
    onChange,
    onMove,
    onDuplicate,
    onRemove,
    onAddRequest,
    onDropBlock,
}: {
    block: WorkoutBlock;
    index: number;
    count: number;
    focus: boolean;
    onFocused: () => void;
    onChange: (patch: Partial<WorkoutBlock>) => void;
    onMove: (to: number) => void;
    onDuplicate: () => void;
    onRemove: () => void;
    onAddRequest: () => void;
    onDropBlock: (from: number) => void;
}) {
    const area = useRef<HTMLTextAreaElement | null>(null);
    const [over, setOver] = useState(false);

    useEffect(() => {
        if (!focus) return;
        area.current?.focus();
        onFocused();
    }, [focus]);

    const insert = (text: string) => {
        const el = area.current;
        const at = el ? el.selectionStart : block.content.length;
        const before = block.content.slice(0, at);
        const glue = before && !before.endsWith('\n') ? '\n' : '';
        onChange({ content: before + glue + text + block.content.slice(at) });
        requestAnimationFrame(() => {
            el?.focus();
            const pos = (before + glue + text).length;
            el?.setSelectionRange(pos, pos);
        });
    };
    const pickFormat = (key: string) => {
        const f = formats.find((x) => x.key === key);
        const patch: Partial<WorkoutBlock> = { format: key };
        if (f?.cap && !block.time_cap_min) patch.time_cap_min = f.cap;
        if (f?.template && !block.content.trim()) patch.content = f.template;
        onChange(patch);
    };
    const pickKind = (kind: string) => {
        const keepTitle = block.title && block.title !== kindTitle(block.kind);
        onChange({ kind, title: keepTitle ? block.title : kindTitle(kind) });
    };
    const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
        if (e.altKey && (e.key === 'ArrowUp' || e.key === 'ArrowDown')) {
            e.preventDefault();
            onMove(index + (e.key === 'ArrowUp' ? -1 : 1));
        } else if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
            e.preventDefault();
            onAddRequest();
        }
    };

    return (
        <div
            className={`card p-2.5 sm:p-3 ${over ? 'border-volt-text' : ''}`}
            onDragOver={(e) => {
                e.preventDefault();
                setOver(true);
            }}
            onDragLeave={() => setOver(false)}
            onDrop={(e) => {
                e.preventDefault();
                setOver(false);
                const from = Number(e.dataTransfer.getData('text/x-block'));
                if (e.dataTransfer.getData('text/x-block') !== '' && from !== index) onDropBlock(from);
            }}
        >
            <div className="mb-2 flex flex-wrap items-center gap-1.5">
                <span
                    draggable
                    onDragStart={(e) => e.dataTransfer.setData('text/x-block', String(index))}
                    className="hidden cursor-grab text-faint sm:block"
                    title="Glisser pour déplacer"
                >
                    <Icon name="grip" className="size-4" />
                </span>
                <select
                    className="field w-auto py-1 text-xs font-semibold tracking-wider text-volt-text uppercase"
                    value={block.kind}
                    onChange={(e) => pickKind(e.target.value)}
                    aria-label="Type de bloc"
                >
                    {blockKinds.map((k) => (
                        <option key={k.kind} value={k.kind}>
                            {k.title}
                        </option>
                    ))}
                </select>
                <input
                    className="field min-w-24 flex-1 py-1 text-sm"
                    value={block.title}
                    onChange={(e) => onChange({ title: e.target.value })}
                    aria-label="Titre du bloc"
                />
                <select
                    className="field w-auto py-1 text-sm"
                    value={block.format ?? ''}
                    onChange={(e) => pickFormat(e.target.value)}
                    aria-label="Format"
                >
                    <option value="">Format…</option>
                    {formats.map((f) => (
                        <option key={f.key} value={f.key}>
                            {f.label}
                        </option>
                    ))}
                </select>
                <label className="flex items-center gap-1 text-xs text-muted">
                    Cap
                    <input
                        type="number"
                        min="1"
                        max="120"
                        inputMode="numeric"
                        className="field w-14 px-2 py-1 text-sm"
                        value={block.time_cap_min ?? ''}
                        onChange={(e) => onChange({ time_cap_min: e.target.value ? Number(e.target.value) : null })}
                        aria-label="Time cap en minutes"
                    />
                    min
                </label>
                <div className="ml-auto flex items-center">
                    <IconButton
                        label="Monter (Alt + ↑)"
                        disabled={index === 0}
                        onClick={() => onMove(index - 1)}
                        icon="arrowUp"
                    />
                    <IconButton
                        label="Descendre (Alt + ↓)"
                        disabled={index === count - 1}
                        onClick={() => onMove(index + 1)}
                        icon="arrowDown"
                    />
                    <IconButton label="Dupliquer le bloc" onClick={onDuplicate} icon="copy" />
                    <IconButton label="Retirer le bloc" onClick={onRemove} icon="trash" />
                </div>
            </div>
            <AutoTextarea
                textareaRef={(el) => (area.current = el)}
                className="field font-mono text-sm"
                value={block.content}
                onChange={(content) => onChange({ content })}
                onKeyDown={onKeyDown}
                placeholder={'Un mouvement par ligne, ex.\n21-15-9\nThrusters 43/30 kg'}
                aria-label={`Contenu du bloc ${block.title || index + 1}`}
            />
            <div className="mt-1 flex justify-end">
                <select
                    className="w-auto rounded-md bg-transparent px-1 py-0.5 text-xs text-faint hover:text-ink"
                    value=""
                    onChange={(e) => e.target.value && insert(e.target.value)}
                    aria-label="Insérer une ligne toute prête"
                >
                    <option value="">+ Insérer…</option>
                    {snippets.map((s) => (
                        <option key={s} value={s}>
                            {s}
                        </option>
                    ))}
                </select>
            </div>
        </div>
    );
}

function IconButton({
    label,
    icon,
    onClick,
    disabled,
}: {
    label: string;
    icon: string;
    onClick: () => void;
    disabled?: boolean;
}) {
    return (
        <button
            type="button"
            className="rounded-md p-1.5 text-faint hover:bg-surface-3 hover:text-ink disabled:opacity-30"
            title={label}
            aria-label={label}
            disabled={disabled}
            onClick={onClick}
        >
            <Icon name={icon} className="size-4" />
        </button>
    );
}

function AddBlockMenu({
    buttonRef,
    onAdd,
    benchmarks,
    onBenchmark,
}: {
    buttonRef: RefObject<HTMLButtonElement | null>;
    onAdd: (b: WorkoutBlock) => void;
    benchmarks: WorkoutTemplate[];
    onBenchmark: (t: WorkoutTemplate) => void;
}) {
    const [open, setOpen] = useState(false);
    const menu = useRef<HTMLDivElement>(null);
    useEffect(() => {
        if (!open) return;
        menu.current?.querySelector('button')?.focus();
        const close = (e: MouseEvent) => !menu.current?.parentElement?.contains(e.target as Node) && setOpen(false);
        document.addEventListener('mousedown', close);
        return () => document.removeEventListener('mousedown', close);
    }, [open]);
    const pick = (kind: (typeof blockKinds)[number]) => {
        setOpen(false);
        onAdd({ kind: kind.kind, title: kind.title, content: '' });
    };

    return (
        <div className="relative">
            <button
                ref={buttonRef}
                type="button"
                className="btn w-full border-dashed"
                onClick={() => setOpen((o) => !o)}
                aria-expanded={open}
            >
                <Icon name="plus" className="size-4" /> Ajouter un bloc
                <span className="hidden text-xs font-normal text-faint sm:inline">Ctrl / ⌘ + Entrée</span>
            </button>
            {open && (
                <div
                    ref={menu}
                    className="absolute inset-x-0 top-full z-20 mt-1 grid gap-3 rounded-xl border border-line bg-surface p-2 shadow-2xl"
                    onKeyDown={(e) => {
                        if (e.key === 'Escape') {
                            setOpen(false);
                            buttonRef.current?.focus();
                        }
                        const n = Number(e.key);
                        if (n >= 1 && n <= blockKinds.length) {
                            e.preventDefault();
                            pick(blockKinds[n - 1]);
                        }
                    }}
                >
                    <div className="grid grid-cols-2 gap-1 sm:grid-cols-4">
                        {blockKinds.map((k, i) => (
                            <button
                                key={k.kind}
                                type="button"
                                className="btn btn-sm justify-start"
                                onClick={() => pick(k)}
                            >
                                <kbd className="text-[10px] text-faint">{i + 1}</kbd> {k.title}
                            </button>
                        ))}
                    </div>
                    <div className="border-t border-line pt-2">
                        <div className="label">Benchmark</div>
                        <div className="flex flex-wrap gap-1">
                            {benchmarks.map((b) => (
                                <button
                                    key={b.id}
                                    type="button"
                                    className="rounded-md bg-surface-2 px-2 py-1 text-xs hover:bg-surface-3"
                                    onClick={() => {
                                        setOpen(false);
                                        onBenchmark(b);
                                    }}
                                >
                                    {b.name}
                                </button>
                            ))}
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

function Preview({ workout }: { workout: Workout }) {
    const [coaches, setCoaches] = useState(false);
    const empty = !workout.title && !(workout.blocks ?? []).length;
    let note: ReactNode = null;
    if (!coaches && workout.visibility !== 'members') note = 'Pas encore visible des adhérents.';
    if (coaches && workout.visibility === 'draft') note = 'Brouillon : les autres coachs ne le voient pas encore.';
    return (
        <div className="card p-4">
            <div className="mb-3 flex items-center justify-between gap-2">
                <span className="label mb-0">Aperçu</span>
                <Segmented
                    label="Vue"
                    value={coaches ? 'coaches' : 'members'}
                    options={[
                        { key: 'members', label: 'Adhérents' },
                        { key: 'coaches', label: 'Coachs' },
                    ]}
                    onChange={(v) => setCoaches(v === 'coaches')}
                />
            </div>
            {note && <p className="mb-3 rounded-lg bg-surface-2 px-3 py-2 text-xs text-muted">{note}</p>}
            {empty ? (
                <p className="text-sm text-faint">La séance s'affichera ici au fil de la saisie.</p>
            ) : (
                <WorkoutView workout={workout} coachNotes={coaches} />
            )}
        </div>
    );
}

function LibraryPicker({ library, onPick }: { library: WorkoutTemplate[]; onPick: (t: WorkoutTemplate) => void }) {
    const { auth } = usePage<SharedProps>().props;
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState<WorkoutTemplate['category'] | ''>('');
    const needle = query.trim().toLowerCase();
    const shown = library.filter(
        (t) =>
            (!category || t.category === category) &&
            (!needle ||
                `${t.name} ${t.focus} ${t.blocks.map((b) => b.content).join(' ')}`.toLowerCase().includes(needle)),
    );
    const canRemove = (t: WorkoutTemplate) => auth.user?.role !== 'coach' || t.author_id === auth.user?.id;
    return (
        <div className="space-y-3">
            <input
                type="search"
                className="field"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Chercher : Fran, thrusters, Jambes…"
                aria-label="Chercher dans la bibliothèque"
            />
            <div className="flex flex-wrap gap-1.5">
                {[{ key: '' as const, label: 'Tout' }, ...templateCategories].map((c) => (
                    <button
                        key={c.key}
                        type="button"
                        aria-pressed={category === c.key}
                        onClick={() => setCategory(c.key)}
                        className={`rounded-full px-3 py-1 text-xs font-semibold ${
                            category === c.key ? 'bg-volt text-volt-ink' : 'bg-surface-2 text-muted hover:bg-surface-3'
                        }`}
                    >
                        {c.label}
                    </button>
                ))}
            </div>
            {shown.length === 0 ? (
                <p className="py-6 text-center text-sm text-faint">
                    {category === 'box' && !needle
                        ? 'Aucune séance de la box : gardez-en une avec « Garder dans la bibliothèque » sous l’éditeur.'
                        : 'Aucune séance ne correspond.'}
                </p>
            ) : (
                <div className="space-y-2">
                    {shown.map((t) => (
                        <div key={t.id} className="flex items-stretch gap-1 rounded-xl bg-surface-2 hover:bg-surface-3">
                            <button type="button" onClick={() => onPick(t)} className="min-w-0 flex-1 p-3 text-left">
                                <div className="mb-1 flex flex-wrap items-center gap-2">
                                    <span className="font-semibold">{t.name}</span>
                                    <Badge>{templateCategories.find((c) => c.key === t.category)?.label}</Badge>
                                    {t.focus && <span className="text-xs text-muted">{t.focus}</span>}
                                </div>
                                <div className="line-clamp-2 text-xs whitespace-pre-line text-muted">
                                    {t.blocks.map((b) => b.content).join(' · ')}
                                </div>
                            </button>
                            {t.category === 'box' && canRemove(t) && (
                                <button
                                    type="button"
                                    className="px-3 text-faint hover:text-danger"
                                    aria-label={`Retirer ${t.name} de la bibliothèque`}
                                    onClick={() =>
                                        ask(`Retirer « ${t.name} » de la bibliothèque ?`).then(
                                            (ok) =>
                                                ok &&
                                                router.delete(`/programmation/bibliotheque/${t.id}`, {
                                                    preserveScroll: true,
                                                    preserveState: true,
                                                }),
                                        )
                                    }
                                >
                                    <Icon name="trash" className="size-4" />
                                </button>
                            )}
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}

function SourcePicker({ from, sources, onPick }: { from: string; sources: Workout[]; onPick: (w: Workout) => void }) {
    const [day, setDay] = useState(from.slice(0, 10));
    const load = (depuis: string) => {
        setDay(depuis);
        if (depuis) router.reload({ only: ['sources', 'from'], data: { depuis } });
    };
    return (
        <div className="space-y-3">
            <div className="flex items-center gap-2">
                <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => load(addDays(day, -1))}
                    aria-label="Jour précédent"
                >
                    <Icon name="chevronLeft" className="size-4" />
                </button>
                <input
                    type="date"
                    className="field"
                    value={day}
                    onChange={(e) => load(e.target.value)}
                    aria-label="Jour"
                />
                <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => load(addDays(day, 1))}
                    aria-label="Jour suivant"
                >
                    <Icon name="chevronRight" className="size-4" />
                </button>
            </div>
            <p className="text-xs text-muted capitalize">{dayLabel(day)}</p>
            {sources.length === 0 ? (
                <p className="py-6 text-center text-sm text-faint">Rien de programmé ce jour-là.</p>
            ) : (
                <div className="space-y-2">
                    {sources.map((w) => (
                        <button
                            key={w.id}
                            type="button"
                            onClick={() => onPick(w)}
                            className="block w-full rounded-xl bg-surface-2 p-3 text-left hover:bg-surface-3"
                        >
                            <div className="mb-1 flex flex-wrap items-center gap-2">
                                <Badge>
                                    {w.class
                                        ? `Cours de ${time(w.class.starts_at)}`
                                        : (w.class_type?.name ?? 'Tous les cours')}
                                </Badge>
                                <Badge tone={statuses[w.visibility].tone}>{statuses[w.visibility].label}</Badge>
                            </div>
                            <div className="font-semibold">{w.title}</div>
                            <div className="truncate text-xs text-muted">
                                {(w.blocks ?? []).map((b) => b.title).join(' · ')}
                            </div>
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
}
