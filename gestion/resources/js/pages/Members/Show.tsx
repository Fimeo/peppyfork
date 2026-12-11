import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import CollectPayment from '@/components/CollectPayment';
import { MemberNotes, MemberTasks, NoShowList, PinnedNotes } from '@/components/FollowUp';
import { InvoiceLinks } from '@/components/PaymentInvoices';
import { useFeatures } from '@/lib/features';
import MemberForm from '@/components/MemberForm';
import { deletePerformance, PerformanceBoard, PerformanceForm } from '@/components/Performances';
import AppLayout from '@/layouts/AppLayout';
import {
    bookingRules,
    date,
    dateTime,
    day,
    euros,
    methodLabel,
    offerKindLabel,
    paymentStatusLabel,
    relative,
    saleMethodLabel,
    subStatusLabel,
    time,
    todayISO,
} from '@/lib/format';
import type {
    AuditLog,
    Booking,
    Exercise,
    MemberNote,
    NoShow,
    Offer,
    Payment,
    Performance,
    Sale,
    SentEmail,
    SharedProps,
    StaffTask,
    Subscription,
    User,
} from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal, Stat, statusTone } from '@/lib/ui';
import { HistoryList } from '@/pages/History/Index';
import { ask } from '@/lib/confirm';

interface Props {
    member: User;
    subscriptions: Subscription[];
    payments: Payment[];
    bookings: Booking[];
    emails: SentEmail[];
    history: AuditLog[];
    offers: Offer[];
    purchases: Sale[];
    performances: Performance[];
    exercises: Exercise[];
    notes: MemberNote[];
    noShows: NoShow[];
    tasks: StaffTask[];
    staff: User[];
    penalties: { banned_until: string | null; recent: number };
    stats: {
        visits: number;
        visits_30: number;
        no_shows: number;
        late_cancels: number;
        last_visit: string | null;
        spent: number;
        due: number;
    };
}

type Dialog =
    | 'edit'
    | 'iban'
    | 'email'
    | 'subscribe'
    | 'performance'
    | { pause: Subscription }
    | { cancel: Subscription }
    | { change: Subscription }
    | null;

