import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { time, todayISO } from '@/lib/format';
import type { ClassSession, SharedProps, Workout } from '@/lib/types';
import { Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { addDays, dayLabel, statuses, visibilities } from '@/lib/workout';
import { ask } from '@/lib/confirm';

interface Props {
    week: string;
    workouts: Workout[];
    classes: ClassSession[];
}

export default function Programming({ week, workouts, classes }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [copying, setCopying] = useState(false);
    const days = Array.from({ length: 7 }, (_, i) => addDays(week, i));
    const today = todayISO();
    const go = (semaine: string) => router.get('/programmation', { semaine });
    const counts = visibilities.map((v) => ({ ...v, n: workouts.filter((w) => w.visibility === v.key).length }));

    return (
        <AppLayout title="Programmation">
            <PageHeader
                title="Programmation"
                subtitle="Une séance par jour et par type de cours, pour tous ses cours ; un cours peut avoir la sienne à part. Les coachs la voient dès qu'elle n'est plus en brouillon, les adhérents quand vous la publiez."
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
                                    ask('Rendre toute la semaine visible aux adhérents ?').then((ok) => ok && router.put(
                                        '/programmation/semaine/publication',
                                        { week, visibility: 'members' },
                                        { preserveScroll: true },
                                    ))
                                }
                            >
                                Publier la semaine aux adhérents
                            </button>
                        )}
                    </div>
                )}
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
                {days.map((d) => (
                    <DayCard key={d} day={d} today={d === today} rows={rowsOf(d, workouts, classes)} />
                ))}
            </div>

            <Modal open={copying} onClose={() => setCopying(false)} title="Copier une semaine">
                <CopyForm week={week} onDone={() => setCopying(false)} />
            </Modal>
        </AppLayout>
    );
}

// A row of a day card: a class type's session for the day (or its classes still waiting for one),
// a class's own session, or the day's session for every class.
interface Row {
    key: string;
    href: string;
    label: string;
    color?: string;
    workout?: Workout;
    times: string[];
    apart?: boolean;
}

function rowsOf(day: string, workouts: Workout[], classes: ClassSession[]): Row[] {
    const ofDay = workouts.filter((w) => w.date.slice(0, 10) === day);
    const dayClasses = classes.filter((c) => dayOf(c.starts_at) === day);
    const ids: number[] = [];
    dayClasses.forEach((c) => !ids.includes(c.class_type_id) && ids.push(c.class_type_id));
    ofDay.forEach((w) => w.class_type_id && !w.class_id && !ids.includes(w.class_type_id) && ids.push(w.class_type_id));
    const rows: Row[] = [];
    for (const id of ids) {
        const own = dayClasses.filter((c) => c.class_type_id === id);
        const workout = ofDay.find((w) => w.class_type_id === id && !w.class_id);
        const type = own[0]?.class_type ?? workout?.class_type;
        rows.push({
            key: `type-${id}`,
            href: `/programmation/jours/${day}?type=${id}`,
            label: type?.name ?? 'Type archivé',
            color: type?.color,
            workout,
            times: own.map((c) => time(c.starts_at)),
        });
        for (const c of own) {
            const apart = ofDay.find((w) => w.class_id === c.id);
            if (apart)
                rows.push({
                    key: `class-${c.id}`,
                    href: `/programmation/jours/${day}?cours=${c.id}`,
                    label: time(c.starts_at),
                    workout: apart,
                    times: [],
                    apart: true,
                });
        }
    }
    const all = ofDay.find((w) => !w.class_type_id && !w.class_id);
    if (all)
        rows.push({
            key: 'all',
            href: `/programmation/jours/${day}`,
            label: 'Tous les cours',
            workout: all,
            times: [],
        });
    return rows;
}

const dayOf = (iso: string) => new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Paris' }).format(new Date(iso));

function DayCard({ day, today, rows }: { day: string; today: boolean; rows: Row[] }) {
    return (
        <section className={`card flex flex-col ${today ? 'border-volt-text/60' : ''}`}>
            <header className="flex items-center justify-between border-b border-line px-4 py-3">
                <Link href={`/programmation/jours/${day}`} className="h-display text-lg capitalize hover:text-volt-text">
                    {dayLabel(day)}
                </Link>
                <div className="flex gap-1">
                    {rows.some((r) => r.workout) && (
                        <Link href={`/programmation/tableau?jour=${day}`} className="btn btn-sm" aria-label="Tableau">
                            <Icon name="eye" className="size-4" />
                        </Link>
                    )}
                    <Link
                        href={`/programmation/jours/${day}`}
                        className="btn btn-sm"
                        aria-label="Programmer la journée"
                    >
                        <Icon name="edit" className="size-4" />
                    </Link>
                </div>
            </header>
            <div className="flex-1 space-y-1 p-2">
                {rows.length === 0 && (
                    <Link
                        href={`/programmation/jours/${day}`}
                        className="block rounded-xl border border-dashed border-line p-4 text-center text-sm text-faint hover:border-volt-text/50 hover:text-muted"
                    >
                        Aucun cours · programmer quand même
                    </Link>
                )}
                {rows.map((r) => {
                    const status = statuses[r.workout?.visibility ?? 'empty'];
                    return (
                        <Link
                            key={r.key}
                            href={r.href}
                            className={`flex items-start gap-2 rounded-xl px-2.5 py-2 hover:bg-surface-2 ${r.apart ? 'ml-4' : ''}`}
                        >
                            {r.apart ? (
                                <span className="mt-0.5 text-xs text-info">↳</span>
                            ) : (
                                <span
                                    className="mt-1.5 size-2.5 shrink-0 rounded-full"
                                    style={{ background: r.color ?? 'var(--color-faint)' }}
                                />
                            )}
                            <span className="min-w-0 flex-1">
                                <span className="flex items-center gap-2">
                                    <span className={`truncate text-sm font-semibold ${r.apart ? 'text-muted' : ''}`}>
                                        {r.label}
                                    </span>
                                    {r.apart && <Badge tone="info">À part</Badge>}
                                    <span className="ml-auto">
                                        <Badge tone={status.tone}>{status.label}</Badge>
                                    </span>
                                </span>
                                <span className="block truncate text-xs text-muted">
                                    {r.workout ? (
                                        r.workout.title || 'Sans titre'
                                    ) : (
                                        <span className="text-faint">Rien de programmé</span>
                                    )}
                                    {!r.apart && r.times.length > 0 && (
                                        <span className="text-faint"> · {r.times.join(' · ')}</span>
                                    )}
                                </span>
                            </span>
                        </Link>
                    );
                })}
            </div>
        </section>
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
                Les séances sont copiées en brouillon, jour par jour et type par type ; celles déjà programmées sont
                laissées telles quelles. Une séance à part suit le cours du même type à la même heure, et n'est pas
                copiée s'il n'existe pas.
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
