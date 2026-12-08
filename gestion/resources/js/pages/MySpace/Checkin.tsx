import { Link, router, usePoll } from '@inertiajs/react';
import { useState } from 'react';

import MemberLayout from '@/layouts/MemberLayout';
import { time } from '@/lib/format';
import type { Booking, ClassSession } from '@/lib/types';
import { Badge, Card, Empty, Icon } from '@/lib/ui';

interface Slot extends ClassSession {
    booking: Booking | null;
    checkin_opens_at: string;
    checkin_closes_at: string;
    checkin_open: boolean;
}

interface Props {
    checkin: { enabled: boolean; qr: boolean; geo: boolean; opens_minutes: number; closes_minutes: number };
    qr: { expires: string; signature: string } | null;
    qr_error: string;
    slots: Slot[];
}

type Position = { latitude: number; longitude: number; accuracy: number };

const geoErrors: Record<number, string> = {
    1: 'Tu as refusé la localisation : autorise-la pour ce site dans ton navigateur, ou scanne le QR code de la box.',
    2: "Ta position est introuvable pour l'instant : réessaie, ou scanne le QR code de la box.",
    3: 'La localisation a pris trop de temps : réessaie, ou scanne le QR code de la box.',
};

function locate(): Promise<Position> {
    return new Promise((resolve, reject) => {
        if (!window.isSecureContext || !navigator.geolocation) {
            reject(new Error("La localisation n'est pas disponible sur ce navigateur : scanne le QR code de la box."));
            return;
        }
        navigator.geolocation.getCurrentPosition(
            (p) => resolve({ latitude: p.coords.latitude, longitude: p.coords.longitude, accuracy: p.coords.accuracy }),
            (e) => reject(new Error(geoErrors[e.code] ?? geoErrors[2])),
            { enableHighAccuracy: true, timeout: 15000, maximumAge: 30000 },
        );
    });
}

const name = (s: ClassSession) => s.title || s.class_type?.name || 'Cours';

