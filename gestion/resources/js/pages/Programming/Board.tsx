import { Head, Link, router, usePage } from '@inertiajs/react';

import { MediaGrid } from '@/components/Media';
import WorkoutView from '@/components/WorkoutView';
import type { MediaItem, SharedProps, Workout } from '@/lib/types';
import { Icon } from '@/lib/ui';
import { addDays } from '@/lib/workout';

interface Slot {
    class_id: number;
    starts_at: string;
    workout_id: number | null;
}

interface Props {
    day: string;
    workouts: Workout[];
    classes: Slot[];
    media: MediaItem[];
}

// The whiteboard view: a day's sessions in large print, to copy on the board, print, or leave on
// a screen in the box...
export default function Board({ day, workouts: all, classes, media }: Props) {
    // A session no class follows any more (its classes all have their own) stays off the board...
    const workouts = classes.length ? all.filter((w) => classes.some((c) => c.workout_id === w.id)) : all;
    const timesOf = (w: Workout) => classes.filter((c) => c.workout_id === w.id).map((c) => c.starts_at);
    // A WOD shows its own photos, then those of the classes that follow it that day...
    const photosOf = (w: Workout) => [
        ...media.filter((m) => m.workout_id === w.id),
        ...media.filter((m) => m.class_id && classes.some((c) => c.class_id === m.class_id && c.workout_id === w.id)),
    ];
    const { box } = usePage<SharedProps>().props;
    const label = new Intl.DateTimeFormat('fr-FR', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        timeZone: 'UTC',
    }).format(new Date(day.slice(0, 10) + 'T12:00:00Z'));
    const go = (jour: string) => router.get('/programmation/tableau', { jour }, { preserveState: true });

    return (
        <div className="min-h-screen bg-bg p-6 text-ink print:bg-white print:p-0 print:text-black sm:p-10">
            <Head title={`Tableau · ${label}`} />
            <header className="mb-10 flex flex-wrap items-center justify-between gap-4 print:mb-6">
                <div className="flex items-center gap-4">
                    {box?.logo_url && <img src={box.logo_url} alt="" className="size-14 rounded-xl object-cover" />}
                    <div>
                        <div className="text-sm tracking-widest text-muted uppercase">{box?.name}</div>
                        <h1 className="h-display text-4xl capitalize sm:text-5xl">{label}</h1>
                    </div>
                </div>
                <div className="flex gap-2 print:hidden">
                    <button className="btn" onClick={() => go(addDays(day, -1))} aria-label="Jour précédent">
                        <Icon name="chevronLeft" className="size-5" />
                    </button>
                    <button className="btn" onClick={() => go(addDays(day, 1))} aria-label="Jour suivant">
                        <Icon name="chevronRight" className="size-5" />
                    </button>
                    <button className="btn" onClick={() => document.documentElement.requestFullscreen?.()}>
                        Plein écran
                    </button>
                    <button className="btn" onClick={() => window.print()}>
                        Imprimer
                    </button>
                    <Link href={`/programmation?semaine=${day.slice(0, 10)}`} className="btn btn-primary">
                        Retour
                    </Link>
                </div>
            </header>
            {workouts.length === 0 ? (
                <p className="text-2xl text-muted">Rien de programmé (ou seulement des brouillons) pour ce jour.</p>
            ) : (
                <div className={`grid gap-12 ${workouts.length > 1 ? 'lg:grid-cols-2' : ''}`}>
                    {workouts.map((w) => (
                        <section key={w.id}>
                            <div className="mb-2 flex flex-wrap items-baseline gap-x-3 text-xl font-semibold uppercase">
                                {w.class_type && <span className="text-volt-text">{w.class_type.name}</span>}
                                {timesOf(w).length > 0 && (
                                    <span className="text-muted normal-case">
                                        {w.class_id ? 'Cours de ' : ''}
                                        {timesOf(w).join(' · ')}
                                    </span>
                                )}
                            </div>
                            <WorkoutView workout={w} large coachNotes={false} />
                            {photosOf(w).length > 0 && (
                                <div className="mt-8 print:hidden">
                                    <MediaGrid media={photosOf(w)} />
                                </div>
                            )}
                        </section>
                    ))}
                </div>
            )}
        </div>
    );
}
