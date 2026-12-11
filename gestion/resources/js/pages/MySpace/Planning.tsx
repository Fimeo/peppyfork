import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import MembershipCard from '@/components/MembershipCard';
import MemberLayout from '@/layouts/MemberLayout';
import { longDay, time } from '@/lib/format';
import type { Booking, BookingRules, ClassSession, Membership } from '@/lib/types';
import { Badge, Empty, Icon } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    week: string;
    classes: ClassSession[];
    bookings: Booking[];
    membership: Membership;
    rules: BookingRules;
    publication: { visible_until: string; next: string | null };
    focus: Record<number, string>;
}

function addDays(iso: string, n: number) {
    const d = new Date(iso.slice(0, 10) + 'T12:00:00Z');
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

const localDay = (iso: string) => new Intl.DateTimeFormat('fr-CA', { timeZone: 'Europe/Paris' }).format(new Date(iso));

export default function MemberPlanning({ week, classes, bookings, membership, rules, publication, focus }: Props) {
    const days = Array.from({ length: 7 }, (_, i) => addDays(week, i));
    const today = localDay(new Date().toISOString());
    const [selected, setSelected] = useState(days.includes(today) ? today : days[0]);
    const go = (semaine: string) => router.get('/espace', { semaine }, { preserveScroll: true });
    // The last day members may see, the planning beyond it being not yet published...
    const lastDay = localDay(new Date(new Date(publication.visible_until).getTime() - 1).toISOString());
    const unpublished = selected > lastDay;
    const nextWeekShown = addDays(week, 7) <= lastDay;
    const list = classes.filter((c) => localDay(c.starts_at) === selected);
    const mine = (c: ClassSession) => bookings.find((b) => b.class_id === c.id);
    const offer = membership.subscription?.offer;
    // The server has the last word; this only spares a refused tap...
    const blocked =
        offer?.max_future_bookings && membership.upcoming >= offer.max_future_bookings
            ? `${offer.max_future_bookings} réservation(s) à venir max`
            : offer?.max_sessions &&
                offer.quota_period === 'week' &&
                days.includes(today) &&
                membership.used >= offer.max_sessions
              ? 'Quota de la semaine atteint'
              : null;

    return (
        <MemberLayout title="Planning">
            <h1 className="h-display mb-4 text-4xl">Réserver un cours</h1>
            <MembershipCard membership={membership} />

            <div className="mt-5 mb-3 flex items-center justify-between">
                <button className="btn btn-sm" onClick={() => go(addDays(week, -7))} aria-label="Semaine précédente">
                    <Icon name="chevronLeft" className="size-4" />
                </button>
                <span className="text-center text-sm text-muted">
                    Planning publié jusqu'au {longDay(lastDay + 'T12:00:00Z')}
                    <br />
                    Réservations ouvertes {rules.booking_window_days} jours à l'avance
                </span>
                <button
                    className="btn btn-sm"
                    onClick={() => go(addDays(week, 7))}
                    disabled={!nextWeekShown}
                    aria-label="Semaine suivante"
                >
                    <Icon name="chevronRight" className="size-4" />
                </button>
            </div>
            <div className="mb-4 grid grid-cols-7 gap-1.5">
                {days.map((d) => {
                    const date = new Date(d + 'T12:00:00Z');
                    const booked = classes.some((c) => localDay(c.starts_at) === d && mine(c));
                    return (
                        <button
                            key={d}
                            onClick={() => setSelected(d)}
                            className={`relative rounded-xl py-2 text-center ${selected === d ? 'bg-volt text-black' : 'bg-surface-2 text-muted'} ${d < today || d > lastDay ? 'opacity-50' : ''}`}
                        >
                            <div className="text-[10px] font-semibold uppercase">
                                {new Intl.DateTimeFormat('fr-FR', { weekday: 'short', timeZone: 'UTC' })
                                    .format(date)
                                    .replace('.', '')}
                            </div>
                            <div className="h-display text-xl">{date.getUTCDate()}</div>
                            {booked && (
                                <span
                                    className={`absolute top-1 right-1 size-1.5 rounded-full ${selected === d ? 'bg-black' : 'bg-volt'}`}
                                />
                            )}
                        </button>
                    );
                })}
            </div>

            {blocked && (
                <p className="mb-3 rounded-xl bg-warn/10 px-3 py-2 text-sm text-warn">
                    {blocked} : annule une réservation ou attends d'avoir fait ta séance.
                </p>
            )}
            {unpublished ? (
                <Empty>
                    Le planning de ce jour n'est pas encore publié.
                    {publication.next && (
                        <>
                            {' '}
                            La semaine suivante paraît {longDay(publication.next)} à {time(publication.next)}.
                        </>
                    )}
                </Empty>
            ) : list.length === 0 ? (
                <Empty>Pas de cours ce jour-là.</Empty>
            ) : (
                <ul className="space-y-2">
                    {list.map((c) => {
                        const b = mine(c);
                        const left = c.capacity - (c.bookings_count ?? 0);
                        const past = new Date(c.starts_at).getTime() < Date.now();
                        const cancelled = !!c.cancelled_at;
                        return (
                            <li
                                key={c.id}
                                className={`card flex items-center gap-3 p-3 ${b?.status === 'booked' ? 'border-volt-text/70' : ''} ${past || cancelled ? 'opacity-50' : ''}`}
                            >
                                <Link href={`/espace/cours/${c.id}`} className="flex min-w-0 flex-1 items-center gap-3">
                                    <span className="h-display w-16 text-2xl">{time(c.starts_at)}</span>
                                    <span
                                        className="w-1 self-stretch rounded-full"
                                        style={{ background: c.class_type?.color ?? 'var(--color-volt)' }}
                                    />
                                    <span className="min-w-0">
                                        <span className="block truncate font-semibold">
                                            {c.title || c.class_type?.name}
                                        </span>
                                        <span className="block truncate text-xs text-muted">
                                            {c.coach ? `${c.coach.first_name} · ` : ''}
                                            {cancelled ? 'Annulé' : left > 0 ? `${left} place(s)` : 'Complet'}
                                        </span>
                                        {focus[c.id] && (
                                            <span className="block truncate text-xs text-volt-text">{focus[c.id]}</span>
                                        )}
                                    </span>
                                </Link>
                                {b?.status === 'booked' && <Badge tone="volt">Réservé</Badge>}
                                {b?.status === 'waitlist' && <Badge tone="warn">Attente n°{b.waitlist_position}</Badge>}
                                {!b && !past && !cancelled && (
                                    <button
                                        className={`btn btn-sm ${left > 0 ? 'btn-primary' : ''}`}
                                        disabled={!!blocked || (left <= 0 && !rules.waitlist_enabled)}
                                        onClick={async () => {
                                            const late =
                                                new Date(c.starts_at).getTime() - Date.now() <
                                                rules.cancellation_hours * 3600_000;
                                            if (
                                                late &&
                                                !(await ask({
                                                    message: `Le cours commence dans moins de ${rules.cancellation_hours} h : une fois réservé, une annulation sera décomptée.`,
                                                    confirm: 'Réserver',
                                                }))
                                            )
                                                return;
                                            router.post(
                                                `/espace/cours/${c.id}/reservations`,
                                                {},
                                                { preserveScroll: true },
                                            );
                                        }}
                                    >
                                        {left > 0 ? 'Réserver' : "Liste d'attente"}
                                    </button>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}
        </MemberLayout>
    );
}
