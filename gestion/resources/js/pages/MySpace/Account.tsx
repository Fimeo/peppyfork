import { Link, router, useForm } from '@inertiajs/react';

import MembershipCard from '@/components/MembershipCard';
import MemberLayout from '@/layouts/MemberLayout';
import { useFeatures } from '@/lib/features';
import { bookingRules, date, day, euros, subStatusLabel, time } from '@/lib/format';
import type { Booking, Membership, Subscription, User } from '@/lib/types';
import { Badge, Card, Empty, Field, statusTone, Toggle } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    me: Pick<User, 'first_name' | 'last_name' | 'email' | 'phone'> & { photo_tags_refused: boolean };
    subscriptions: Subscription[];
    upcoming: Booking[];
    membership: Membership;
}

export default function MemberAccount({ me, subscriptions, upcoming, membership }: Props) {
    const has = useFeatures();
    return (
        <MemberLayout title="Mon compte">
            <h1 className="h-display mb-4 text-4xl">Mon compte</h1>
            <div className="space-y-4">
                <MembershipCard membership={membership} />
                {has('invoices') && (
                    <Link href="/espace/factures" className="card flex items-center justify-between p-4 text-sm font-semibold hover:border-volt-text">
                        Mes factures et avoirs <span className="text-muted">→</span>
                    </Link>
                )}

                <Card title={`Mes prochains cours (${upcoming.length})`} padded={false}>
                    {upcoming.length === 0 ? (
                        <Empty>
                            Rien de prévu.{' '}
                            <Link href="/espace" className="text-volt-text">
                                Réserver →
                            </Link>
                        </Empty>
                    ) : (
                        <ul className="divide-y divide-line">
                            {upcoming.map((b) => (
                                <li key={b.id} className="flex items-center gap-3 px-4 py-3">
                                    <Link href={`/espace/cours/${b.class_id}`} className="min-w-0 flex-1">
                                        <span className="block font-semibold capitalize">
                                            {b.class && day(b.class.starts_at)} · {b.class && time(b.class.starts_at)}
                                        </span>
                                        <span className="block text-xs text-muted">{b.class?.class_type?.name}</span>
                                    </Link>
                                    {b.status === 'waitlist' ? (
                                        <Badge tone="warn">Attente n°{b.waitlist_position}</Badge>
                                    ) : (
                                        <Badge tone="volt">Réservé</Badge>
                                    )}
                                    <button
                                        className="btn btn-sm"
                                        onClick={() =>
                                            ask('Annuler cette réservation ?').then((ok) => ok && router.delete(`/espace/reservations/${b.id}`, { preserveScroll: true }))
                                        }
                                    >
                                        Annuler
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <Card title="Mes formules" padded={false}>
                    {subscriptions.length === 0 ? (
                        <Empty>Aucune formule en cours.</Empty>
                    ) : (
                        <ul className="divide-y divide-line">
                            {subscriptions.map((s) => (
                                <li key={s.id} className="px-4 py-3">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-semibold">{s.offer?.name}</span>
                                        <Badge tone={statusTone[s.status]}>
                                            {subStatusLabel[s.status] ?? s.status}
                                        </Badge>
                                    </div>
                                    <div className="text-xs text-muted">
                                        Depuis le {date(s.start_date)}
                                        {s.end_date && ` · jusqu'au ${date(s.end_date)}`} · {euros(s.price_cents)}
                                        {s.offer && bookingRules(s.offer).map((r) => ` · ${r}`)}
                                    </div>
                                    {s.status === 'pending' && s.checkout_url && (
                                        <a href={s.checkout_url} className="btn btn-sm btn-primary mt-2">
                                            Régler mon abonnement
                                        </a>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <Card title="Mes informations">
                    <dl className="grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
                        <div>
                            <dt className="label">Nom</dt>
                            <dd>
                                {me.first_name} {me.last_name}
                            </dd>
                        </div>
                        <div>
                            <dt className="label">E-mail</dt>
                            <dd>{me.email}</dd>
                        </div>
                        <div>
                            <dt className="label">Téléphone</dt>
                            <dd>{me.phone || '—'}</dd>
                        </div>
                    </dl>
                    <p className="mt-3 text-xs text-faint">
                        Pour changer tes informations ou ta formule, passe à l'accueil.
                    </p>
                </Card>

                {has('gallery') && (
                    <Card title="Photos">
                        <Toggle
                            label="Ne pas m'identifier sur les photos"
                            checked={me.photo_tags_refused}
                            onChange={(refused) =>
                                (refused
                                    ? ask('Ton nom sera retiré de toutes les photos où tu es identifié(e). Continuer ?')
                                    : Promise.resolve(true)
                                ).then(
                                    (ok) =>
                                        ok &&
                                        router.put('/espace/compte', { photo_tags_refused: refused }, { preserveScroll: true }),
                                )
                            }
                        />
                        <p className="mt-1 text-xs text-faint">
                            Activé, personne ne peut t'identifier sur les photos de la box et ton nom est retiré de celles
                            où tu apparais.{' '}
                            <Link href="/espace/galerie?mes=1" className="text-volt-text">
                                Mes photos →
                            </Link>
                        </p>
                    </Card>
                )}

                <PasswordForm />
            </div>
        </MemberLayout>
    );
}

function PasswordForm() {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });
    return (
        <Card title="Mot de passe">
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/espace/mot-de-passe', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
                className="grid grid-cols-1 gap-3 sm:grid-cols-3"
            >
                <Field label="Actuel" error={form.errors.current_password}>
                    <input
                        type="password"
                        className="field"
                        value={form.data.current_password}
                        onChange={(e) => form.setData('current_password', e.target.value)}
                        autoComplete="current-password"
                    />
                </Field>
                <Field label="Nouveau" error={form.errors.password}>
                    <input
                        type="password"
                        className="field"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        autoComplete="new-password"
                    />
                </Field>
                <Field label="Confirmation" error={form.errors.password_confirmation}>
                    <input
                        type="password"
                        className="field"
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                        autoComplete="new-password"
                    />
                </Field>
                <div className="sm:col-span-3">
                    <button className="btn btn-primary" disabled={form.processing}>
                        Changer mon mot de passe
                    </button>
                </div>
            </form>
        </Card>
    );
}
