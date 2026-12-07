import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import ClassForm from '@/components/ClassForm';
import MemberPicker from '@/components/MemberPicker';
import AppLayout from '@/layouts/AppLayout';
import { euros, fullName, longDay, methodLabel, time } from '@/lib/format';
import type { Booking, ClassSession, ClassType, SharedProps, User, Workout } from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal } from '@/lib/ui';

interface Props {
    session: ClassSession;
    bookings: Booking[];
    workouts: Workout[];
    types: ClassType[];
    coaches: User[];
    prices: { dropin: number; trial: number };
    lateCancel: boolean;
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

function personName(b: Booking) {
    return b.user ? fullName(b.user) : b.guest_name;
}

export default function ClassShow({ session, bookings, workouts, types, coaches, prices, lateCancel }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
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

    const setCapacity = (n: number) => router.put(`/cours/${session.id}`, payload(session, Math.max(1, n)), { preserveScroll: true });
    const book = (userId: number) => router.post(`/cours/${session.id}/inscriptions`, { user_id: userId, force }, { preserveScroll: true });
    const mark = (b: Booking, attendance: 'present' | 'absent' | null) => router.patch(`/inscriptions/${b.id}`, { attendance }, { preserveScroll: true });
    const markAll = () => booked.filter((b) => !b.attendance).forEach((b) => mark(b, 'present'));

    return (
        <AppLayout title={session.class_type?.name ?? 'Cours'}>
            <Link href={`/planning?semaine=${new Intl.DateTimeFormat('en-CA', { timeZone: TZ }).format(new Date(session.starts_at))}`} className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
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
                            {cancelled && <Badge tone="danger">Annulé {session.cancel_reason && `— ${session.cancel_reason}`}</Badge>}
                            {past && !cancelled && <Badge>Terminé</Badge>}
                        </div>
                        {session.notes && <p className="mt-2 text-sm whitespace-pre-line text-muted">{session.notes}</p>}
                    </div>
                    <div className="flex flex-col items-end gap-3">
                        <div className="flex items-center gap-2">
                            <span className="label mb-0">Jauge</span>
                            <button className="btn btn-sm" onClick={() => setCapacity(session.capacity - 1)} disabled={cancelled} aria-label="Retirer une place">
                                −
                            </button>
                            <span className="h-display w-16 text-center text-3xl">
                                <span className={booked.length >= session.capacity ? 'text-volt' : ''}>{booked.length}</span>/{session.capacity}
                            </span>
                            <button className="btn btn-sm" onClick={() => setCapacity(session.capacity + 1)} disabled={cancelled} aria-label="Ajouter une place">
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

            <div className="grid gap-5 lg:grid-cols-3">
                <div className="space-y-5 lg:col-span-2">
                    {!cancelled && (
                        <Card title="Inscrire quelqu'un">
                            <MemberPicker onPick={(m) => book(m.id)} />
                            <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
                                <label className="flex items-center gap-2 text-sm text-muted">
                                    <input type="checkbox" checked={force} onChange={(e) => setForce(e.target.checked)} className="accent-[#d8ff3e]" />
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
                        title={`Inscrits (${booked.length})`}
                        padded={false}
                        actions={
                            booked.some((b) => !b.attendance) && new Date(session.starts_at).getTime() - Date.now() < 3600_000 ? (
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
                                                    <Link href={`/adherents/${b.user_id}`} className="font-semibold hover:text-volt">
                                                        {personName(b)}
                                                    </Link>
                                                ) : (
                                                    <span className="font-semibold">{personName(b)}</span>
                                                )}
                                                {b.kind === 'dropin' && <Badge tone="info">Drop-in</Badge>}
                                                {b.kind === 'trial' && <Badge tone="volt">Essai</Badge>}
                                                {b.forced && <Badge tone="warn">Forcé</Badge>}
                                            </div>
                                            <div className="text-xs text-muted">
                                                {b.user ? (b.subscription?.offer?.name ?? 'Sans formule') : [b.guest_email, b.guest_phone].filter(Boolean).join(' · ') || 'Invité'}
                                                {b.kind !== 'member' && b.price_cents > 0 && ` · ${euros(b.price_cents)}`}
                                            </div>
                                        </div>
                                        {b.kind !== 'member' && b.price_cents > 0 && (
                                            <button
                                                className={`btn btn-sm ${b.paid ? 'text-ok' : 'text-warn'}`}
                                                onClick={() => router.patch(`/inscriptions/${b.id}`, { paid: !b.paid }, { preserveScroll: true })}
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
                                        <button className="btn btn-sm" onClick={() => setRemoving(b)} aria-label="Désinscrire">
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
                                            onClick={() => b.user_id && router.post(`/cours/${session.id}/inscriptions`, { user_id: b.user_id, force: true }, { preserveScroll: true })}
                                            title="Passe devant la jauge"
                                        >
                                            Faire entrer
                                        </button>
                                        <button className="btn btn-sm" onClick={() => setRemoving(b)} aria-label="Retirer">
                                            <Icon name="x" className="size-4" />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}

                    {gone.length > 0 && (
                        <details className="card">
                            <summary className="cursor-pointer px-4 py-3 text-sm text-muted">Désinscrits ({gone.length})</summary>
                            <ul className="divide-y divide-line border-t border-line text-sm">
                                {gone.map((b) => (
                                    <li key={b.id} className="flex justify-between px-4 py-2.5">
                                        <span>{personName(b)}</span>
                                        <Badge tone={b.status === 'late_cancel' ? 'danger' : 'muted'}>{b.status === 'late_cancel' ? 'Annulation tardive' : 'Annulé'}</Badge>
                                    </li>
                                ))}
                            </ul>
                        </details>
                    )}
                </div>

                <Card title="WOD du jour" actions={<Link href="/programmation" className="text-xs font-semibold text-volt">Programmation →</Link>}>
                    {workouts.length === 0 ? (
                        <p className="text-sm text-muted">Pas de séance programmée pour ce jour.</p>
                    ) : (
                        workouts.map((w) => (
                            <div key={w.id} className="space-y-3">
                                <div className="h-display text-2xl">{w.title}</div>
                                {(w.blocks ?? []).map((block, i) => (
                                    <div key={i}>
                                        <div className="label">{block.title}</div>
                                        <p className="text-sm whitespace-pre-line">{block.content}</p>
                                    </div>
                                ))}
                                {w.coach_notes && (
                                    <div className="rounded-lg bg-surface-2 p-3 text-xs text-muted">
                                        <span className="font-semibold text-ink">Notes coach : </span>
                                        {w.coach_notes}
                                    </div>
                                )}
                            </div>
                        ))
                    )}
                </Card>
            </div>

            <Modal open={editing} onClose={() => setEditing(false)} title="Modifier le cours">
                <ClassForm session={session} types={types} coaches={coaches} onDone={() => setEditing(false)} />
            </Modal>
            <Modal open={guest !== null} onClose={() => setGuest(null)} title={guest === 'trial' ? "Séance d'essai" : 'Drop-in'}>
                {guest && <GuestForm sessionId={session.id} kind={guest} price={prices[guest]} onDone={() => setGuest(null)} />}
            </Modal>
            <Modal open={cancelling} onClose={() => setCancelling(false)} title="Annuler le cours">
                <CancelClassForm sessionId={session.id} count={booked.length + waitlist.length} onDone={() => setCancelling(false)} />
            </Modal>
            <Modal open={removing !== null} onClose={() => setRemoving(null)} title="Désinscrire">
                {removing && <RemoveBooking booking={removing} late={lateCancel} onDone={() => setRemoving(null)} />}
            </Modal>
        </AppLayout>
    );
}

function GuestForm({ sessionId, kind, price, onDone }: { sessionId: number; kind: 'dropin' | 'trial'; price: number; onDone: () => void }) {
    const form = useForm({ kind, name: '', email: '', phone: '', price_cents: price, paid: false, method: 'card', force: false });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/cours/${sessionId}/invites`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Nom et prénom" error={form.errors.name} className="col-span-2">
                <input className="field" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required autoFocus />
            </Field>
            <Field label="E-mail" error={form.errors.email}>
                <input type="email" className="field" value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} />
            </Field>
            <Field label="Téléphone" error={form.errors.phone}>
                <input className="field" value={form.data.phone} onChange={(e) => form.setData('phone', e.target.value)} />
            </Field>
            <Field label="Prix (€)" error={form.errors.price_cents}>
                <input type="number" step="0.5" min="0" className="field" value={form.data.price_cents / 100} onChange={(e) => form.setData('price_cents', Math.round(Number(e.target.value) * 100))} />
            </Field>
            <Field label="Moyen de paiement" error={form.errors.method}>
                <select className="field" value={form.data.method} onChange={(e) => form.setData('method', e.target.value)}>
                    {['card', 'cash', 'transfer', 'check', 'free'].map((m) => (
                        <option key={m} value={m}>
                            {methodLabel[m]}
                        </option>
                    ))}
                </select>
            </Field>
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.paid} onChange={(e) => form.setData('paid', e.target.checked)} className="accent-[#d8ff3e]" /> Déjà payé
            </label>
            <label className="col-span-2 flex items-center gap-2 text-sm text-muted">
                <input type="checkbox" checked={form.data.force} onChange={(e) => form.setData('force', e.target.checked)} className="accent-[#d8ff3e]" /> Forcer même si le cours est complet
            </label>
            <div className="col-span-2 flex justify-end gap-2">
                <button type="button" className="btn" onClick={onDone}>
                    Annuler
                </button>
                <button className="btn btn-primary" disabled={form.processing}>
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
                <input className="field" value={form.data.reason} onChange={(e) => form.setData('reason', e.target.value)} placeholder="ex. coach malade" />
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
    const [isLate, setLate] = useState(late && booking.kind === 'member');
    const [notify, setNotify] = useState(true);
    return (
        <div className="space-y-3">
            <p className="text-sm">
                Désinscrire <strong>{booking.user ? fullName(booking.user) : booking.guest_name}</strong> ?
            </p>
            {booking.kind === 'member' && booking.status === 'booked' && (
                <label className="flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={isLate} onChange={(e) => setLate(e.target.checked)} className="accent-[#d8ff3e]" />
                    Annulation tardive (la séance est décomptée)
                </label>
            )}
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={notify} onChange={(e) => setNotify(e.target.checked)} className="accent-[#d8ff3e]" />
                Prévenir par e-mail
            </label>
            <div className="flex justify-end gap-2">
                <button className="btn" onClick={onDone}>
                    Retour
                </button>
                <button
                    className="btn btn-primary"
                    onClick={() => router.delete(`/inscriptions/${booking.id}?late=${isLate ? 1 : 0}&notify=${notify ? 1 : 0}`, { preserveScroll: true, onSuccess: onDone })}
                >
                    Désinscrire
                </button>
            </div>
        </div>
    );
}
