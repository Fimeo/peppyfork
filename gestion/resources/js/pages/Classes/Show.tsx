import { Link, router, useForm, usePage, usePoll } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import ClassForm from '@/components/ClassForm';
import { NoteAlerts } from '@/components/FollowUp';
import { MediaGrid } from '@/components/Media';
import MediaManager from '@/components/MediaManager';
import { useFeatures } from '@/lib/features';
import MemberPicker, { type MemberOption } from '@/components/MemberPicker';
import WorkoutView from '@/components/WorkoutView';
import AppLayout from '@/layouts/AppLayout';
import { euros, fullName, longDay, methodLabel, time } from '@/lib/format';
import type {
    Booking,
    ClassSession,
    ClassType,
    MediaItem,
    MemberNote,
    NoShow,
    SharedProps,
    TaggablePerson,
    User,
    Workout,
} from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal } from '@/lib/ui';

interface Props {
    session: ClassSession;
    bookings: Booking[];
    workouts: Workout[];
    types: ClassType[];
    coaches: User[];
    prices: { dropin: number; trial: number };
    lateCancel: boolean;
    media: MediaItem[];
    workoutMedia: MediaItem[];
    taggable: TaggablePerson[];
    alerts: Record<string, MemberNote[]>;
    noShows: NoShow[];
}

const TZ = 'Europe/Paris';

function payload(s: ClassSession, capacity: number) {
    const d = new Date(s.starts_at);
    return {
        class_type_id: s.class_type_id,
        date: new Intl.DateTimeFormat('en-CA', { timeZone: TZ }).format(d),
        start_time: new Intl.DateTimeFormat('fr-FR', { timeZone: TZ, hour: '2-digit', minute: '2-digit' }).format(d),
        duration_min: Math.round((new Date(s.ends_at).getTime() - d.getTime()) / 60000),
        capacity,
        coach_id: s.coach_id,
        assistant_id: s.assistant_id,
        title: s.title,
        notes: s.notes,
    };
}

const checkinLabel: Record<string, string> = { qr: 'QR code', geo: 'Géolocalisation', desk: 'Accueil' };

function CheckinBadge({ booking }: { booking: Booking }) {
    if (!booking.checked_in_at) return null;
    const how = checkinLabel[booking.checkin_method ?? ''] ?? '';
    return (
        <span title={`Présence validée à ${time(booking.checked_in_at)}${how ? ` · ${how}` : ''}`}>
            <Badge tone="ok">
                <Icon
                    name={booking.checkin_method === 'qr' ? 'qr' : booking.checkin_method === 'geo' ? 'pin' : 'check'}
                    className="mr-1 size-3"
                />
                {time(booking.checked_in_at)}
                {booking.checkin_method !== 'desk' && ' · pointé'}
            </Badge>
        </span>
    );
}

function personName(b: Booking) {
    return b.user ? fullName(b.user) : b.guest_name;
}

