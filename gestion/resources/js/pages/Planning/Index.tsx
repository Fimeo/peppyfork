import { Link, router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import ClassForm from '@/components/ClassForm';
import AppLayout from '@/layouts/AppLayout';
import { fullName, time, todayISO } from '@/lib/format';
import type { ClassSession, ClassType, SharedProps, User } from '@/lib/types';
import { Icon, Modal, PageHeader } from '@/lib/ui';

interface Props {
    week: string;
    classes: ClassSession[];
    waitlists: Record<string, number>;
    types: ClassType[];
    coaches: User[];
}

const dayNames = ['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'];

function addDays(iso: string, n: number) {
    const d = new Date(iso + 'T12:00:00Z');
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

const dayOf = (iso: string) => new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Paris' }).format(new Date(iso));

export default function PlanningIndex({ week, classes, waitlists, types, coaches }: Props) {
    const { auth, box } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
    const days = useMemo(() => Array.from({ length: 7 }, (_, i) => addDays(week, i)), [week]);
    const today = todayISO();
    const [selected, setSelected] = useState(days.includes(today) ? today : days[0]);
    const [creating, setCreating] = useState<string | null>(null);
    const [coachFilter, setCoachFilter] = useState<number | null>(null);

    const byDay = useMemo(() => {
        const map: Record<string, ClassSession[]> = {};
        for (const c of classes) {
            if (coachFilter && c.coach_id !== coachFilter && c.assistant_id !== coachFilter) continue;
            (map[dayOf(c.starts_at)] ??= []).push(c);
        }
        return map;
    }, [classes, coachFilter]);

    const go = (semaine: string) => router.get('/planning', { semaine }, { preserveState: false });
    const label = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long' });
    const range = `${label.format(new Date(week + 'T12:00:00Z'))} – ${label.format(new Date(addDays(week, 6) + 'T12:00:00Z'))}`;

    const card = (c: ClassSession) => {
        const count = c.bookings_count ?? 0;
        const wait = waitlists[String(c.id)] ?? 0;
        const full = count >= c.capacity;
        return (
            <Link
                key={c.id}
                href={`/cours/${c.id}`}
                className={`block rounded-xl border border-line bg-surface-2 p-2.5 transition hover:border-volt-text/60 ${c.cancelled_at ? 'opacity-40 line-through' : ''}`}
                style={{ borderLeft: `3px solid ${c.class_type?.color ?? '#888'}` }}
            >
                <div className="flex items-baseline justify-between gap-1">
                    <span className="h-display text-lg">{time(c.starts_at)}</span>
                    <span className={`text-xs font-semibold ${full ? 'text-volt-text' : 'text-muted'}`}>
                        {count}/{c.capacity}
                        {wait > 0 && <span className="text-info"> +{wait}</span>}
                    </span>
                </div>
                <div className="truncate text-sm font-semibold">{c.title || c.class_type?.name}</div>
                <div className="truncate text-xs text-muted">{c.coach ? fullName(c.coach) : 'Sans coach'}</div>
            </Link>
        );
    };

    return (
        <AppLayout title="Planning">
            <PageHeader
                title="Planning"
                subtitle={range}
                actions={
                    <>
                        <select
                            className="field w-auto"
                            value={coachFilter ?? ''}
                            onChange={(e) => setCoachFilter(e.target.value ? Number(e.target.value) : null)}
                        >
                            <option value="">Tous les coachs</option>
                            {coaches.map((c) => (
                                <option key={c.id} value={c.id}>
                                    {c.first_name}
                                </option>
                            ))}
                        </select>
                        <div className="flex">
                            <button
                                className="btn rounded-r-none"
                                onClick={() => go(addDays(week, -7))}
                                aria-label="Semaine précédente"
                            >
                                <Icon name="chevronLeft" className="size-4" />
                            </button>
                            <button className="btn rounded-none border-x-0" onClick={() => go(today)}>
                                Aujourd'hui
                            </button>
                            <button
                                className="btn rounded-l-none"
                                onClick={() => go(addDays(week, 7))}
                                aria-label="Semaine suivante"
                            >
                                <Icon name="chevronRight" className="size-4" />
                            </button>
                        </div>
                        {box?.checkin && (
                            <Link
                                href="/checkin/affiche"
                                className="btn"
                                title="QR code de pointage à afficher à l'entrée"
                            >
                                <Icon name="qr" className="size-4" /> QR pointage
                            </Link>
                        )}
                        {isAdmin && (
                            <>
                                <Link href="/planning/modeles" className="btn">
                                    Planning type
                                </Link>
                                <button className="btn btn-primary" onClick={() => setCreating(selected)}>
                                    <Icon name="plus" className="size-4" /> Cours
                                </button>
                            </>
                        )}
                    </>
                }
            />

            {/* Phones: one day at a time */}
            <div className="lg:hidden">
                <div className="mb-4 grid grid-cols-7 gap-1">
                    {days.map((d, i) => (
                        <button
                            key={d}
                            onClick={() => setSelected(d)}
                            className={`rounded-xl py-2 text-center ${d === selected ? 'bg-volt text-volt-ink' : 'bg-surface text-muted'} ${d === today && d !== selected ? 'ring-1 ring-volt-text/50' : ''}`}
                        >
                            <div className="text-[10px] font-semibold uppercase">{dayNames[i]}</div>
                            <div className="h-display text-xl">{Number(d.slice(8))}</div>
                        </button>
                    ))}
                </div>
                <div className="space-y-2">
                    {(byDay[selected] ?? []).map(card)}
                    {!(byDay[selected] ?? []).length && (
                        <div className="card p-8 text-center text-sm text-muted">Aucun cours ce jour-là.</div>
                    )}
                </div>
            </div>

            {/* Tablets and desktops: the whole week */}
            <div className="hidden gap-2 lg:grid lg:grid-cols-7">
                {days.map((d, i) => (
                    <div key={d} className="min-w-0">
                        <div
                            className={`mb-2 flex items-baseline justify-between rounded-lg px-2 py-1 ${d === today ? 'bg-volt/10 text-volt-text' : 'text-muted'}`}
                        >
                            <span className="text-xs font-semibold uppercase">{dayNames[i]}</span>
                            <span className="h-display text-xl">{Number(d.slice(8))}</span>
                        </div>
                        <div className="space-y-2">
                            {(byDay[d] ?? []).map(card)}
                            {isAdmin && (
                                <button
                                    onClick={() => setCreating(d)}
                                    className="w-full rounded-xl border border-dashed border-line py-2 text-xs text-faint hover:border-volt-text/50 hover:text-volt-text"
                                >
                                    + Ajouter
                                </button>
                            )}
                        </div>
                    </div>
                ))}
            </div>

            <Modal open={creating !== null} onClose={() => setCreating(null)} title="Nouveau cours">
                {creating !== null && (
                    <ClassForm types={types} coaches={coaches} day={creating} onDone={() => setCreating(null)} />
                )}
            </Modal>
        </AppLayout>
    );
}