export default function MemberShow({
    member,
    subscriptions,
    payments,
    bookings,
    emails,
    history,
    offers,
    purchases,
    performances,
    exercises,
    notes,
    noShows,
    tasks,
    staff,
    penalties,
    stats,
}: Props) {
    const { auth, online_payments: online } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
    const has = useFeatures();
    const [dialog, setDialog] = useState<Dialog>(null);
    const [tab, setTab] = useState<'payments' | 'purchases' | 'bookings' | 'performances' | 'emails' | 'history'>(
        'bookings',
    );
    const close = () => setDialog(null);
    const today = todayISO();
    const certExpired = member.medical_certificate_until && member.medical_certificate_until.slice(0, 10) < today;
    const archived = member.status === 'archived';

    return (
        <AppLayout title={`${member.first_name} ${member.last_name}`}>
            <Link href="/adherents" className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
                <Icon name="chevronLeft" className="size-4" /> Adhérents
            </Link>

            <div className="mb-5 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="h-display text-4xl sm:text-5xl">
                        {member.first_name} {member.last_name}
                    </h1>
                    <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted">
                        {archived && <Badge tone="danger">Archivé</Badge>}
                        {penalties.banned_until && (
                            <Badge tone="danger">Réservations suspendues jusqu'au {date(penalties.banned_until)}</Badge>
                        )}
                        <a href={`mailto:${member.email}`} className="hover:text-volt-text">
                            {member.email}
                        </a>
                        {member.phone && (
                            <a href={`tel:${member.phone.replace(/\s/g, '')}`} className="hover:text-volt-text">
                                · {member.phone}
                            </a>
                        )}
                        <span>· membre depuis {date(member.created_at)}</span>
                    </div>
                </div>
                {isAdmin && (
                    <div className="flex flex-wrap gap-2">
                        <button className="btn" onClick={() => setDialog('edit')}>
                            <Icon name="edit" className="size-4" /> Modifier
                        </button>
                        <button className="btn" onClick={() => setDialog('email')}>
                            <Icon name="mail" className="size-4" /> E-mail
                        </button>
                        <button
                            className="btn"
                            onClick={() =>
                                ask('Envoyer un nouveau mot de passe provisoire ?').then((ok) => ok && router.post(`/adherents/${member.id}/mot-de-passe`, {}, { preserveScroll: true }))
                            }
                        >
                            <Icon name="lock" className="size-4" /> Mot de passe
                        </button>
                        <a href={`/adherents/${member.id}/export`} className="btn" title="Toutes ses données dans un fichier, pour répondre à sa demande">
                            Exporter ses données
                        </a>
                        {archived ? (
                            <>
                                <button
                                    className="btn"
                                    onClick={() =>
                                        router.delete(`/adherents/${member.id}/archive`, { preserveScroll: true })
                                    }
                                >
                                    Réactiver
                                </button>
                                <button
                                    className="btn btn-danger"
                                    onClick={() =>
                                        ask(
                                            "Effacer définitivement ses données personnelles ? Nom, coordonnées, IBAN, certificat médical, notes et e-mails sont effacés. Les factures et paiements restent, sans nom ni coordonnées. Impossible d'annuler.",
                                        ).then((ok) => ok && router.post(`/adherents/${member.id}/anonymisation`, {}, { preserveScroll: true }))
                                    }
                                >
                                    Effacer ses données
                                </button>
                            </>
                        ) : (
                            <button
                                className="btn btn-danger"
                                onClick={() =>
                                    ask(
                                        "Archiver ce compte ? Ses réservations à venir sont annulées et ses formules prennent fin aujourd'hui, y compris chez le prestataire de paiement et pendant un engagement.",
                                    ).then((ok) => ok && router.post(`/adherents/${member.id}/archive`, {}, { preserveScroll: true }))
                                }
                            >
                                Archiver
                            </button>
                        )}
                    </div>
                )}
            </div>

            {has('member_notes') && <PinnedNotes notes={notes} />}

            <div className="mb-5 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
                <Stat
                    label="Séances"
                    value={stats.visits}
                    hint={stats.last_visit ? `dernière ${relative(stats.last_visit)}` : 'jamais venu'}
                />
                <Stat
                    label="30 derniers jours"
                    value={stats.visits_30}
                    tone={stats.visits_30 === 0 ? 'warn' : 'volt'}
                />
                {has('no_shows') && (
                    <Stat label="Absences" value={stats.no_shows} tone={stats.no_shows > 2 ? 'danger' : undefined} />
                )}
                <Stat label="Annul. tardives" value={stats.late_cancels} />
                {isAdmin && (
                    <>
                        <Stat label="Total payé" value={euros(stats.spent)} />
                        <Stat label="Reste dû" value={euros(stats.due)} tone={stats.due > 0 ? 'danger' : undefined} />
                    </>
                )}
            </div>

            <div className="grid grid-cols-1 gap-5 lg:grid-cols-3">
                <div className="space-y-5 lg:col-span-2">
                    <Card
                        title="Formules"
                        padded={false}
                        actions={
                            isAdmin && (
                                <button className="btn btn-sm btn-primary" onClick={() => setDialog('subscribe')}>
                                    <Icon name="plus" className="size-4" /> Ajouter
                                </button>
                            )
                        }
                    >
                        {subscriptions.length === 0 ? (
                            <Empty>Aucune formule. Ajoute un abonnement, une carte ou une séance d'essai.</Empty>
                        ) : (
                            <ul className="divide-y divide-line">
                                {subscriptions.map((s) => {
                                    const live = ['active', 'paused', 'past_due', 'pending'].includes(s.status);
                                    return (
                                        <li key={s.id} className={`px-4 py-3 ${live ? '' : 'opacity-60'}`}>
                                            <div className="flex flex-wrap items-center justify-between gap-2">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="font-semibold">{s.offer?.name}</span>
                                                    <Badge tone={statusTone[s.status]}>
                                                        {subStatusLabel[s.status]}
                                                    </Badge>
                                                    {live && s.offer && !s.offer.active && (
                                                        <Badge tone="info">Ancienne formule conservée</Badge>
                                                    )}
                                                    {isAdmin && live && s.offer && s.price_cents !== s.offer.price_cents && (
                                                        <span className="text-xs text-muted">
                                                            tarif de la formule : {euros(s.offer.price_cents)}
                                                        </span>
                                                    )}
                                                </div>
                                                {isAdmin && (
                                                    <span className="font-semibold">
                                                        {euros(s.price_cents)}
                                                        {s.offer?.kind === 'membership' && (
                                                            <span className="text-xs text-muted"> /mois</span>
                                                        )}
                                                    </span>
                                                )}
                                            </div>
                                            <div className="mt-1 text-xs text-muted">
                                                Du {date(s.start_date)}
                                                {s.end_date ? ` au ${date(s.end_date)}` : ', sans date de fin'}
                                                {s.commitment_until && ` · engagé jusqu'au ${date(s.commitment_until)}`}
                                                {s.sessions_left !== null &&
                                                    ` · ${s.sessions_left} séance(s) restante(s)`}{' '}
                                                · {methodLabel[s.payment_method] ?? s.payment_method}
                                                {s.paused_from &&
                                                    ` · pause${s.status === 'paused' ? '' : ' prévue'} du ${date(s.paused_from)} au ${date(s.paused_until)}`}
                                            </div>
                                            {s.notes && <div className="mt-1 text-xs text-faint">{s.notes}</div>}
                                            {isAdmin && live && (
                                                <div className="mt-2 flex flex-wrap gap-2">
                                                    <button
                                                        className="btn btn-sm"
                                                        onClick={() => setDialog({ change: s })}
                                                    >
                                                        Modifier
                                                    </button>
                                                    {s.status === 'paused' || s.paused_from ? (
                                                        <button
                                                            className="btn btn-sm"
                                                            onClick={() =>
                                                                router.delete(`/abonnements/${s.id}/pause`, {
                                                                    preserveScroll: true,
                                                                })
                                                            }
                                                        >
                                                            <Icon name="play" className="size-3.5" />{' '}
                                                            {s.status === 'paused' ? 'Reprendre' : 'Annuler la pause'}
                                                        </button>
                                                    ) : (
                                                        (s.status === 'active' || s.status === 'past_due') && (
                                                            <button
                                                                className="btn btn-sm"
                                                                onClick={() => setDialog({ pause: s })}
                                                            >
                                                                <Icon name="pause" className="size-3.5" /> Pause
                                                            </button>
                                                        )
                                                    )}
                                                    {!s.provider_subscription_ref &&
                                                        s.payment_method === 'online' &&
                                                        s.status !== 'cancelled' &&
                                                        s.status !== 'expired' && (
                                                            <button
                                                                className="btn btn-sm"
                                                                onClick={() =>
                                                                    router.post(
                                                                        `/abonnements/${s.id}/lien-paiement`,
                                                                        {},
                                                                        { preserveScroll: true },
                                                                    )
                                                                }
                                                            >
                                                                <Icon name="send" className="size-3.5" /> Lien de
                                                                paiement {online.enabled ? '' : '(démo)'}
                                                            </button>
                                                        )}
                                                    {s.checkout_url && (
                                                        <a
                                                            className="btn btn-sm"
                                                            href={s.checkout_url}
                                                            target="_blank"
                                                            rel="noreferrer"
                                                        >
                                                            Ouvrir le lien
                                                        </a>
                                                    )}
                                                    <button
                                                        className="btn btn-sm btn-danger"
                                                        onClick={() => setDialog({ cancel: s })}
                                                    >
                                                        Résilier
                                                    </button>
                                                </div>
                                            )}
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                    </Card>

                    <section className="card">
                        <div className="px-4 pt-3">
                            <nav className="flex gap-1 overflow-x-auto border-b border-line">
                                {(
                                    [
                                        ['bookings', `Réservations (${bookings.length})`],
                                        ...(has('performances')
                                            ? ([['performances', `Performances (${performances.length})`]] as const)
                                            : []),
                                        ...(isAdmin ? ([['payments', `Paiements (${payments.length})`]] as const) : []),
                                        ...(has('shop') ? ([['purchases', `Boutique (${purchases.length})`]] as const) : []),
                                        ['emails', `E-mails (${emails.length})`],
                                        ...(isAdmin ? ([['history', 'Historique']] as const) : []),
                                    ] as const
                                ).map(([key, label]) => (
                                    <button
                                        key={key}
                                        onClick={() => setTab(key)}
                                        className={`-mb-px border-b-2 px-3 py-2 text-sm font-semibold whitespace-nowrap ${tab === key ? 'border-volt-text' : 'border-transparent text-muted'}`}
                                    >
                                        {label}
                                    </button>
                                ))}
                            </nav>
                        </div>
                        {tab === 'bookings' && (
                            <ul className="divide-y divide-line text-sm">
                                {bookings.length === 0 && <Empty>Aucune réservation.</Empty>}
                                {bookings.map((b) => (
                                    <li key={b.id}>
                                        <Link
                                            href={`/cours/${b.class_id}`}
                                            className="flex items-center justify-between gap-2 px-4 py-2.5 hover:bg-surface-2"
                                        >
                                            <span>
                                                <span className="capitalize">
                                                    {b.class ? day(b.class.starts_at) : ''}
                                                </span>{' '}
                                                · {b.class ? time(b.class.starts_at) : ''} · {b.class?.class_type?.name}
                                            </span>
                                            <span className="flex gap-1">
                                                {b.forced && <Badge tone="warn">Forcé</Badge>}
                                                {b.status !== 'booked' ? (
                                                    <Badge tone={statusTone[b.status]}>
                                                        {
                                                            {
                                                                waitlist: 'Attente',
                                                                cancelled: 'Annulé',
                                                                late_cancel: 'Annul. tardive',
                                                                booked: '',
                                                            }[b.status]
                                                        }
                                                    </Badge>
                                                ) : b.attendance ? (
                                                    <Badge tone={statusTone[b.attendance]}>
                                                        {b.attendance === 'present' ? 'Présent' : 'Absent'}
                                                    </Badge>
                                                ) : (
                                                    <Badge tone="info">Inscrit</Badge>
                                                )}
                                            </span>
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {tab === 'performances' && (
                            <div className="space-y-3 p-4">
                                <div className="flex justify-end">
                                    <button className="btn btn-sm btn-primary" onClick={() => setDialog('performance')}>
                                        <Icon name="plus" className="size-4" /> Noter une performance
                                    </button>
                                </div>
                                <PerformanceBoard
                                    performances={performances}
                                    entries={(p) =>
                                        p.entered_by && p.entered_by_id !== p.user_id
                                            ? `noté par ${p.entered_by.first_name}`
                                            : "noté par l'adhérent"
                                    }
                                    onDelete={(p) => deletePerformance(`/performances/${p.id}`, () => {})}
                                />
                            </div>
                        )}
                        {tab === 'purchases' && (
                            <ul className="divide-y divide-line text-sm">
                                {purchases.length === 0 && <Empty>Aucun achat à la boutique.</Empty>}
                                {purchases.map((s) => (
                                    <li
                                        key={s.id}
                                        className={`flex flex-wrap items-center justify-between gap-2 px-4 py-2.5 ${s.status === 'cancelled' ? 'opacity-50' : ''}`}
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate">
                                                {(s.items ?? []).map((i) => `${i.quantity}× ${i.name}`).join(', ')}
                                            </span>
                                            <span className="text-xs text-muted">
                                                {date(s.created_at)} · vente n°{s.id} ·{' '}
                                                {saleMethodLabel(s.payment_method)}
                                            </span>
                                        </span>
                                        <span className="flex items-center gap-2">
                                            <span className="font-semibold">{euros(s.total_cents)}</span>
                                            {s.status === 'cancelled' ? (
                                                <Badge>Annulée</Badge>
                                            ) : (
                                                s.payment && (
                                                    <Badge tone={statusTone[s.payment.status]}>
                                                        {paymentStatusLabel[s.payment.status]}
                                                    </Badge>
                                                )
                                            )}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {tab === 'payments' && (
                            <ul className="divide-y divide-line text-sm">
                                {payments.length === 0 && <Empty>Aucun paiement.</Empty>}
                                {payments.map((p) => (
                                    <li
                                        key={p.id}
                                        className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5"
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate">{p.label}</span>
                                            <span className="text-xs text-muted">
                                                {p.paid_at
                                                    ? `payé le ${date(p.paid_at)}`
                                                    : p.due_date
                                                      ? `échéance ${date(p.due_date)}`
                                                      : date(p.created_at)}{' '}
                                                · {methodLabel[p.method] ?? p.method}
                                                {p.failure_reason && (
                                                    <span className="text-danger"> · {p.failure_reason}</span>
                                                )}
                                            </span>
                                            <InvoiceLinks payment={p} />
                                        </span>
                                        <span className="flex items-center gap-2">
                                            <span className="font-semibold">{euros(p.amount_cents)}</span>
                                            <Badge tone={statusTone[p.status]}>
                                                {p.status === 'pending' && p.provider_ref
                                                    ? 'Prélèvement en cours'
                                                    : paymentStatusLabel[p.status]}
                                            </Badge>
                                            {isAdmin &&
                                                ((p.status === 'pending' && !p.provider_ref) ||
                                                    p.status === 'failed') && <CollectPayment payment={p} />}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {tab === 'emails' && (
                            <ul className="divide-y divide-line text-sm">
                                {emails.length === 0 && <Empty>Aucun e-mail envoyé.</Empty>}
                                {emails.map((e) => (
                                    <li key={e.id} className="px-4 py-2.5">
                                        <details>
                                            <summary className="flex cursor-pointer items-center justify-between gap-2">
                                                <span className="truncate">{e.subject}</span>
                                                <span className="flex shrink-0 items-center gap-2 text-xs text-muted">
                                                    {dateTime(e.created_at)}{' '}
                                                    <Badge tone={statusTone[e.status]}>
                                                        {e.status === 'sent'
                                                            ? 'Envoyé'
                                                            : e.status === 'failed'
                                                              ? 'Échec'
                                                              : 'En file'}
                                                    </Badge>
                                                </span>
                                            </summary>
                                            <p className="mt-2 rounded-lg bg-surface-2 p-3 text-xs whitespace-pre-line text-muted">
                                                {e.body}
                                            </p>
                                        </details>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {tab === 'history' && <HistoryList logs={history} />}
                    </section>
                </div>

                <div className="space-y-5">
                    {has('member_notes') && <MemberNotes memberId={member.id} notes={notes} />}
                    {has('tasks') && <MemberTasks member={member} tasks={tasks} staff={staff} />}
                    {has('no_shows') && <NoShowList noShows={noShows} penalties={penalties} />}
                    <Card title="Coordonnées">
                        <dl className="space-y-2 text-sm">
                            <Row
                                label="Adresse"
                                value={[member.address, [member.zip, member.city].filter(Boolean).join(' ')]
                                    .filter(Boolean)
                                    .join(', ')}
                            />
                            <Row label="Naissance" value={member.birthdate ? date(member.birthdate) : ''} />
                            <Row label="Urgence" value={member.emergency_contact} />
                            <Row
                                label="Certificat médical"
                                value={
                                    member.medical_certificate_until ? (
                                        <span className={certExpired ? 'text-danger' : ''}>
                                            {date(member.medical_certificate_until)}
                                            {certExpired && ' (expiré)'}
                                        </span>
                                    ) : (
                                        <span className="text-warn">Non fourni</span>
                                    )
                                }
                            />
                            <Row label="Source" value={member.source} />
                            <Row
                                label="Dernière connexion"
                                value={member.last_login_at ? relative(member.last_login_at) : 'Jamais'}
                            />
                        </dl>
                        {member.notes && (
                            <p className="mt-3 rounded-lg bg-surface-2 p-3 text-sm whitespace-pre-line">
                                {member.notes}
                            </p>
                        )}
                    </Card>
                    {isAdmin && (
                        <Card
                            title="Prélèvement SEPA"
                            actions={
                                isAdmin && (
                                    <button className="btn btn-sm" onClick={() => setDialog('iban')}>
                                        {member.iban_last4 ? 'Modifier' : 'Saisir'}
                                    </button>
                                )
                            }
                        >
                            {member.iban_last4 ? (
                                <dl className="space-y-2 text-sm">
                                    <Row
                                        label="IBAN"
                                        value={<span className="font-mono">•••• •••• {member.iban_last4}</span>}
                                    />
                                    <Row label="Titulaire" value={member.iban_holder} />
                                    <Row label="BIC" value={member.bic} />
                                    <Row
                                        label="Mandat signé"
                                        value={member.sepa_mandate_at ? dateTime(member.sepa_mandate_at) : ''}
                                    />
                                    {member.payment_customer_ref && (
                                        <Row
                                            label={`Client ${member.payment_provider}`}
                                            value={<span className="font-mono text-xs">{member.payment_customer_ref}</span>}
                                        />
                                    )}
                                </dl>
                            ) : (
                                <p className="text-sm text-muted">Aucun IBAN enregistré.</p>
                            )}
                        </Card>
                    )}
                </div>
            </div>

            <Modal open={dialog === 'edit'} onClose={close} title="Modifier la fiche" wide>
                {dialog === 'edit' && <MemberForm member={member} onDone={close} />}
            </Modal>
            <Modal open={dialog === 'iban'} onClose={close} title="Mandat SEPA">
                {dialog === 'iban' && <IbanForm member={member} onDone={close} />}
            </Modal>
            <Modal open={dialog === 'email'} onClose={close} title={`Écrire à ${member.first_name}`}>
                {dialog === 'email' && <EmailForm member={member} onDone={close} />}
            </Modal>
            <Modal
                open={dialog === 'performance'}
                onClose={close}
                title={`Noter une performance de ${member.first_name}`}
            >
                {dialog === 'performance' && (
                    <PerformanceForm
                        exercises={exercises}
                        url={`/adherents/${member.id}/performances`}
                        onDone={close}
                    />
                )}
            </Modal>
            <Modal open={dialog === 'subscribe'} onClose={close} title="Ajouter une formule">
                {dialog === 'subscribe' && (
                    <SubscribeForm
                        member={member}
                        offers={offers}
                        online={online}
                        returning={subscriptions.length > 0}
                        onDone={close}
                    />
                )}
            </Modal>
            <Modal
                open={!!dialog && typeof dialog === 'object' && 'pause' in dialog}
                onClose={close}
                title="Mettre en pause"
            >
                {dialog && typeof dialog === 'object' && 'pause' in dialog && (
                    <PauseForm sub={dialog.pause} onDone={close} />
                )}
            </Modal>
            <Modal open={!!dialog && typeof dialog === 'object' && 'cancel' in dialog} onClose={close} title="Résilier">
                {dialog && typeof dialog === 'object' && 'cancel' in dialog && (
                    <CancelForm sub={dialog.cancel} onDone={close} />
                )}
            </Modal>
            <Modal
                open={!!dialog && typeof dialog === 'object' && 'change' in dialog}
                onClose={close}
                title="Modifier la formule"
            >
                {dialog && typeof dialog === 'object' && 'change' in dialog && (
                    <ChangeForm sub={dialog.change} onDone={close} />
                )}
            </Modal>
        </AppLayout>
    );
}

function Row({ label, value }: { label: string; value: React.ReactNode }) {
    return (
        <div className="flex justify-between gap-3">
            <dt className="text-muted">{label}</dt>
            <dd className="text-right">{value || <span className="text-faint">—</span>}</dd>
        </div>
    );
}

function IbanForm({ member, onDone }: { member: User; onDone: () => void }) {
    const form = useForm({
        iban: '',
        bic: member.bic,
        holder: member.iban_holder || `${member.first_name} ${member.last_name}`,
    });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/adherents/${member.id}/iban`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <Field
                label="IBAN"
                error={form.errors.iban}
                hint="Vérifié (clé de contrôle) puis stocké chiffré. Seuls les 4 derniers chiffres restent visibles."
            >
                <input
                    className="field font-mono"
                    value={form.data.iban}
                    onChange={(e) => form.setData('iban', e.target.value)}
                    placeholder="FR76 3000 6000 0112 3456 7890 189"
                    required
                    autoFocus
                />
            </Field>
            <Field label="BIC (optionnel)" error={form.errors.bic}>
                <input
                    className="field font-mono"
                    value={form.data.bic}
                    onChange={(e) => form.setData('bic', e.target.value)}
                />
            </Field>
            <Field label="Titulaire du compte" error={form.errors.holder}>
                <input
                    className="field"
                    value={form.data.holder}
                    onChange={(e) => form.setData('holder', e.target.value)}
                    required
                />
            </Field>
            <p className="text-xs text-muted">
                En enregistrant, tu confirmes que l'adhérent a signé le mandat de prélèvement SEPA.
            </p>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer le mandat
                </button>
            </div>
        </form>
    );
}

function EmailForm({ member, onDone }: { member: User; onDone: () => void }) {
    const form = useForm({ subject: '', message: '' });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/adherents/${member.id}/emails`, {
                    preserveScroll: true,
                    onSuccess: (page) => !page.flash.error && onDone(),
                });
            }}
            className="space-y-3"
        >
            <Field label="Objet" error={form.errors.subject}>
                <input
                    className="field"
                    value={form.data.subject}
                    onChange={(e) => form.setData('subject', e.target.value)}
                    required
                    autoFocus
                />
            </Field>
            <Field
                label="Message"
                error={form.errors.message}
                hint={`Commence par « Bonjour ${member.first_name}, » automatiquement.`}
            >
                <textarea
                    className="field"
                    rows={6}
                    value={form.data.message}
                    onChange={(e) => form.setData('message', e.target.value)}
                    required
                />
            </Field>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    <Icon name="send" className="size-4" /> Envoyer
                </button>
            </div>
        </form>
    );
}

function SubscribeForm({
    member,
    offers,
    online,
    returning,
    onDone,
}: {
    member: User;
    offers: Offer[];
    online: SharedProps['online_payments'];
    returning: boolean;
    onDone: () => void;
}) {
    const current = offers.filter((o) => o.active);
    // Registration fees are a desk decision: suggested for a first subscription, never imposed.
    const feeFor = (o?: Offer) => (returning ? 0 : (o?.registration_fee_cents ?? 0));
    const former = offers.filter((o) => !o.active);
    const form = useForm({
        offer_id: current[0]?.id ?? 0,
        start_date: todayISO(),
        payment_method: member.iban_last4 ? 'sepa' : 'card',
        price_cents: current[0]?.price_cents ?? 0,
        registration_fee_cents: feeFor(current[0]),
        paid_now: false,
        send_link: true,
        notes: '',
        promo_code: '',
    });
    const offer = offers.find((o) => o.id === form.data.offer_id);
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/adherents/${member.id}/abonnements`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Formule" error={form.errors.offer_id} className="col-span-2">
                <select
                    className="field"
                    value={form.data.offer_id}
                    onChange={(e) => {
                        const o = offers.find((x) => x.id === Number(e.target.value));
                        form.setData((d) => ({
                            ...d,
                            offer_id: Number(e.target.value),
                            price_cents: o?.price_cents ?? 0,
                            registration_fee_cents: feeFor(o),
                            payment_method: o?.price_cents === 0 ? 'free' : d.payment_method,
                        }));
                    }}
                >
                    {current.map((o) => (
                        <option key={o.id} value={o.id}>
                            {o.name} — {euros(o.price_cents)} ({offerKindLabel[o.kind]})
                        </option>
                    ))}
                    {former.length > 0 && (
                        <optgroup label="Anciennes formules (tarif spécial)">
                            {former.map((o) => (
                                <option key={o.id} value={o.id}>
                                    {o.name} — {euros(o.price_cents)} ({offerKindLabel[o.kind]})
                                </option>
                            ))}
                        </optgroup>
                    )}
                </select>
            </Field>
            {offer && !offer.active && (
                <p className="col-span-2 text-xs text-warn">
                    Formule plus proposée : l'adhérent l'aura à titre spécial, avec ses règles et son tarif d'origine.
                </p>
            )}
            {offer && (
                <p className="col-span-2 rounded-lg bg-surface-2 p-3 text-xs text-muted">
                    {offer.description || offerKindLabel[offer.kind]}
                    {offer.registration_fee_cents > 0 &&
                        ` · frais d'inscription ${euros(offer.registration_fee_cents)}`}
                    {offer.commitment_months > 0 && ` · engagement ${offer.commitment_months} mois`}
                    {bookingRules(offer).map((r) => ` · ${r}`)}
                    {offer.sessions_count && ` · ${offer.sessions_count} séance(s)`}
                    {offer.validity_days && ` · valable ${offer.validity_days} jours`}
                </p>
            )}
            <Field label="Début" error={form.errors.start_date}>
                <input
                    type="date"
                    className="field"
                    value={form.data.start_date}
                    onChange={(e) => form.setData('start_date', e.target.value)}
                />
            </Field>
            <Field label="Prix (€)" error={form.errors.price_cents} hint="Modifiable pour un tarif négocié">
                <input
                    type="number"
                    step="0.01"
                    min="0"
                    className="field"
                    value={form.data.price_cents / 100}
                    onChange={(e) => form.setData('price_cents', Math.round(Number(e.target.value) * 100))}
                />
            </Field>
            <Field
                label="Frais d'inscription (€)"
                error={form.errors.registration_fee_cents}
                hint={
                    offer && offer.registration_fee_cents > 0
                        ? `Formule : ${euros(offer.registration_fee_cents)}. 0 pour les offrir.`
                        : 'À la discrétion de la box'
                }
            >
                <input
                    type="number"
                    step="0.01"
                    min="0"
                    className="field"
                    value={form.data.registration_fee_cents / 100}
                    onChange={(e) => form.setData('registration_fee_cents', Math.round(Number(e.target.value) * 100))}
                />
            </Field>
            <Field
                label="Code promo"
                error={form.errors.promo_code}
                hint="Réduction sur le premier paiement, hors frais d'inscription"
                className="col-span-2"
            >
                <input
                    className="field uppercase"
                    value={form.data.promo_code}
                    onChange={(e) => form.setData('promo_code', e.target.value.toUpperCase())}
                    maxLength={40}
                />
            </Field>
            <Field label="Paiement" error={form.errors.payment_method} className="col-span-2">
                <select
                    className="field"
                    value={form.data.payment_method}
                    onChange={(e) => form.setData('payment_method', e.target.value)}
                >
                    {['sepa', 'online', 'card', 'cash', 'transfer', 'check', 'free'].map((m) => (
                        <option key={m} value={m}>
                            {methodLabel[m]}
                            {m === 'sepa' && !member.iban_last4 ? ' (IBAN à saisir)' : ''}
                        </option>
                    ))}
                </select>
                {form.data.payment_method === 'sepa' && !member.iban_last4 && (
                    <p className="mt-1 text-xs text-warn">
                        Aucun IBAN sur sa fiche : les prélèvements attendront qu'il soit saisi (carte « Prélèvement SEPA »).
                    </p>
                )}
            </Field>
            {form.data.payment_method === 'online' ? (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.send_link}
                        onChange={(e) => form.setData('send_link', e.target.checked)}
                        className="accent-volt-text"
                    />
                    Envoyer le lien de paiement{' '}
                    {online.enabled ? online.label : '(mode démo, aucun prestataire configuré)'} par e-mail
                </label>
            ) : (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.paid_now}
                        onChange={(e) => form.setData('paid_now', e.target.checked)}
                        className="accent-volt-text"
                    />
                    Premier paiement déjà encaissé
                </label>
            )}
            <Field label="Note" className="col-span-2">
                <input
                    className="field"
                    value={form.data.notes}
                    onChange={(e) => form.setData('notes', e.target.value)}
                    placeholder="ex. tarif étudiant"
                />
            </Field>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Ajouter la formule
                </button>
            </div>
        </form>
    );
}

function PauseForm({ sub, onDone }: { sub: Subscription; onDone: () => void }) {
    const form = useForm({ from: todayISO(), until: '' });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/abonnements/${sub.id}/pause`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <p className="col-span-2 text-sm text-muted">Blessure, vacances… La date de fin est repoussée d'autant.</p>
            <Field label="Du" error={form.errors.from}>
                <input
                    type="date"
                    className="field"
                    value={form.data.from}
                    onChange={(e) => form.setData('from', e.target.value)}
                />
            </Field>
            <Field label="Au" error={form.errors.until}>
                <input
                    type="date"
                    className="field"
                    value={form.data.until}
                    onChange={(e) => form.setData('until', e.target.value)}
                    required
                />
            </Field>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Mettre en pause
                </button>
            </div>
        </form>
    );
}

function CancelForm({ sub, onDone }: { sub: Subscription; onDone: () => void }) {
    const committed =
        sub.commitment_until && sub.commitment_until.slice(0, 10) > todayISO()
            ? sub.commitment_until.slice(0, 10)
            : null;
    const form = useForm({ end_date: committed ?? todayISO(), break_commitment: false });
    const early = !!committed && form.data.end_date < committed;
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/abonnements/${sub.id}/resiliation`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            {committed && (
                <p className="rounded-lg bg-warn/10 p-3 text-sm text-warn">Engagement jusqu'au {date(committed)}.</p>
            )}
            <Field label="Dernier jour" error={form.errors.end_date}>
                <input
                    type="date"
                    className="field"
                    value={form.data.end_date}
                    onChange={(e) => form.setData('end_date', e.target.value)}
                />
            </Field>
            {early && (
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.break_commitment}
                        onChange={(e) => form.setData('break_commitment', e.target.checked)}
                        className="accent-volt-text"
                    />
                    Mettre fin à l'engagement avant son terme
                </label>
            )}
            {sub.provider_subscription_ref && (
                <p className="text-xs text-muted">
                    Le prestataire de paiement continue de prélever jusqu'à ce dernier jour, puis arrête l'abonnement.
                </p>
            )}
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Résilier
                </button>
            </div>
        </form>
    );
}

function ChangeForm({ sub, onDone }: { sub: Subscription; onDone: () => void }) {
    const form = useForm({
        price_cents: sub.price_cents,
        end_date: sub.end_date?.slice(0, 10) ?? '',
        commitment_until: sub.commitment_until?.slice(0, 10) ?? '',
        sessions_left: sub.sessions_left,
        payment_method: sub.payment_method,
        notes: sub.notes,
    });
    // The provider keeps charging what it was given: its price, method and end are changed by cancelling...
    const billed = !!sub.provider_subscription_ref;
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({
                    ...d,
                    end_date: d.end_date || null,
                    commitment_until: d.commitment_until || null,
                }));
                form.put(`/abonnements/${sub.id}`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            {billed && (
                <p className="col-span-2 rounded-lg bg-surface-2 p-3 text-xs text-muted">
                    Prélevé chaque mois en ligne : le prix, le paiement et la fin ne changent pas ici. Pour les changer,
                    résilie l'abonnement puis ajoute la formule voulue.
                </p>
            )}
            <Field label="Prix (€)" error={form.errors.price_cents}>
                <input
                    type="number"
                    step="0.01"
                    className="field"
                    disabled={billed}
                    value={form.data.price_cents / 100}
                    onChange={(e) => form.setData('price_cents', Math.round(Number(e.target.value) * 100))}
                />
            </Field>
            <Field label="Séances restantes" error={form.errors.sessions_left}>
                <input
                    type="number"
                    className="field"
                    value={form.data.sessions_left ?? ''}
                    onChange={(e) =>
                        form.setData('sessions_left', e.target.value === '' ? null : Number(e.target.value))
                    }
                    placeholder="illimité"
                />
            </Field>
            <Field label="Fin" error={form.errors.end_date}>
                <input
                    type="date"
                    className="field"
                    disabled={billed}
                    value={form.data.end_date}
                    onChange={(e) => form.setData('end_date', e.target.value)}
                />
            </Field>
            <Field label="Engagement jusqu'au" error={form.errors.commitment_until}>
                <input
                    type="date"
                    className="field"
                    value={form.data.commitment_until}
                    onChange={(e) => form.setData('commitment_until', e.target.value)}
                />
            </Field>
            <Field label="Paiement" className="col-span-2">
                <select
                    className="field"
                    disabled={billed}
                    value={form.data.payment_method}
                    onChange={(e) => form.setData('payment_method', e.target.value)}
                >
                    {['sepa', 'online', 'card', 'cash', 'transfer', 'check', 'free'].map((m) => (
                        <option key={m} value={m}>
                            {methodLabel[m]}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Note" className="col-span-2">
                <input
                    className="field"
                    value={form.data.notes}
                    onChange={(e) => form.setData('notes', e.target.value)}
                />
            </Field>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
