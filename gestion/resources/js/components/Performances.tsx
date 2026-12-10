import { router, useForm } from '@inertiajs/react';
import { useMemo, useState, type FormEvent } from 'react';

import { date, todayISO } from '@/lib/format';
import { categoryLabel, formatScore, lowerIsBetter, scoreOf, scoreTypes } from '@/lib/performance';
import type { Exercise, Performance, ScoreType } from '@/lib/types';
import { Badge, Empty, Field, Icon, Toggle } from '@/lib/ui';
import { ask } from '@/lib/confirm';

const num = (s: string) => (s === '' ? 0 : Math.max(0, Number(s.replace(',', '.')) || 0));

// ScoreFields types a score in the unit people say it in (kg, min:s, rounds + reps) and keeps it
// in whole units.
export function ScoreFields({
    type,
    value,
    reps,
    onChange,
    error,
}: {
    type: ScoreType;
    value: number;
    reps: number;
    onChange: (value: number, reps: number) => void;
    error?: string;
}) {
    const input = 'field text-lg';
    const shown = (n: number) => (n ? String(n) : '');
    let fields;
    switch (type) {
        case 'load':
            fields = (
                <Field label="Charge (kg)" className="flex-1">
                    <input
                        className={input}
                        type="number"
                        inputMode="decimal"
                        step="0.5"
                        min="0"
                        value={value ? value / 1000 : ''}
                        onChange={(e) => onChange(Math.round(num(e.target.value) * 1000), 0)}
                    />
                </Field>
            );
            break;
        case 'time': {
            const min = Math.floor(value / 60);
            const sec = value % 60;
            fields = (
                <>
                    <Field label="Minutes" className="flex-1">
                        <input
                            className={input}
                            type="number"
                            inputMode="numeric"
                            min="0"
                            value={shown(min)}
                            onChange={(e) => onChange(Math.round(num(e.target.value)) * 60 + sec, 0)}
                        />
                    </Field>
                    <Field label="Secondes" className="flex-1">
                        <input
                            className={input}
                            type="number"
                            inputMode="numeric"
                            min="0"
                            max="59"
                            value={shown(sec)}
                            onChange={(e) => onChange(min * 60 + Math.min(59, Math.round(num(e.target.value))), 0)}
                        />
                    </Field>
                </>
            );
            break;
        }
        case 'rounds_reps':
            fields = (
                <>
                    <Field label="Rounds" className="flex-1">
                        <input
                            className={input}
                            type="number"
                            inputMode="numeric"
                            min="0"
                            value={shown(value)}
                            onChange={(e) => onChange(Math.round(num(e.target.value)), reps)}
                        />
                    </Field>
                    <Field label="+ reps" className="flex-1">
                        <input
                            className={input}
                            type="number"
                            inputMode="numeric"
                            min="0"
                            value={shown(reps)}
                            onChange={(e) => onChange(value, Math.round(num(e.target.value)))}
                        />
                    </Field>
                </>
            );
            break;
        default:
            fields = (
                <Field label={scoreTypes.find((s) => s.key === type)?.label} className="flex-1">
                    <input
                        className={input}
                        type="number"
                        inputMode="numeric"
                        min="0"
                        value={shown(value)}
                        onChange={(e) => onChange(Math.round(num(e.target.value)), 0)}
                    />
                </Field>
            );
    }
    return (
        <div>
            <div className="flex gap-2">{fields}</div>
            {error && <p className="mt-1 text-xs text-danger">{error}</p>}
        </div>
    );
}

