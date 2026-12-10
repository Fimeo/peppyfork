import { Link, usePage } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import { useFeatures } from '@/lib/features';
import { euros, fullName, hours, longDay, relative, time, date } from '@/lib/format';
import type { AuditLog, ClassSession, CoachHours, Payment, Product, SharedProps, Subscription } from '@/lib/types';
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

interface Alert {
    name: string;
    body: string;
}

interface DueTask {
    id: number;
    title: string;
    due_on: string | null;
    member?: { first_name: string; last_name: string };
}

interface FollowUp {
    id: number;
    first_name: string;
    last_name: string;
    status: string;
    next_follow_up: string;
}

interface Props {
    today: ClassSession[];
    now: string;
    alerts: Record<number, Alert[]>;
    tasks: DueTask[];
    stats?: Stats;
    failed?: Payment[];
    followUps?: FollowUp[];
    expiring?: Subscription[];
    lowStock?: Product[];
    activity?: AuditLog[];
    hours?: CoachHours[];
}

function daysSince(iso: string | null, now: string) {
    if (!iso) return null;
    return Math.max(0, Math.floor((new Date(now).getTime() - new Date(iso).getTime()) / 86_400_000));
}

// Todo is one line of the "À traiter" column: a coloured mark, what it is, and where to act on it.
function Todo({ tone, title, detail, href, action }: { tone: string; title: string; detail: string; href: string; action: string }) {
    return (
        <li className="flex items-center gap-3 px-4 py-3">
            <span className={`size-2.5 shrink-0 rounded-full ${tone}`} aria-hidden="true" />
            <div className="min-w-0 flex-1">
                <div className="font-semibold">{title}</div>
                <div className="truncate text-xs text-muted">{detail}</div>
            </div>
            <Link href={href} className="shrink-0 text-sm font-semibold text-volt-text">
                {action}
            </Link>
        </li>
    );
}

