import { Link, router, usePage } from '@inertiajs/react';

import { MediaGrid, PhotoUploader, memberMediaActions } from '@/components/Media';
import MembershipCard from '@/components/MembershipCard';
import WorkoutView from '@/components/WorkoutView';
import MemberLayout from '@/layouts/MemberLayout';
import { useFeatures } from '@/lib/features';
import { longDay, time } from '@/lib/format';
import type {
    Booking,
    BookingRules,
    ClassSession,
    MediaItem,
    Membership,
    SharedProps,
    TaggablePerson,
    Workout,
} from '@/lib/types';
import { Badge, Card, Icon } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    session: ClassSession;
    booking: Booking | null;
    membership: Membership;
    workouts: Workout[];
    focus: string;
    attendees: string[];
    late_cancellation: boolean;
    rules: BookingRules;
    photos: { class: MediaItem[]; workout: MediaItem[]; can_add: boolean; taggable: TaggablePerson[] };
}

export default function MemberClass({
    session,
    booking,
    membership,
    workouts,
    focus,
    attendees,
    late_cancellation,
    rules,
    photos,
}: Props) {
    const me = usePage<SharedProps>().props.auth.user?.id;
    const has = useFeatures();
    const actions = memberMediaActions(me, photos.taggable);
    const left = session.capacity - (session.bookings_count ?? 0);
    const past = new Date(session.starts_at).getTime() < Date.now();
    const cancelled = !!session.cancelled_at;

    const cancel = () => {
        const warning =
            late_cancellation && booking?.status === 'booked'
                ? `\n\nAttention : moins de ${rules.cancellation_hours} h avant le cours, la séance sera décomptée.`
                : '';
        if (booking)
            ask({ message: 'Annuler ta réservation ?' + warning, confirm: 'Annuler la réservation' }).then(
                (ok) => ok && router.delete(`/espace/reservations/${booking.id}`, { preserveScroll: true }),
            );
    };

    return (
        <MemberLayout title={session.class_type?.name ?? 'Cours'}>
            <Link href="/espace" className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
                <Icon name="chevronLeft" className="size-4" /> Planning
            </Link>
            <div className="card mb-4 overflow-hidden">
                <div className="h-1.5" style={{ background: session.class_type?.color ?? 'var(--color-volt)' }} />
                <div className="p-4">
                    <div className="text-sm text-muted capitalize">{longDay(session.starts_at)}</div>
                    <h1 className="h-display text-4xl">
                        {time(session.starts_at)} · {session.title || session.class_type?.name}
                    </h1>
                    <div className="mt-1 text-sm text-muted">
                        {session.coach && <>Coach : {session.coach.first_name} · </>}
                        {cancelled ? (
                            <span className="text-danger">Cours annulé</span>
                        ) : left > 0 ? (
                            `${left} place(s) sur ${session.capacity}`
                        ) : (
                            'Complet'
                        )}
                    </div>
                    {session.class_type?.description && (
                        <p className="mt-2 text-sm text-muted">{session.class_type.description}</p>
                    )}
                    <div className="mt-4 flex flex-wrap items-center gap-2">
                        {booking?.status === 'booked' && <Badge tone="volt">Tu es inscrit(e)</Badge>}
                        {booking?.status === 'waitlist' && (
                            <Badge tone="warn">Liste d'attente n°{booking.waitlist_position}</Badge>
                        )}
                        {!past && !cancelled && booking && (
                            <button className="btn btn-sm btn-danger" onClick={cancel}>
                                Annuler ma réservation
                            </button>
                        )}
                        {!past && !cancelled && !booking && (
                            <button
                                className="btn btn-primary"
                                disabled={left <= 0 && !rules.waitlist_enabled}
                                onClick={() =>
                                    router.post(
                                        `/espace/cours/${session.id}/reservations`,
                                        {},
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                {left > 0 ? 'Réserver ma place' : "M'inscrire sur la liste d'attente"}
                            </button>
                        )}
                    </div>
                    {!past && !cancelled && !booking && late_cancellation && (
                        <p className="mt-3 text-xs text-warn">
                            Le cours commence dans moins de {rules.cancellation_hours} h : une fois réservé, une
                            annulation sera décomptée.
                        </p>
                    )}
                    {!past && !cancelled && !(late_cancellation && !booking) && (
                        <p className="mt-3 text-xs text-faint">
                            Annulation gratuite jusqu'à {rules.cancellation_hours} h avant le cours.
                        </p>
                    )}
                </div>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-5">
                <div className="md:col-span-3">
                    {has('programming') && (
                        <Card title="Séance">
                            {!membership.show_workout ? (
                                <p className="text-sm text-muted">
                                    Ta formule ne donne pas accès au WOD à l'avance : surprise à la box !
                                </p>
                            ) : workouts.length === 0 ? (
                                <>
                                    {focus && (
                                        <p className="mb-2">
                                            <span className="label">Thème</span>
                                            <span className="h-display block text-xl">{focus}</span>
                                        </p>
                                    )}
                                    <p className="text-sm text-muted">Le détail du WOD n'est pas encore dévoilé.</p>
                                </>
                            ) : (
                                <div className="space-y-6">
                                    {workouts.map((w) => (
                                        <div key={w.id}>
                                            <WorkoutView workout={w} coachNotes={false} />
                                            <div className="mt-3">
                                                <MediaGrid
                                                    media={photos.workout.filter((m) => m.workout_id === w.id)}
                                                    actions={actions}
                                                />
                                            </div>
                                            {w.score_type &&
                                                past &&
                                                booking?.status === 'booked' &&
                                                has('performances') && (
                                                    <Link
                                                        href={`/espace/wods/${w.id}`}
                                                        className="btn btn-primary mt-3"
                                                    >
                                                        <Icon name="trophy" className="size-4" /> Mon score et le
                                                        classement
                                                    </Link>
                                                )}
                                        </div>
                                    ))}
                                </div>
                            )}
                        </Card>
                    )}
                </div>
                <div className="md:col-span-2">
                    <Card title={`Inscrits (${session.bookings_count ?? 0})`}>
                        {!membership.show_attendees ? (
                            <p className="text-sm text-muted">
                                La liste des inscrits n'est pas visible avec ta formule.
                            </p>
                        ) : attendees.length === 0 ? (
                            <p className="text-sm text-muted">Sois le premier !</p>
                        ) : (
                            <ul className="flex flex-wrap gap-1.5">
                                {attendees.map((name, i) => (
                                    <li key={i} className="rounded-full bg-surface-2 px-3 py-1 text-sm">
                                        {name}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </div>
            </div>
            {(photos.class.length > 0 || photos.can_add) && (
                <Card title={`Photos du cours (${photos.class.length})`} className="mt-4">
                    <div className="space-y-3">
                        {photos.can_add && (
                            <PhotoUploader
                                url={`/espace/cours/${session.id}/photos`}
                                label="Ajouter mes photos"
                                hint="Tu as participé à ce cours : partage tes photos avec la box (10 maximum)."
                            />
                        )}
                        <MediaGrid
                            media={photos.class}
                            actions={actions}
                            empty={<p className="text-sm text-muted">Pas encore de photo de ce cours.</p>}
                        />
                    </div>
                </Card>
            )}
            <div className="mt-4">
                <MembershipCard membership={membership} />
            </div>
        </MemberLayout>
    );
}