// PerformanceForm logs a result on the catalogue, or changes one already logged.
export function PerformanceForm({
    exercises,
    performance,
    url,
    onDone,
    onDelete,
}: {
    exercises: Exercise[];
    performance?: Performance;
    url: string;
    onDone: () => void;
    onDelete?: () => void;
}) {
    const active = exercises.filter((e) => !e.archived);
    const form = useForm({
        exercise_id: performance?.exercise_id ?? active[0]?.id ?? 0,
        date: performance?.date.slice(0, 10) ?? todayISO(),
        value: performance?.value ?? 0,
        reps: performance?.reps ?? 0,
        rx: performance?.rx ?? true,
        note: performance?.note ?? '',
    });
    const exercise = exercises.find((e) => e.id === form.data.exercise_id);
    const type = performance?.score_type ?? exercise?.score_type ?? 'load';
    const isWod = !!performance?.workout_id;
    const submit = (e: FormEvent) => {
        e.preventDefault();
        const options = { preserveScroll: true, onSuccess: onDone };
        if (performance) form.put(url, options);
        else form.post(url, options);
    };

    return (
        <form onSubmit={submit} className="space-y-4">
            {performance ? (
                <div>
                    <div className="label">{isWod ? 'WOD' : 'Mouvement'}</div>
                    <div className="font-semibold">
                        {performance.exercise?.name ?? performance.workout?.title ?? 'WOD'}
                    </div>
                </div>
            ) : (
                <Field label="Mouvement" error={form.errors.exercise_id}>
                    <select
                        className="field"
                        value={form.data.exercise_id}
                        onChange={(e) =>
                            form.setData({ ...form.data, exercise_id: Number(e.target.value), value: 0, reps: 0 })
                        }
                    >
                        {Object.entries(groupBy(active, (e) => e.category)).map(([category, list]) => (
                            <optgroup key={category} label={categoryLabel(category)}>
                                {list.map((e) => (
                                    <option key={e.id} value={e.id}>
                                        {e.name}
                                    </option>
                                ))}
                            </optgroup>
                        ))}
                    </select>
                </Field>
            )}
            <ScoreFields
                type={type}
                value={form.data.value}
                reps={form.data.reps}
                onChange={(value, reps) => form.setData({ ...form.data, value, reps })}
                error={form.errors.value ?? form.errors.reps}
            />
            <div className="grid grid-cols-2 items-end gap-3">
                <Field label="Date" error={form.errors.date}>
                    <input
                        className="field"
                        type="date"
                        max={todayISO()}
                        disabled={isWod}
                        value={form.data.date}
                        onChange={(e) => form.setData('date', e.target.value)}
                    />
                </Field>
                <div className="pb-1">
                    <Toggle
                        checked={form.data.rx}
                        onChange={(v) => form.setData('rx', v)}
                        label={form.data.rx ? 'RX' : 'Scaled'}
                    />
                </div>
            </div>
            <Field label="Note (facultatif)" error={form.errors.note}>
                <input
                    className="field"
                    value={form.data.note}
                    placeholder="Ceinture, élastique, sensations…"
                    onChange={(e) => form.setData('note', e.target.value)}
                />
            </Field>
            <div className="flex justify-between gap-2">
                {onDelete ? (
                    <button type="button" className="btn btn-danger" onClick={onDelete}>
                        Supprimer
                    </button>
                ) : (
                    <span />
                )}
                <button className="btn btn-primary" disabled={form.processing || (!form.data.value && !form.data.reps)}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}

export function WodScoreForm({ workoutId, type, onDone }: { workoutId: number; type: ScoreType; onDone?: () => void }) {
    const form = useForm({ value: 0, reps: 0, rx: true, note: '' });
    return (
        <form
            className="space-y-3"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/espace/wods/${workoutId}/scores`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <ScoreFields
                type={type}
                value={form.data.value}
                reps={form.data.reps}
                onChange={(value, reps) => form.setData({ ...form.data, value, reps })}
                error={form.errors.value}
            />
            <Toggle
                checked={form.data.rx}
                onChange={(v) => form.setData('rx', v)}
                label={form.data.rx ? 'RX' : 'Scaled'}
            />
            <input
                className="field"
                value={form.data.note}
                placeholder="Note (facultatif)"
                onChange={(e) => form.setData('note', e.target.value)}
            />
            <button
                className="btn btn-primary w-full"
                disabled={form.processing || (!form.data.value && !form.data.reps)}
            >
                Enregistrer mon score
            </button>
        </form>
    );
}

function groupBy<T>(list: T[], key: (t: T) => string) {
    return list.reduce<Record<string, T[]>>((groups, item) => {
        (groups[key(item)] ??= []).push(item);
        return groups;
    }, {});
}

const score = (p: Performance) => formatScore(p.score_type, p.value, p.reps);

// ProgressChart draws one exercise's results over time, better always upwards: a time going
// down is progress. Scaled results are hollow, the record ringed.
export function ProgressChart({ performances }: { performances: Performance[] }) {
    const [hover, setHover] = useState<number | null>(null);
    if (performances.length < 2)
        return <p className="text-sm text-muted">Le graphique apparaît dès la deuxième performance.</p>;
    const type = performances[0].score_type;
    const W = 600;
    const H = 200;
    const pad = { l: 56, r: 16, t: 16, b: 28 };
    const times = performances.map((p) => new Date(p.date.slice(0, 10) + 'T12:00:00Z').getTime());
    const values = performances.map(scoreOf);
    const [t0, t1] = [Math.min(...times), Math.max(...times)];
    let [v0, v1] = [Math.min(...values), Math.max(...values)];
    if (v0 === v1) [v0, v1] = [v0 * 0.9, v1 * 1.1 || 1];
    const margin = (v1 - v0) * 0.1;
    [v0, v1] = [Math.max(0, v0 - margin), v1 + margin];
    const x = (t: number) => pad.l + (t1 === t0 ? 0.5 : (t - t0) / (t1 - t0)) * (W - pad.l - pad.r);
    const up = (v: number) => (v - v0) / (v1 - v0);
    const y = (v: number) => pad.t + (1 - (lowerIsBetter(type) ? 1 - up(v) : up(v))) * (H - pad.t - pad.b);
    const ticks = [0, 0.5, 1].map((f) => v0 + f * (v1 - v0));
    const points = performances.map((p, i) => ({ p, cx: x(times[i]), cy: y(values[i]) }));
    const shown = hover !== null ? points[hover] : null;

    return (
        <div className="relative">
            <svg
                viewBox={`0 0 ${W} ${H}`}
                className="w-full"
                role="img"
                aria-label="Progression"
                onMouseLeave={() => setHover(null)}
            >
                {ticks.map((v) => (
                    <g key={v}>
                        <line
                            x1={pad.l}
                            x2={W - pad.r}
                            y1={y(v)}
                            y2={y(v)}
                            stroke="var(--color-line)"
                            strokeWidth={1}
                        />
                        <text x={pad.l - 8} y={y(v) + 4} textAnchor="end" fontSize={11} fill="var(--color-muted)">
                            {formatScore(type, type === 'rounds_reps' ? Math.floor(v) : Math.round(v))}
                        </text>
                    </g>
                ))}
                <text x={pad.l} y={H - 8} fontSize={11} fill="var(--color-muted)">
                    {date(performances[0].date)}
                </text>
                <text x={W - pad.r} y={H - 8} fontSize={11} fill="var(--color-muted)" textAnchor="end">
                    {date(performances[performances.length - 1].date)}
                </text>
                <polyline
                    points={points.map((pt) => `${pt.cx},${pt.cy}`).join(' ')}
                    fill="none"
                    stroke="var(--color-volt)"
                    strokeWidth={2}
                    strokeLinejoin="round"
                />
                {points.map((pt, i) => (
                    <g key={pt.p.id} onMouseEnter={() => setHover(i)} onClick={() => setHover(i)}>
                        {pt.p.is_record && (
                            <circle
                                cx={pt.cx}
                                cy={pt.cy}
                                r={9}
                                fill="none"
                                stroke="var(--color-volt)"
                                strokeWidth={1.5}
                            />
                        )}
                        <circle
                            cx={pt.cx}
                            cy={pt.cy}
                            r={hover === i ? 6 : 4.5}
                            fill={pt.p.rx ? 'var(--color-volt)' : 'var(--color-surface)'}
                            stroke="var(--color-volt)"
                            strokeWidth={2}
                        />
                        <circle cx={pt.cx} cy={pt.cy} r={16} fill="transparent" />
                    </g>
                ))}
            </svg>
            {shown && (
                <div className="pointer-events-none absolute top-0 right-0 rounded-lg border border-line bg-surface-2 px-3 py-1.5 text-xs">
                    <span className="font-semibold">{score(shown.p)}</span> · {date(shown.p.date)} ·{' '}
                    {shown.p.rx ? 'RX' : 'Scaled'}
                </div>
            )}
            <div className="mt-1 flex gap-4 text-[11px] text-muted">
                <span className="flex items-center gap-1">
                    <span className="inline-block size-2.5 rounded-full bg-volt" /> RX
                </span>
                <span className="flex items-center gap-1">
                    <span className="inline-block size-2.5 rounded-full border-2 border-volt-text" /> Scaled
                </span>
                <span>{lowerIsBetter(type) ? 'Temps : plus haut = plus rapide' : 'Plus haut = mieux'}</span>
            </div>
        </div>
    );
}

export function RecordBadge() {
    return <Badge tone="volt">PR</Badge>;
}

// PerformanceBoard is a member's log by exercise: their record on each, and an exercise's
// progress and history once picked.
type ListProps = {
    onEdit?: (p: Performance) => void;
    onDelete?: (p: Performance) => void;
    entries?: (p: Performance) => string | null;
};

export function PerformanceBoard({ performances, ...actions }: ListProps & { performances: Performance[] }) {
    const byExercise = useMemo(() => {
        const groups = groupBy(
            performances.filter((p) => p.exercise),
            (p) => String(p.exercise_id),
        );
        return Object.values(groups)
            .map((list) => ({
                exercise: list[0].exercise!,
                list,
                record: list.find((p) => p.is_record) ?? list[list.length - 1],
                last: list[list.length - 1],
            }))
            .sort((a, b) => b.last.date.localeCompare(a.last.date));
    }, [performances]);
    const [selected, setSelected] = useState<number | null>(null);
    const current = byExercise.find((g) => g.exercise.id === selected);

    if (byExercise.length === 0) return <Empty>Aucune performance notée pour l'instant.</Empty>;

    if (current) {
        return (
            <div className="space-y-4">
                <button
                    className="inline-flex items-center gap-1 text-sm text-muted hover:text-ink"
                    onClick={() => setSelected(null)}
                >
                    <Icon name="chevronLeft" className="size-4" /> Tous les records
                </button>
                <div className="flex flex-wrap items-end justify-between gap-2">
                    <div>
                        <div className="text-xs text-muted">{categoryLabel(current.exercise.category)}</div>
                        <h3 className="h-display text-2xl">{current.exercise.name}</h3>
                    </div>
                    <div className="text-right">
                        <div className="label">Record</div>
                        <div className="h-display text-2xl text-volt-text">{score(current.record)}</div>
                    </div>
                </div>
                <ProgressChart performances={current.list} />
                <HistoryList list={[...current.list].reverse()} {...actions} />
            </div>
        );
    }

    return (
        <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            {byExercise.map((g) => (
                <li key={g.exercise.id}>
                    <button
                        onClick={() => setSelected(g.exercise.id)}
                        className="flex w-full items-center justify-between gap-3 rounded-xl bg-surface-2 px-4 py-3 text-left hover:bg-surface-3"
                    >
                        <span className="min-w-0">
                            <span className="block truncate font-semibold">{g.exercise.name}</span>
                            <span className="text-xs text-muted">
                                {g.list.length} perf. · dernière le {date(g.last.date)}
                            </span>
                        </span>
                        <span className="flex shrink-0 items-center gap-2">
                            <span className="h-display text-xl">{score(g.record)}</span>
                            <RecordBadge />
                        </span>
                    </button>
                </li>
            ))}
        </ul>
    );
}

export function HistoryList({ list, onEdit, onDelete, entries }: ListProps & { list: Performance[] }) {
    return (
        <ul className="divide-y divide-line rounded-xl border border-line text-sm">
            {list.map((p) => (
                <li key={p.id} className="flex items-center justify-between gap-2 px-3 py-2.5">
                    <span className="min-w-0">
                        <span className="flex flex-wrap items-center gap-2">
                            <span className="font-semibold">{score(p)}</span>
                            {p.is_record && <RecordBadge />}
                            <Badge tone={p.rx ? 'ok' : 'muted'}>{p.rx ? 'RX' : 'Scaled'}</Badge>
                        </span>
                        <span className="block truncate text-xs text-muted">
                            {date(p.date)}
                            {p.workout && ` · ${p.workout.title || 'WOD'}`}
                            {p.note && ` · ${p.note}`}
                            {entries?.(p) && ` · ${entries(p)}`}
                        </span>
                    </span>
                    {onEdit && (
                        <button className="btn btn-sm shrink-0" onClick={() => onEdit(p)} aria-label="Modifier">
                            <Icon name="edit" className="size-4" />
                        </button>
                    )}
                    {onDelete && (
                        <button className="btn btn-sm shrink-0" onClick={() => onDelete(p)} aria-label="Supprimer">
                            <Icon name="trash" className="size-4" />
                        </button>
                    )}
                </li>
            ))}
        </ul>
    );
}

export const deletePerformance = (url: string, onDone: () => void) =>
    ask('Supprimer cette performance ?').then((ok) => ok && router.delete(url, { preserveScroll: true, onSuccess: onDone }));