// The member's check-in at the box: by the QR code at the entrance or their phone's position, to
// any class whose check-in is open, the next one included while the current one still runs...
export default function MemberCheckin({ checkin, qr, qr_error, slots }: Props) {
    const [busy, setBusy] = useState<number | null>(null);
    const [geoError, setGeoError] = useState('');
    usePoll(60_000, { only: ['slots'] });

    const open = slots.filter((s) => s.checkin_open);
    const later = slots.filter((s) => !s.checkin_open && new Date(s.checkin_opens_at).getTime() > Date.now());

    const checkIn = async (slot: Slot, book: boolean) => {
        setGeoError('');
        setBusy(slot.id);
        let proof: Record<string, string | number>;
        if (qr) {
            proof = { method: 'qr', expires: qr.expires, signature: qr.signature };
        } else {
            try {
                proof = { method: 'geo', ...(await locate()) };
            } catch (e) {
                setGeoError((e as Error).message);
                setBusy(null);
                return;
            }
        }
        router.post(
            '/espace/checkin',
            { class_id: slot.id, book, ...proof },
            { preserveScroll: true, onFinish: () => setBusy(null) },
        );
    };

    if (!checkin.enabled) {
        return (
            <MemberLayout title="Pointer">
                <h1 className="h-display mb-4 text-3xl">Pointer ma présence</h1>
                <Empty>Le pointage en autonomie n'est pas activé à la box : l'équipe note ta présence sur place.</Empty>
            </MemberLayout>
        );
    }

    const canPoint = !!qr || checkin.geo;

    return (
        <MemberLayout title="Pointer">
            <h1 className="h-display mb-4 text-3xl">Pointer ma présence</h1>

            {qr && (
                <div className="card mb-4 flex items-center gap-3 border-volt-text p-4 text-sm">
                    <Icon name="qr" className="size-6 text-volt-text" />
                    QR code de la box validé : choisis ton cours ci-dessous.
                </div>
            )}
            {qr_error && (
                <div className="card mb-4 flex items-start gap-3 border-danger p-4 text-sm text-danger">
                    <Icon name="alert" className="size-5 shrink-0" />
                    <div>
                        {qr_error}
                        {checkin.geo && (
                            <div className="mt-1 text-muted">
                                Tu peux aussi pointer avec ta position, depuis la box.
                            </div>
                        )}
                    </div>
                </div>
            )}
            {!qr && (
                <p className="mb-4 text-sm text-muted">
                    {checkin.qr && 'Scanne le QR code affiché à l’entrée de la box'}
                    {checkin.qr && checkin.geo && ', ou '}
                    {checkin.geo &&
                        (checkin.qr
                            ? 'pointe avec ta position une fois sur place (« Je suis là »).'
                            : 'Pointe avec ta position une fois sur place (« Je suis là »).')}
                    {checkin.qr && !checkin.geo && '.'}
                </p>
            )}
            {geoError && (
                <div className="card mb-4 flex items-start gap-3 border-danger p-4 text-sm text-danger">
                    <Icon name="pin" className="size-5 shrink-0" />
                    {geoError}
                </div>
            )}

            <Card title="Pointage ouvert" className="mb-4" padded={false}>
                {open.length === 0 ? (
                    <Empty>
                        Aucun cours à pointer pour l'instant. Le pointage ouvre {checkin.opens_minutes} min avant le
                        début du cours et ferme {checkin.closes_minutes} min après.
                    </Empty>
                ) : (
                    <ul className="divide-y divide-line">
                        {open.map((s) => {
                            const left = s.capacity - (s.bookings_count ?? 0);
                            const b = s.booking;
                            return (
                                <li key={s.id} className="flex flex-wrap items-center gap-3 px-4 py-4">
                                    <div className="min-w-0 flex-1">
                                        <div className="h-display text-2xl">
                                            {time(s.starts_at)} · {name(s)}
                                        </div>
                                        <div className="text-xs text-muted">
                                            {new Date(s.starts_at).getTime() <= Date.now() ? 'En cours' : 'Bientôt'} ·
                                            pointage jusqu'à {time(s.checkin_closes_at)}
                                            {!b && ` · ${left > 0 ? `${left} place(s)` : 'complet'}`}
                                        </div>
                                    </div>
                                    {b?.checked_in_at ? (
                                        <Badge tone="volt">
                                            <Icon name="check" className="mr-1 size-3" /> Pointé à{' '}
                                            {time(b.checked_in_at)}
                                        </Badge>
                                    ) : b?.status === 'waitlist' ? (
                                        <Badge tone="warn">Liste d'attente n°{b.waitlist_position}</Badge>
                                    ) : b ? (
                                        <button
                                            className="btn btn-primary"
                                            disabled={!canPoint || busy !== null}
                                            onClick={() => checkIn(s, false)}
                                        >
                                            <Icon name={qr ? 'qr' : 'pin'} className="size-4" />{' '}
                                            {busy === s.id ? 'Un instant…' : 'Je suis là'}
                                        </button>
                                    ) : (
                                        <button
                                            className="btn"
                                            disabled={!canPoint || busy !== null}
                                            onClick={() => checkIn(s, true)}
                                        >
                                            {busy === s.id
                                                ? 'Un instant…'
                                                : left > 0
                                                  ? 'Réserver et pointer'
                                                  : "Liste d'attente"}
                                        </button>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                )}
            </Card>

            {later.length > 0 && (
                <Card title="Plus tard aujourd'hui" padded={false}>
                    <ul className="divide-y divide-line">
                        {later.map((s) => {
                            const left = s.capacity - (s.bookings_count ?? 0);
                            return (
                                <li key={s.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                                    <Link href={`/espace/cours/${s.id}`} className="min-w-0 flex-1">
                                        <div className="font-semibold">
                                            {time(s.starts_at)} · {name(s)}
                                        </div>
                                        <div className="text-xs text-muted">
                                            Pointage dès {time(s.checkin_opens_at)}
                                            {!s.booking && ` · ${left > 0 ? `${left} place(s)` : 'complet'}`}
                                        </div>
                                    </Link>
                                    {s.booking?.status === 'booked' && <Badge tone="volt">Inscrit(e)</Badge>}
                                    {s.booking?.status === 'waitlist' && (
                                        <Badge tone="warn">Liste d'attente n°{s.booking.waitlist_position}</Badge>
                                    )}
                                    {!s.booking && (
                                        <button
                                            className="btn btn-sm"
                                            onClick={() =>
                                                router.post(
                                                    `/espace/cours/${s.id}/reservations`,
                                                    {},
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            {left > 0 ? 'Réserver' : "Liste d'attente"}
                                        </button>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </Card>
            )}
        </MemberLayout>
    );
}
