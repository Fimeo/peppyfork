import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { isOverdue, TaskCheck, TaskForm } from '@/components/FollowUp';
import AppLayout from '@/layouts/AppLayout';
import { date, fullName } from '@/lib/format';
import type { SharedProps, StaffTask, User } from '@/lib/types';
import { Badge, Card, Empty, Icon, Modal, PageHeader, Tabs } from '@/lib/ui';
import { ask } from '@/lib/confirm';

type View = 'mine' | 'all' | 'overdue' | 'done';

interface Props {
    tasks: StaffTask[];
    filters: { vue: View };
    counts: Record<'mine' | 'all' | 'overdue', number>;
    staff: User[];
}

export default function TasksIndex({ tasks, filters, counts, staff }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const me = auth.user!;
    const [dialog, setDialog] = useState<StaffTask | 'new' | null>(null);
    const close = () => setDialog(null);
    const canEdit = (t: StaffTask) => me.is_admin || t.created_by_id === me.id || t.assignee_id === me.id;

    return (
        <AppLayout title="Tâches">
            <PageHeader
                title="Tâches"
                subtitle="Ce que l'équipe a à faire. Les relances d'adhérents inactifs et les fins de formule sans renouvellement sont ajoutées chaque matin."
                actions={
                    <button className="btn btn-primary" onClick={() => setDialog('new')}>
                        <Icon name="plus" className="size-4" /> Nouvelle tâche
                    </button>
                }
            />
            <Tabs
                current={filters.vue}
                tabs={[
                    { key: 'mine', label: `Mes tâches (${counts.mine})`, href: '/taches' },
                    { key: 'all', label: `Toutes (${counts.all})`, href: '/taches?vue=all' },
                    { key: 'overdue', label: `En retard (${counts.overdue})`, href: '/taches?vue=overdue' },
                    { key: 'done', label: 'Faites', href: '/taches?vue=done' },
                ]}
            />
            <Card padded={false}>
                {tasks.length === 0 ? (
                    <Empty>
                        {filters.vue === 'mine'
                            ? 'Rien à faire pour toi. 💪'
                            : filters.vue === 'overdue'
                              ? 'Aucune tâche en retard.'
                              : 'Aucune tâche.'}
                    </Empty>
                ) : (
                    <ul className="divide-y divide-line">
                        {tasks.map((t) => (
                            <li
                                key={t.id}
                                className={`flex items-start gap-3 px-4 py-3 ${t.status === 'done' ? 'opacity-70' : ''}`}
                            >
                                <TaskCheck task={t} />
                                <div className="min-w-0 flex-1">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className={`font-semibold ${t.status === 'done' ? 'line-through' : ''}`}>
                                            {t.title}
                                        </span>
                                        {t.auto_key && <Badge tone="info">Auto</Badge>}
                                        {isOverdue(t) && <Badge tone="danger">En retard</Badge>}
                                    </div>
                                    {t.description && (
                                        <p className="mt-0.5 text-sm whitespace-pre-line text-muted">{t.description}</p>
                                    )}
                                    <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted">
                                        {t.due_on && (
                                            <span className={isOverdue(t) ? 'text-danger' : ''}>
                                                <Icon name="calendar" className="mr-1 inline size-3" />
                                                {date(t.due_on)}
                                            </span>
                                        )}
                                        <span>
                                            <Icon name="user" className="mr-1 inline size-3" />
                                            {t.assignee ? fullName(t.assignee) : 'Sans responsable'}
                                        </span>
                                        {t.member && (
                                            <Link
                                                href={`/adherents/${t.member.id}`}
                                                className="text-volt-text hover:underline"
                                            >
                                                {fullName(t.member)}
                                            </Link>
                                        )}
                                        {t.status === 'done' && t.done_at && (
                                            <span>
                                                faite le {date(t.done_at)}
                                                {t.done_by && ` par ${t.done_by.first_name}`}
                                            </span>
                                        )}
                                    </div>
                                </div>
                                {canEdit(t) && (
                                    <div className="flex shrink-0 gap-1">
                                        <button
                                            className="btn btn-sm"
                                            onClick={() => setDialog(t)}
                                            aria-label="Modifier"
                                        >
                                            <Icon name="edit" className="size-3.5" />
                                        </button>
                                        <button
                                            className="btn btn-sm btn-danger"
                                            aria-label="Supprimer"
                                            onClick={() =>
                                                ask('Supprimer cette tâche ?').then((ok) => ok && router.delete(`/taches/${t.id}`, { preserveScroll: true }))
                                            }
                                        >
                                            <Icon name="trash" className="size-3.5" />
                                        </button>
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </Card>
            <Modal
                open={dialog !== null}
                onClose={close}
                title={dialog === 'new' ? 'Nouvelle tâche' : 'Modifier la tâche'}
            >
                {dialog !== null && (
                    <TaskForm staff={staff} task={dialog === 'new' ? undefined : dialog} onDone={close} />
                )}
            </Modal>
        </AppLayout>
    );
}