export default function ClassShow({
    session,
    bookings,
    workouts,
    types,
    coaches,
    prices,
    lateCancel,
    media,
    workoutMedia,
    taggable,
    alerts,
    noShows,
}: Props) {
    const sessionDay = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Paris' }).format(
        new Date(session.starts_at),
    );
    const { auth } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
    const has = useFeatures();
    const [editing, setEditing] = useState(false);
    const [guest, setGuest] = useState<'dropin' | 'trial' | null>(null);
    const [cancelling, setCancelling] = useState(false);
    const [removing, setRemoving] = useState<Booking | null>(null);
    const [force, setForce] = useState(false);

    const booked = bookings.filter((b) => b.status === 'booked');
    const waitlist = bookings.filter((b) => b.status === 'waitlist');
    const gone = bookings.filter((b) => b.status === 'cancelled' || b.status === 'late_cancel');
    const past = new Date(session.starts_at) < new Date();
    const cancelled = !!session.cancelled_at;
    const checkedIn = booked.filter((b) => b.checked_in_at && b.checkin_method !== 'desk').length;
    const startsIn = new Date(session.starts_at).getTime() - Date.now();
    const live = !cancelled && startsIn < 3600_000 && new Date(session.ends_at).getTime() > Date.now();
    const { start, stop } = usePoll(30_000, { only: ['bookings'] }, { autoStart: false });
    useEffect(() => {
        if (live) start();
        else stop();
        return stop;
    }, [live, start, stop]);

    const setCapacity = (n: number) =>
        router.put(`/cours/${session.id}`, payload(session, Math.max(1, n)), { preserveScroll: true });
    const book = (userId: number) =>
        router.post(`/cours/${session.id}/inscriptions`, { user_id: userId, force }, { preserveScroll: true });
    const mark = (b: Booking, attendance: 'present' | 'absent' | null) =>
        router.patch(`/inscriptions/${b.id}`, { attendance }, { preserveScroll: true });
    const markAll = () => booked.filter((b) => !b.attendance).forEach((b) => mark(b, 'present'));

    return (
        <AppLayout title={session.class_type?.name ?? 'Cours'}>
            <Link
                href={`/planning?semaine=${new Intl.DateTimeFormat('en-CA', { timeZone: TZ }).format(new Date(session.starts_at))}`}
                className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink"
            >
                <Icon name="chevronLeft" className="size-4" /> Planning
            </Link>

            <div className="card mb-5 overflow-hidden">
                <div className="h-1.5" style={{ background: session.class_type?.color }} />
                <div className="flex flex-wrap items-start justify-between gap-4 p-4 sm:p-5">
                    <div>
                        <div className="text-sm text-muted capitalize">{longDay(session.starts_at)}</div>
                        <h1 className="h-display mt-1 text-4xl sm:text-5xl">
                            {time(session.starts_at)} · {session.title || session.class_type?.name}
                        </h1>
                        <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted">
                            <span>Coach : {session.coach ? fullName(session.coach) : '—'}</span>
                            {session.assistant && <span>· Assistant : {fullName(session.assistant)}</span>}
                            {cancelled && (
                                <Badge tone="danger">
                                    Annulé {session.cancel_reason && `— ${session.cancel_reason}`}
                                </Badge>
                            )}
                            {past && !cancelled && <Badge>Terminé</Badge>}
                            {session.template_id ? <Badge tone="info">Créneau hebdo</Badge> : <Badge>Ponctuel</Badge>}
                            {session.template_id && session.customized && <Badge tone="warn">Modifiée à la main</Badge>}
                        </div>
                        {session.template_id && !cancelled && (
                            <p className="mt-1 text-xs text-faint">
                                {session.customized
                                    ? "Cette séance a été modifiée à la main : les changements du planning type ne s'y appliquent plus. "
                                    : 'Jauge, horaire ou coach modifiés ici ne changent que cette séance (elle ne suivra plus le planning type). '}
                                Pour toutes les semaines :{' '}
                                <Link href="/planning/modeles" className="text-volt-text">
                                    Planning type
                                </Link>
                                .
                            </p>
                        )}
                        {session.notes && (
                            <p className="mt-2 text-sm whitespace-pre-line text-muted">{session.notes}</p>
                        )}
                    </div>
                    <div className="flex flex-col items-end gap-3">
                        <div className="flex items-center gap-2">
                            <span className="label mb-0">Jauge</span>
                            <button
                                className="btn btn-sm"
                                onClick={() => setCapacity(session.capacity - 1)}
                                disabled={cancelled}
                                aria-label="Retirer une place"
                            >
                                −
                            </button>
                            <span className="h-display w-16 text-center text-3xl">
                                <span className={booked.length >= session.capacity ? 'text-volt-text' : ''}>
                                    {booked.length}
                                </span>
                                /{session.capacity}
                            </span>
                            <button
                                className="btn btn-sm"
                                onClick={() => setCapacity(session.capacity + 1)}
                                disabled={cancelled}
                                aria-label="Ajouter une place"
                            >
                                +
                            </button>
                        </div>
                        <div className="flex flex-wrap justify-end gap-2">
                            <button className="btn btn-sm" onClick={() => setEditing(true)}>
                                <Icon name="edit" className="size-4" /> Modifier
                            </button>
                            {isAdmin && !cancelled && (
                                <button className="btn btn-sm btn-danger" onClick={() => setCancelling(true)}>
                                    Annuler le cours
                                </button>
                            )}
                        </div>
                    </div>
                </div>
            </div>

            <div className="grid grid-cols-1 gap-5 lg:grid-cols-3">
                <div className="space-y-5 lg:col-span-2">
                    {!cancelled && (
                        <Card title="Inscrire quelqu'un">
                            <MemberPicker onPick={(m) => book(m.id)} />
                            <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
                                <label className="flex items-center gap-2 text-sm text-muted">
                                    <input
                                        type="checkbox"
                                        checked={force}
                                        onChange={(e) => setForce(e.target.checked)}
                                        className="accent-volt-text"
                                    />
                                    Forcer (ignore jauge, abonnement et quota)
                                </label>
                                <div className="flex gap-2">
                                    <button className="btn btn-sm" onClick={() => setGuest('dropin')}>
                                        + Drop-in
                                    </button>
                                    <button className="btn btn-sm" onClick={() => setGuest('trial')}>
                                        + Séance d'essai
                                    </button>
                                </div>
                            </div>
                        </Card>
                    )}

                    <Card
                        title={
                            <span>
                                Inscrits ({booked.length})
                                {checkedIn > 0 && (
                                    <span className="ml-2 text-xs font-normal text-ok">{checkedIn} pointé(s)</span>
                                )}
                            </span>
                        }
                        padded={false}
                        actions={
                            booked.some((b) => !b.attendance) &&
                            new Date(session.starts_at).getTime() - Date.now() < 3600_000 ? (
                                <button className="btn btn-sm" onClick={markAll}>
                                    <Icon name="check" className="size-4" /> Tous présents
                                </button>
                            ) : undefined
                        }
                    >
                        {booked.length === 0 ? (
                            <Empty>Personne pour l'instant.</Empty>
                        ) : (
                            <ul className="divide-y divide-line">
                                {booked.map((b) => (
                                    <li key={b.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                                        <div className="min-w-0 flex-1">
                                            <div className="flex flex-wrap items-center gap-2">
                                                {b.user ? (
                                                    <Link
                                                        href={`/adherents/${b.user_id}`}
                                                        className="font-semibold hover:text-volt-text"
                                                    >
                                                        {personName(b)}
                                                    </Link>
                                                ) : (
                                                    <span className="font-semibold">{personName(b)}</span>
                                                )}
                                                {b.kind === 'dropin' && <Badge tone="info">Drop-in</Badge>}
                                                {b.kind === 'trial' && <Badge tone="volt">Essai</Badge>}
                                                {b.forced && <Badge tone="warn">Forcé</Badge>}
                                                <CheckinBadge booking={b} />
                                                {noShows
                                                    .filter((n) => n.booking_id === b.id)
                                                    .map((n) => (
                                                        <Link
                                                            key={n.id}
                                                            href={`/adherents/${b.user_id}`}
                                                            title="Voir et lever la pénalité sur sa fiche"
                                                        >
                                                            <Badge tone={n.waived_at ? 'muted' : 'danger'}>
                                                                {n.waived_at ? 'Pénalité levée' : 'Absence pénalisée'}
                                                            </Badge>
                                                        </Link>
                                                    ))}
                                            </div>
                                            {b.user_id && <NoteAlerts notes={alerts[b.user_id]} />}
                                            <div className="text-xs text-muted">
                                                {b.kind === 'member' ? (
                                                    (b.subscription?.offer?.name ?? 'Sans formule')
                                                ) : (b.user?.phone ?? b.guest_phone) ? (
                                                    <a
                                                        href={`tel:${(b.user?.phone ?? b.guest_phone).replace(/\s/g, '')}`}
                                                        className="hover:text-volt-text"
                                                    >
                                                        {b.user?.phone ?? b.guest_phone}
                                                    </a>
                                                ) : (
                                                    b.guest_email || 'Invité'
                                                )}
                                                {b.kind !== 'member' &&
                                                    b.price_cents > 0 &&
                                                    ` · ${euros(b.price_cents)}`}
                                            </div>
                                        </div>
                                        {b.kind !== 'member' && b.price_cents > 0 && (
                                            <button
                                                className={`btn btn-sm ${b.paid ? 'text-ok' : 'text-warn'}`}
                                                onClick={() =>
                                                    router.patch(
                                                        `/inscriptions/${b.id}`,
                                                        { paid: !b.paid },
                                                        { preserveScroll: true },
                                                    )
                                                }
                                            >
                                                {b.paid ? 'Payé' : 'À encaisser'}
                                            </button>
                                        )}
                                        <div className="flex overflow-hidden rounded-lg border border-line">
                                            <button
                                                onClick={() => mark(b, b.attendance === 'present' ? null : 'present')}
                                                className={`px-2.5 py-1.5 text-xs font-semibold ${b.attendance === 'present' ? 'bg-ok text-volt-ink' : 'text-muted hover:bg-surface-3'}`}
                                            >
                                                Présent
                                            </button>
                                            <button
                                                onClick={() => mark(b, b.attendance === 'absent' ? null : 'absent')}
                                                className={`border-l border-line px-2.5 py-1.5 text-xs font-semibold ${b.attendance === 'absent' ? 'bg-danger text-volt-ink' : 'text-muted hover:bg-surface-3'}`}
                                            >
                                                Absent
                                            </button>
                                        </div>
                                        <button
                                            className="btn btn-sm"
                                            onClick={() => setRemoving(b)}
                                            aria-label="Désinscrire"
                                        >
                                            <Icon name="x" className="size-4" />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>

                    {waitlist.length > 0 && (
                        <Card title={`Liste d'attente (${waitlist.length})`} padded={false}>
                            <ul className="divide-y divide-line">
                                {waitlist.map((b) => (
                                    <li key={b.id} className="flex items-center gap-3 px-4 py-3">
                                        <span className="h-display w-6 text-xl text-info">{b.waitlist_position}</span>
                                        <span className="flex-1 font-semibold">{personName(b)}</span>
                                        <button
                                            className="btn btn-sm"
                                            onClick={() =>
                                                b.user_id &&
                                                router.post(
                                                    `/cours/${session.id}/inscriptions`,
                                                    { user_id: b.user_id, force: true },
                                                    { preserveScroll: true },
                                                )
                                            }
                                            title="Passe devant la jauge"
                                        >
                                            Faire entrer
                                        </button>
                                        <button
                                            className="btn btn-sm"
                                            onClick={() => setRemoving(b)}
                                            aria-label="Retirer"
                                        >
                                            <Icon name="x" className="size-4" />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}

                    {gone.length > 0 && (
                        <details className="card">
                            <summary className="cursor-pointer px-4 py-3 text-sm text-muted">
                                Désinscrits ({gone.length})
                            </summary>
                            <ul className="divide-y divide-line border-t border-line text-sm">
                                {gone.map((b) => (
                                    <li key={b.id} className="flex justify-between px-4 py-2.5">
                                        <span>{personName(b)}</span>
                                        <Badge tone={b.status === 'late_cancel' ? 'danger' : 'muted'}>
                                            {b.status === 'late_cancel' ? 'Annulation tardive' : 'Annulé'}
                                        </Badge>
                                    </li>
                                ))}
                            </ul>
                        </details>
                    )}
                </div>

                {has('programming') && (
                    <Card
                        title={workouts[0]?.class_id ? 'Séance de ce cours' : 'WOD du jour'}
                        actions={
                            <div className="flex gap-3">
                                <Link
                                    href={`/programmation/jours/${sessionDay}?${workouts[0]?.class_id ? `cours=${session.id}` : `type=${session.class_type_id}`}`}
                                    className="text-xs font-semibold text-volt-text"
                                >
                                    Programmer →
                                </Link>
                                <Link
                                    href={`/programmation/tableau?jour=${sessionDay}`}
                                    className="text-xs font-semibold text-volt-text"
                                >
                                    Tableau →
                                </Link>
                            </div>
                        }
                    >
                        {workouts.length === 0 ? (
                            <p className="text-sm text-muted">Pas de séance programmée pour ce cours.</p>
                        ) : (
                            workouts.map((w) => (
                                <div key={w.id} className="space-y-3">
                                    <WorkoutView workout={w} />
                                    <MediaGrid media={workoutMedia.filter((m) => m.workout_id === w.id)} staff />
                                </div>
                            ))
                        )}
                    </Card>
                )}
            </div>

            {has('gallery') && (
                <Card title={`Photos du cours (${media.length})`} className="mt-5">
                    <MediaManager owner={{ class_id: session.id }} media={media} people={taggable} />
                </Card>
            )}

            <Modal open={editing} onClose={() => setEditing(false)} title="Modifier le cours">
                <ClassForm session={session} types={types} coaches={coaches} onDone={() => setEditing(false)} />
            </Modal>
            <Modal
                open={guest !== null}
                onClose={() => setGuest(null)}
                title={guest === 'trial' ? "Séance d'essai" : 'Drop-in'}
            >
                {guest && (
                    <GuestForm
                        sessionId={session.id}
                        kind={guest}
                        price={prices[guest]}
                        onDone={() => setGuest(null)}
                    />
                )}
            </Modal>
            <Modal open={cancelling} onClose={() => setCancelling(false)} title="Annuler le cours">
                <CancelClassForm
                    sessionId={session.id}
                    count={booked.length + waitlist.length}
                    onDone={() => setCancelling(false)}
                />
            </Modal>
            <Modal open={removing !== null} onClose={() => setRemoving(null)} title="Désinscrire">
                {removing && <RemoveBooking booking={removing} late={lateCancel} onDone={() => setRemoving(null)} />}
            </Modal>
        </AppLayout>
    );
}

function GuestForm({
    sessionId,
    kind,
    price,
    onDone,
}: {
    sessionId: number;
    kind: 'dropin' | 'trial';
    price: number;
    onDone: () => void;
}) {
    const [existing, setExisting] = useState<MemberOption | null>(null);
    const [mode, setMode] = useState<'existing' | 'new'>('new');
    const form = useForm({
        kind,
        user_id: null as number | null,
        first_name: '',
        last_name: '',
        email: '',
        phone: '',
        send_welcome: true,
        price_cents: price,
        paid: false,
        method: 'card',
        force: false,
    });
    const pick = (m: MemberOption) => {
        setExisting(m);
        form.setData((d) => ({ ...d, user_id: m.id, phone: m.phone ?? '' }));
    };
    const switchMode = (m: 'existing' | 'new') => {
        setMode(m);
        setExisting(null);
        form.setData((d) => ({ ...d, user_id: null, phone: '' }));
    };
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/cours/${sessionId}/invites`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <p className="col-span-2 text-sm text-muted">
                Un compte avec un numéro de téléphone est nécessaire pour pouvoir joindre la personne.
            </p>
            <div className="col-span-2 flex rounded-xl bg-surface-2 p-1 text-sm">
                {(
                    [
                        ['new', 'Nouvelle personne'],
                        ['existing', 'A déjà un compte'],
                    ] as const
                ).map(([m, label]) => (
                    <button
                        key={m}
                        type="button"
                        onClick={() => switchMode(m)}
                        className={`flex-1 rounded-lg px-3 py-2 font-semibold ${mode === m ? 'bg-volt text-black' : 'text-muted'}`}
                    >
                        {label}
                    </button>
                ))}
            </div>
            {mode === 'existing' ? (
                <div className="col-span-2">
                    {existing ? (
                        <div className="flex items-center justify-between rounded-xl bg-surface-2 px-3 py-2">
                            <span>
                                <span className="font-semibold">
                                    {existing.first_name} {existing.last_name}
                                </span>
                                <span className="block text-xs text-muted">{existing.email}</span>
                            </span>
                            <button type="button" className="btn btn-sm" onClick={() => switchMode('existing')}>
                                Changer
                            </button>
                        </div>
                    ) : (
                        <MemberPicker onPick={pick} placeholder="Rechercher le compte…" autoFocus />
                    )}
                    {form.errors.user_id && <p className="mt-1 text-xs text-danger">{form.errors.user_id}</p>}
                </div>
            ) : (
                <>
                    <Field label="Prénom" error={form.errors.first_name}>
                        <input
                            className="field"
                            value={form.data.first_name}
                            onChange={(e) => form.setData('first_name', e.target.value)}
                            required
                            autoFocus
                        />
                    </Field>
                    <Field label="Nom" error={form.errors.last_name}>
                        <input
                            className="field"
                            value={form.data.last_name}
                            onChange={(e) => form.setData('last_name', e.target.value)}
                            required
                        />
                    </Field>
                    <Field label="E-mail" error={form.errors.email} className="col-span-2 sm:col-span-1">
                        <input
                            type="email"
                            className="field"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            required
                        />
                    </Field>
                </>
            )}
            <Field
                label="Téléphone"
                error={form.errors.phone}
                className={mode === 'new' ? 'col-span-2 sm:col-span-1' : 'col-span-2'}
            >
                <input
                    type="tel"
                    className="field"
                    value={form.data.phone}
                    onChange={(e) => form.setData('phone', e.target.value)}
                    required
                    placeholder="06 12 34 56 78"
                />
            </Field>
            <Field label="Prix (€)" error={form.errors.price_cents}>
                <input
                    type="number"
                    step="0.5"
                    min="0"
                    className="field"
                    value={form.data.price_cents / 100}
                    onChange={(e) => form.setData('price_cents', Math.round(Number(e.target.value) * 100))}
                />
            </Field>
            <Field label="Moyen de paiement" error={form.errors.method}>
                <select
                    className="field"
                    value={form.data.method}
                    onChange={(e) => form.setData('method', e.target.value)}
                >
                    {['card', 'cash', 'transfer', 'check', 'free'].map((m) => (
                        <option key={m} value={m}>
                            {methodLabel[m]}
                        </option>
                    ))}
                </select>
            </Field>
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    checked={form.data.paid}
                    onChange={(e) => form.setData('paid', e.target.checked)}
                    className="accent-volt-text"
                />{' '}
                Déjà payé
            </label>
            {mode === 'new' && (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.send_welcome}
                        onChange={(e) => form.setData('send_welcome', e.target.checked)}
                        className="accent-volt-text"
                    />{' '}
                    Envoyer ses identifiants par e-mail
                </label>
            )}
            <label className="col-span-2 flex items-center gap-2 text-sm text-muted">
                <input
                    type="checkbox"
                    checked={form.data.force}
                    onChange={(e) => form.setData('force', e.target.checked)}
                    className="accent-volt-text"
                />{' '}
                Forcer même si le cours est complet
            </label>
            <div className="col-span-2 flex justify-end gap-2">
                <button type="button" className="btn" onClick={onDone}>
                    Annuler
                </button>
                <button className="btn btn-primary" disabled={form.processing || (mode === 'existing' && !existing)}>
                    Ajouter
                </button>
            </div>
        </form>
    );
}

function CancelClassForm({ sessionId, count, onDone }: { sessionId: number; count: number; onDone: () => void }) {
    const form = useForm({ reason: '' });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/cours/${sessionId}/annulation`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <p className="text-sm text-muted">
                Les {count} inscrit(s) seront prévenus par e-mail et leurs séances recréditées.
            </p>
            <Field label="Motif (visible dans l'e-mail)" error={form.errors.reason}>
                <input
                    className="field"
                    value={form.data.reason}
                    onChange={(e) => form.setData('reason', e.target.value)}
                    placeholder="ex. coach malade"
                />
            </Field>
            <div className="flex justify-end gap-2">
                <button type="button" className="btn" onClick={onDone}>
                    Retour
                </button>
                <button className="btn btn-primary bg-danger! border-danger!" disabled={form.processing}>
                    Annuler le cours
                </button>
            </div>
        </form>
    );
}

function RemoveBooking({ booking, late, onDone }: { booking: Booking; late: boolean; onDone: () => void }) {
    // The team cancelling is not held against the member, unless it ticks the box itself...
    const [isLate, setLate] = useState(false);
    const [notify, setNotify] = useState(true);
    return (
        <div className="space-y-3">
            <p className="text-sm">
                Désinscrire <strong>{booking.user ? fullName(booking.user) : booking.guest_name}</strong> ?
            </p>
            {booking.kind === 'member' && booking.status === 'booked' && (
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={isLate}
                        onChange={(e) => setLate(e.target.checked)}
                        className="accent-volt-text"
                    />
                    Compter comme annulation tardive (séance et quota décomptés)
                </label>
            )}
            {booking.kind === 'member' && booking.status === 'booked' && late && !isLate && (
                <p className="text-xs text-faint">
                    Le délai d'annulation est passé, mais une désinscription par l'équipe n'est pas décomptée.
                </p>
            )}
            <label className="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    checked={notify}
                    onChange={(e) => setNotify(e.target.checked)}
                    className="accent-volt-text"
                />
                Prévenir par e-mail
            </label>
            <div className="flex justify-end gap-2">
                <button className="btn" onClick={onDone}>
                    Retour
                </button>
                <button
                    className="btn btn-primary"
                    onClick={() =>
                        router.delete(
                            `/inscriptions/${booking.id}?tardive=${isLate ? 1 : 0}&prevenir=${notify ? 1 : 0}`,
                            { preserveScroll: true, onSuccess: onDone },
                        )
                    }
                >
                    Désinscrire
                </button>
            </div>
        </div>
    );
}
