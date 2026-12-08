import { Link } from '@inertiajs/react';

import { bookingRules, dateTime } from '@/lib/format';
import type { Membership } from '@/lib/types';

// MembershipCard sums up the member's formula and how much of it they have used...
export default function MembershipCard({ membership }: { membership: Membership }) {
    if (membership.suspension) {
        return (
            <div className="space-y-3">
                <div role="alert" className="card border-danger/40 bg-danger/10 p-4 text-sm text-danger">
                    {membership.suspension}
                </div>
                <MembershipSummary membership={membership} />
            </div>
        );
    }
    return <MembershipSummary membership={membership} />;
}

function MembershipSummary({ membership }: { membership: Membership }) {
    const offer = membership.subscription?.offer;
    const absences = <NoShowNotice membership={membership} />;
    if (!offer) {
        return (
            <div className="card p-4 text-sm text-muted">
                Pas de formule en cours : passe à l'accueil pour t'abonner. <Link href="/espace/compte" className="text-volt-text">Mon compte →</Link>
                {absences}
            </div>
        );
    }
    const left = membership.subscription?.sessions_left;
    return (
        <div className="card flex flex-wrap items-center gap-x-6 gap-y-3 p-4">
            <div className="w-full min-w-0 sm:w-auto sm:flex-1">
                <div className="label">Ma formule</div>
                <div className="h-display text-xl">{offer.name}</div>
                <div className="text-xs text-muted">{bookingRules(offer).join(' · ')}</div>
            </div>
            {offer.max_sessions && (
                <div>
                    <div className="label">{offer.quota_period === 'month' ? 'Ce mois' : 'Cette semaine'}</div>
                    <div className="h-display text-2xl">
                        <span className={membership.used >= offer.max_sessions ? 'text-warn' : 'text-volt-text'}>{membership.used}</span>
                        <span className="text-muted">/{offer.max_sessions}</span>
                    </div>
                </div>
            )}
            {offer.max_future_bookings && (
                <div>
                    <div className="label">À venir</div>
                    <div className="h-display text-2xl">
                        <span className={membership.upcoming >= offer.max_future_bookings ? 'text-warn' : 'text-volt-text'}>{membership.upcoming}</span>
                        <span className="text-muted">/{offer.max_future_bookings}</span>
                    </div>
                </div>
            )}
            {left !== null && left !== undefined && (
                <div>
                    <div className="label">Séances restantes</div>
                    <div className="h-display text-2xl text-volt-text">{left}</div>
                </div>
            )}
            {absences}
        </div>
    );
}

// NoShowNotice tells the member how many classes they missed without cancelling, and when their
// bookings are suspended for it...
function NoShowNotice({ membership: m }: { membership: Membership }) {
    if (m.banned_until) {
        return (
            <div className="mt-2 w-full rounded-lg bg-danger/10 px-3 py-2 text-sm text-danger">
                Tes réservations sont suspendues jusqu'au {dateTime(m.banned_until)} : {m.no_shows} absence(s) sans
                prévenir en {m.no_show_window_days} jours. Passe à l'accueil si c'est une erreur.
            </div>
        );
    }
    if (m.no_shows === 0) return null;
    return (
        <div className="mt-2 w-full text-xs text-warn">
            {m.no_shows} absence(s) sans prévenir ces {m.no_show_window_days} derniers jours
            {m.no_show_ban_after > 0 && ` : réservations suspendues à partir de ${m.no_show_ban_after}`}. Pense à
            annuler si tu ne peux pas venir.
        </div>
    );
}