export default function Dashboard({ today, now, alerts, tasks, stats, failed, followUps, expiring, lowStock, activity, hours: coachHours }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user!;
    const has = useFeatures();
    const nowDate = new Date(now);
    const todos = [
        failed && failed.length > 0 && (
            <Todo
                key="failed"
                tone="bg-danger"
                title={`${failed.length} paiement${failed.length > 1 ? 's' : ''} refusé${failed.length > 1 ? 's' : ''}`}
                detail={failed
                    .slice(0, 2)
                    .map((p) => `${p.user ? fullName(p.user) : p.label} à J+${daysSince(p.failed_at, now) ?? 0}`)
                    .join(', ')}
                href="/paiements?status=failed"
                action="Encaisser"
            />
        ),
        tasks.length > 0 && (
            <Todo
                key="tasks"
                tone="bg-warn"
                title={tasks.length > 1 ? `${tasks.length} tâches pour toi` : '1 tâche pour toi'}
                detail={tasks[0].title + (tasks[0].due_on ? ` · ${date(tasks[0].due_on)}` : '')}
                href="/taches"
                action="Voir"
            />
        ),
        followUps && followUps.length > 0 && (
            <Todo
                key="prospects"
                tone="bg-info"
                title={`${followUps.length} prospect${followUps.length > 1 ? 's' : ''} à relancer`}
                detail={followUps.map((p) => `${p.first_name} ${p.last_name}`).join(', ')}
                href="/prospects"
                action="Voir"
            />
        ),
        stats && stats.inactive_members > 0 && has('reminders') && (
            <Todo
                key="inactive"
                tone="bg-faint"
                title={`${stats.inactive_members} adhérent${stats.inactive_members > 1 ? 's' : ''} absent${stats.inactive_members > 1 ? 's' : ''} depuis 14 jours`}
                detail="Abonnés qui ne sont pas venus"
                href="/relances"
                action="Relancer"
            />
        ),
        expiring && expiring.length > 0 && (
            <Todo
                key="expiring"
                tone="bg-faint"
                title={`${expiring.length} formule${expiring.length > 1 ? 's' : ''} se termine${expiring.length > 1 ? 'nt' : ''}`}
                detail={expiring
                    .slice(0, 2)
                    .map((s) => `${fullName(s.user)} le ${date(s.end_date)}`)
                    .join(', ')}
                href={`/adherents/${expiring[0].user_id}`}
                action="Voir"
            />
        ),
        lowStock && lowStock.length > 0 && (
            <Todo
                key="stock"
                tone="bg-faint"
                title="Stock bas"
                detail={lowStock.map((p) => `${p.name} : ${p.stock}`).join(', ')}
                href="/boutique"
                action="Voir"
            />
        ),
    ].filter(Boolean);

    return (
        <AppLayout title="Aujourd'hui">
            <PageHeader
                title="Aujourd'hui à la box"
                subtitle={
                    <span>
                        <span className="capitalize">{longDay(now)}</span> · salut {user.first_name}
                    </span>
                }
                actions={
                    <>
                        <Link href="/planning" className="btn">
                            Inscrire à un cours
                        </Link>
                        <Link href="/adherents?nouveau=1" className="btn btn-primary">
                            <Icon name="plus" className="size-4" /> Nouvel adhérent
                        </Link>
                    </>
                }
            />

            {stats && (
                <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                    <Stat label="Adhérents actifs" value={stats.active_members} hint={`+${stats.new_members} ce mois-ci`} />
                    {has('statistics') ? (
                        <Link href="/statistiques">
                            <Stat label="Revenu récurrent" value={euros(stats.mrr)} hint={`${stats.departures} départ(s) prévu(s) sous 30 j`} />
                        </Link>
                    ) : (
                        <Stat label="Revenu récurrent" value={euros(stats.mrr)} hint={`${stats.departures} départ(s) prévu(s) sous 30 j`} />
                    )}
                    <Stat label="Remplissage semaine" value={`${stats.fill_rate_week} %`} hint={`${stats.visits_week} réservations`} />
                    <Link href="/paiements?status=pending">
                        <Stat
                            label="À encaisser"
                            value={euros(stats.pending_amount)}
                            tone={stats.failed_count ? 'warn' : undefined}
                            hint={`${stats.pending_count} en attente${stats.failed_count ? `, ${stats.failed_count} refusé(s)` : ''}`}
                        />
                    </Link>
                </div>
            )}

            {coachHours && coachHours[0] && (
                <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                    <Stat label="Heures ce mois" value={hours(coachHours[0].total_minutes)} />
                    <Stat label="Cours donnés" value={coachHours[0].classes} />
                    <Stat label="Participants" value={coachHours[0].attendees} />
                    <Stat label="Remplissage moyen" value={`${coachHours[0].average_fill_pc} %`} />
                </div>
            )}

            <div className="grid grid-cols-1 gap-5 lg:grid-cols-5">
                <Card
                    title="Cours du jour"
                    className="lg:col-span-3"
                    padded={false}
                    actions={
                        <Link href="/planning" className="text-xs font-semibold text-volt-text">
                            Planning →
                        </Link>
                    }
                >
                    {today.length === 0 ? (
                        <Empty>Aucun cours aujourd'hui.</Empty>
                    ) : (
                        <ul className="divide-y divide-line">
                            {today.map((c) => {
                                const count = c.bookings_count ?? 0;
                                const pct = Math.min(100, Math.round((count / Math.max(1, c.capacity)) * 100));
                                const past = new Date(c.ends_at) < nowDate;
                                const running = !past && new Date(c.starts_at) <= nowDate;
                                const full = count >= c.capacity;
                                const classAlerts = alerts[c.id] ?? [];
                                return (
                                    <li key={c.id}>
                                        <Link
                                            href={`/cours/${c.id}`}
                                            className={`grid grid-cols-[3.5rem_minmax(0,1fr)_7rem] items-center gap-4 px-4 py-3 hover:bg-surface-2 ${past ? 'opacity-60' : ''} ${running ? 'bg-volt/10' : ''}`}
                                        >
                                            <div className={`h-display text-2xl ${running ? 'text-volt-text' : ''}`}>{time(c.starts_at)}</div>
                                            <div className="min-w-0 space-y-1">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="size-2.5 rounded-full" style={{ background: c.class_type?.color }} aria-hidden="true" />
                                                    <span className="truncate font-semibold">{c.title || c.class_type?.name}</span>
                                                    {c.cancelled_at && <Badge tone="danger">Annulé</Badge>}
                                                    {running && <Badge tone="volt">En cours</Badge>}
                                                    {!c.cancelled_at && !past && full && <Badge tone="danger">Complet</Badge>}
                                                </div>
                                                <div className="text-xs text-muted">
                                                    {c.coach ? fullName(c.coach) : 'Sans coach'}
                                                    {past && ' · terminé'}
                                                </div>
                                                {classAlerts.map((a, i) => (
                                                    <div
                                                        key={i}
                                                        className="flex w-fit max-w-full items-center gap-2 rounded-lg bg-[#fdf3df] py-1 pr-2.5 pl-1 text-xs text-[#5a3a00]"
                                                    >
                                                        <span className="flex size-4.5 shrink-0 items-center justify-center rounded-full bg-[#e9a23b] text-[11px] font-bold text-white" aria-hidden="true">
                                                            !
                                                        </span>
                                                        <span className="truncate">
                                                            {a.name} · {a.body}
                                                        </span>
                                                    </div>
                                                ))}
                                            </div>
                                            <div className="text-right">
                                                <div className="text-sm font-semibold">
                                                    {count}/{c.capacity}
                                                </div>
                                                <div className="mt-1 h-1.5 rounded-full bg-surface-3">
                                                    <div
                                                        className={`h-1.5 rounded-full ${full ? 'bg-danger' : past ? 'bg-faint' : 'bg-volt-text'}`}
                                                        style={{ width: `${pct}%` }}
                                                    />
                                                </div>
                                            </div>
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </Card>

                <Card title="À traiter" className="lg:col-span-2" padded={false}>
                    {todos.length === 0 ? <Empty>Rien à traiter, bonne séance !</Empty> : <ul className="divide-y divide-line text-sm">{todos}</ul>}
                </Card>
            </div>

            {activity && (
                <Card
                    title="Dernières modifications"
                    className="mt-5"
                    padded={false}
                    actions={
                        <Link href="/historique" className="text-xs font-semibold text-volt-text">
                            Historique →
                        </Link>
                    }
                >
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
