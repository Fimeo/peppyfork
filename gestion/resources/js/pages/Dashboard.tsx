import { Link, usePage } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import { euros, fullName, hours, longDay, relative, time, date } from '@/lib/format';
import type { AuditLog, ClassSession, CoachHours, Product, SharedProps, Subscription } from '@/lib/types';
import { Badge, Card, Empty, Icon, PageHeader, Stat } from '@/lib/ui';

interface Stats {
    active_members: number;
    new_members: number;
    revenue_month: number;
    revenue_last_month: number;
    pending_amount: number;
    pending_count: number;
    failed_count: number;
    fill_rate_week: number;
    visits_week: number;
    inactive_members: number;
    shop_month: number;
    mrr: number;
    departures: number;
}

interface Props {
    today: ClassSession[];
    now: string;
    stats?: Stats;
    expiring?: Subscription[];
    lowStock?: Product[];
    activity?: AuditLog[];
    hours?: CoachHours[];
}

export default function Dashboard({ today, now, stats, expiring, lowStock, activity, hours: coachHours }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user!;
    return (
        <AppLayout title="Tableau de bord">
            <PageHeader title={`Salut ${user.first_name}`} subtitle={<span className="capitalize">{longDay(now)}</span>} />

            {stats && (
                <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-5">
                    <Stat label="Adhérents actifs" value={stats.active_members} hint={`+${stats.new_members} ce mois-ci`} tone="volt" />
                    <Stat
                        label="Encaissé ce mois"
                        value={euros(stats.revenue_month)}
                        hint={`dont boutique ${euros(stats.shop_month)} · mois dernier ${euros(stats.revenue_last_month)}`}
                    />
                    <Stat label="Remplissage semaine" value={`${stats.fill_rate_week} %`} hint={`${stats.visits_week} réservations`} />
                    <Link href="/paiements?status=failed">
                        <Stat
                            label="Impayés / à encaisser"
                            value={stats.failed_count}
                            tone={stats.failed_count ? 'danger' : undefined}
                            hint={`${stats.pending_count} en attente · ${euros(stats.pending_amount)}`}
                        />
                    </Link>
                    <Link href="/statistiques" className="col-span-2 lg:col-span-1">
                        <Stat
                            label="MRR"
                            value={euros(stats.mrr)}
                            hint={`${stats.departures} départ(s) prévu(s) sous 30 j · statistiques →`}
                        />
                    </Link>
                </div>
            )}

            {coachHours && coachHours[0] && (
                <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                    <Stat label="Heures ce mois" value={hours(coachHours[0].total_minutes)} tone="volt" />
                    <Stat label="Cours donnés" value={coachHours[0].classes} />
                    <Stat label="Participants" value={coachHours[0].attendees} />
                    <Stat label="Remplissage moyen" value={`${coachHours[0].average_fill_pc} %`} />
                </div>
            )}

            <div className="grid gap-5 lg:grid-cols-3">
                <Card title="Cours du jour" className="lg:col-span-2" padded={false} actions={<Link href="/planning" className="text-xs font-semibold text-volt">Planning →</Link>}>
                    {today.length === 0 ? (
                        <Empty>Aucun cours aujourd'hui.</Empty>
                    ) : (
                        <ul className="divide-y divide-line">
                            {today.map((c) => {
                                const count = c.bookings_count ?? 0;
                                const pct = Math.min(100, Math.round((count / Math.max(1, c.capacity)) * 100));
                                const past = new Date(c.ends_at) < new Date(now);
                                return (
                                    <li key={c.id}>
                                        <Link href={`/cours/${c.id}`} className={`flex items-center gap-4 px-4 py-3 hover:bg-surface-2 ${past ? 'opacity-50' : ''}`}>
                                            <div className="h-display w-14 text-2xl">{time(c.starts_at)}</div>
                                            <span className="h-10 w-1 rounded-full" style={{ background: c.class_type?.color }} />
                                            <div className="min-w-0 flex-1">
                                                <div className="truncate font-semibold">
                                                    {c.title || c.class_type?.name} {c.cancelled_at && <Badge tone="danger">Annulé</Badge>}
                                                </div>
                                                <div className="text-xs text-muted">{c.coach ? fullName(c.coach) : 'Sans coach'}</div>
                                            </div>
                                            <div className="w-28 text-right">
                                                <div className={`text-sm font-semibold ${count >= c.capacity ? 'text-volt' : ''}`}>
                                                    {count}/{c.capacity}
                                                </div>
                                                <div className="mt-1 h-1.5 rounded-full bg-surface-3">
                                                    <div className="h-1.5 rounded-full bg-volt" style={{ width: `${pct}%` }} />
                                                </div>
                                            </div>
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </Card>

                <div className="space-y-5">
                    {stats && (
                        <Card title="À relancer">
                            <div className="flex items-center justify-between gap-3">
                                <div>
                                    <div className="h-display text-4xl text-warn">{stats.inactive_members}</div>
                                    <div className="text-xs text-muted">adhérents actifs sans venir depuis 14 jours</div>
                                </div>
                                <Link href="/relances" className="btn btn-sm">
                                    <Icon name="send" className="size-4" /> Relances
                                </Link>
                            </div>
                        </Card>
                    )}
                    {expiring && (
                        <Card title="Fins d'abonnement (14 j)" padded={false}>
                            {expiring.length === 0 ? (
                                <Empty>Rien à signaler.</Empty>
                            ) : (
                                <ul className="divide-y divide-line text-sm">
                                    {expiring.map((s) => (
                                        <li key={s.id}>
                                            <Link href={`/adherents/${s.user_id}`} className="flex items-center justify-between gap-2 px-4 py-2.5 hover:bg-surface-2">
                                                <span className="truncate">
                                                    {fullName(s.user)} <span className="text-muted">· {s.offer?.name}</span>
                                                </span>
                                                <Badge tone="warn">{date(s.end_date)}</Badge>
                                            </Link>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Card>
                    )}
                    {lowStock && lowStock.length > 0 && (
                        <Card title="Stock bas" padded={false}>
                            <ul className="divide-y divide-line text-sm">
                                {lowStock.map((p) => (
                                    <li key={p.id} className="flex justify-between px-4 py-2.5">
                                        <span>{p.name}</span>
                                        <Badge tone={p.stock <= 0 ? 'danger' : 'warn'}>{p.stock} restant(s)</Badge>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}
                </div>
            </div>

            {activity && (
                <Card title="Dernières modifications" className="mt-5" padded={false} actions={<Link href="/historique" className="text-xs font-semibold text-volt">Historique →</Link>}>
                    {activity.length === 0 ? (
                        <Empty>Aucune modification pour l'instant.</Empty>
                    ) : (
                        <ul className="divide-y divide-line text-sm">
                            {activity.map((a) => (
                                <li key={a.id} className="flex items-center justify-between gap-3 px-4 py-2.5">
                                    <span className="min-w-0 truncate">
                                        <span className="font-semibold">{a.actor ? fullName(a.actor) : 'Système'}</span> <span className="text-muted">{a.summary}</span>
                                    </span>
                                    <span className="shrink-0 text-xs text-faint">{relative(a.created_at)}</span>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            )}
        </AppLayout>
    );
}
