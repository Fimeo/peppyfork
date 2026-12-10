const TZ = 'Europe/Paris';

export const euros = (cents: number | null | undefined) =>
    new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', minimumFractionDigits: (cents ?? 0) % 100 === 0 ? 0 : 2 }).format(
        (cents ?? 0) / 100,
    );

const fmt = (opts: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('fr-FR', { timeZone: TZ, ...opts });

export const time = (iso: string) => fmt({ hour: '2-digit', minute: '2-digit' }).format(new Date(iso));
export const day = (iso: string) => fmt({ weekday: 'short', day: 'numeric', month: 'short' }).format(new Date(iso));
export const longDay = (iso: string) => fmt({ weekday: 'long', day: 'numeric', month: 'long' }).format(new Date(iso));
export const dateTime = (iso: string) =>
    fmt({ day: '2-digit', month: '2-digit', year: '2-digit', hour: '2-digit', minute: '2-digit' }).format(new Date(iso));

// Dates without time ("2026-12-07") are shown as they are, without timezone conversion...
export const date = (d: string | null | undefined) => {
    if (!d) return '—';
    const [y, m, dd] = d.slice(0, 10).split('-');
    return `${dd}/${m}/${y}`;
};

export const hours = (minutes: number) => {
    const h = Math.floor(minutes / 60);
    const m = Math.round(minutes % 60);
    return m ? `${h} h ${String(m).padStart(2, '0')}` : `${h} h`;
};

export const relative = (iso: string) => {
    const diff = (Date.now() - new Date(iso).getTime()) / 1000;
    const rtf = new Intl.RelativeTimeFormat('fr', { numeric: 'auto' });
    if (Math.abs(diff) < 60) return "à l'instant";
    if (Math.abs(diff) < 3600) return rtf.format(-Math.round(diff / 60), 'minute');
    if (Math.abs(diff) < 86400) return rtf.format(-Math.round(diff / 3600), 'hour');
    return rtf.format(-Math.round(diff / 86400), 'day');
};

export const fullName = (u?: { first_name: string; last_name: string } | null) =>
    u ? `${u.first_name} ${u.last_name}`.trim() : '—';

export const initials = (u?: { first_name: string; last_name: string } | null) =>
    u ? `${u.first_name[0] ?? ''}${u.last_name[0] ?? ''}`.toUpperCase() : '?';

export const todayISO = () => new Intl.DateTimeFormat('en-CA', { timeZone: TZ }).format(new Date());

export const roleLabel: Record<string, string> = { owner: 'Gérant', admin: 'Admin', coach: 'Coach', member: 'Adhérent' };
export const methodLabel: Record<string, string> = {
    sepa: 'Prélèvement SEPA',
    online: 'Paiement en ligne',
    card: 'CB sur place',
    cash: 'Espèces',
    transfer: 'Virement',
    check: 'Chèque',
    free: 'Offert',
};
export const subStatusLabel: Record<string, string> = {
    pending: 'En attente',
    active: 'Actif',
    paused: 'En pause',
    past_due: 'Impayé',
    cancelled: 'Résilié',
    expired: 'Expiré',
};
export const offerKindLabel: Record<string, string> = {
    membership: 'Abonnement mensuel',
    pack: 'Carte de séances',
    trial: "Séance d'essai",
    dropin: 'Drop-in',
};
// saleMethodLabel reads how a shop sale was paid, "account" being the member's tab.
export function saleMethodLabel(method: string) {
    return method === 'account' ? 'Sur le compte' : (methodLabel[method] ?? method);
}

export const paymentStatusLabel: Record<string, string> = {
    pending: 'À encaisser',
    paid: 'Payé',
    failed: 'Refusé',
    refunded: 'Remboursé',
    cancelled: 'Annulé',
};

// bookingRules describes what an offer lets its members book and see...
export function bookingRules(o: { kind: string; max_sessions: number | null; quota_period: 'week' | 'month'; max_future_bookings: number | null; show_workout: boolean; show_attendees: boolean }) {
    const rules: string[] = [];
    if (o.max_sessions) rules.push(`${o.max_sessions} séance(s) / ${o.quota_period === 'month' ? 'mois' : 'semaine'}`);
    else if (o.kind === 'membership') rules.push('Accès illimité');
    if (o.max_future_bookings) rules.push(`${o.max_future_bookings} réservation(s) à l'avance max`);
    if (!o.show_workout) rules.push('WOD caché');
    if (!o.show_attendees) rules.push('Liste des présents cachée');
    return rules;
}

export const audienceLabel: Record<string, string> = {
    active: 'Abonnés actifs',
    class: "Inscrits d'un cours",
    all: 'Tout le monde',
    former: 'Anciens adhérents',
};

type ClassLike = { starts_at: string; title?: string; class_type?: { name: string } | null };

// classLabel names a class as the box says it: "Cours du mar. 15 déc. 18:00 · CrossFit".
export const classLabel = (c: ClassLike) => {
    const name = c.title || c.class_type?.name;
    return `Cours du ${day(c.starts_at)} ${time(c.starts_at)}${name ? ` · ${name}` : ''}`;
};

// postAudience is the badge of a feed post: its audience, or the class it is meant for.
export const postAudience = (p: { audience: string; class?: ClassLike | null }) =>
    p.audience === 'class' ? (p.class ? classLabel(p.class) : 'Cours supprimé') : (audienceLabel[p.audience] ?? p.audience);
