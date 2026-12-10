import { router } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { dateTime, fullName } from '@/lib/format';
import type { AuditLog, Paginated, User } from '@/lib/types';
import { Badge, Empty, Pagination, PageHeader } from '@/lib/ui';

export const entityLabel: Record<string, string> = {
    user: 'Compte',
    member: 'Adhérent',
    box: 'Box',
    class: 'Cours',
    booking: 'Inscription',
    schedule_template: 'Planning type',
    class_type: 'Type de cours',
    workout: 'Programmation',
    offer: 'Formule',
    subscription: 'Abonnement',
    payment: 'Paiement',
    feature: 'Fonctionnalité',
    promo_code: 'Code promo',
    product: 'Produit',
    sale: 'Vente',
    stock_movement: 'Stock',
    feed_post: 'Feed',
    prospect: 'Prospect',
    email_template: "Modèle d'e-mail",
    reminder_rule: 'Relance',
    box_settings: 'Paramètres',
    coach_time_entry: 'Temps coach',
    exercise: 'Mouvement',
    media: 'Photo',
};

const actionLabel: Record<string, { text: string; tone: string }> = {
    created: { text: 'Création', tone: 'ok' },
    updated: { text: 'Modification', tone: 'info' },
    deleted: { text: 'Suppression', tone: 'danger' },
};

function show(value: unknown) {
    if (value === null || value === undefined || value === '') return '∅';
    if (typeof value === 'boolean') return value ? 'oui' : 'non';
    if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}T/.test(value)) return dateTime(value);
    if (typeof value === 'object') return JSON.stringify(value);
    return String(value);
}

export function HistoryList({ logs }: { logs: AuditLog[] }) {
    if (logs.length === 0) return <Empty>Aucune modification enregistrée.</Empty>;
    return (
        <ul className="divide-y divide-line">
            {logs.map((log) => {
                const action = actionLabel[log.action] ?? { text: log.action, tone: 'muted' };
                const changes = Object.entries(log.changes ?? {});
                return (
                    <li key={log.id} className="px-4 py-3 text-sm">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex min-w-0 flex-wrap items-center gap-2">
                                <Badge tone={action.tone}>{action.text}</Badge>
                                <span className="text-muted">{entityLabel[log.entity_type] ?? log.entity_type}</span>
                                <span className="font-semibold">{log.summary}</span>
                            </div>
                            <span className="text-xs text-faint">
                                {log.actor ? fullName(log.actor) : 'Système'} · {dateTime(log.created_at)}
                            </span>
                        </div>
                        {changes.length > 0 && (
                            <ul className="mt-2 space-y-0.5 rounded-lg bg-surface-2 p-2 font-mono text-xs">
                                {changes.map(([field, change]) => (
                                    <li key={field} className="truncate">
                                        <span className="text-muted">{field}</span> :{' '}
                                        <span className="text-danger line-through">{show(change.old)}</span> →{' '}
                                        <span className="text-ok">{show(change.new)}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </li>
                );
            })}
        </ul>
    );
}

interface Props {
    logs: Paginated<AuditLog>;
    filters: { type: string; acteur: number; action: string; q: string };
    types: string[];
    actors: User[];
}

export default function HistoryIndex({ logs, filters, types, actors }: Props) {
    const [q, setQ] = useState(filters.q ?? '');
    const apply = (patch: Record<string, unknown>) =>
        router.get('/historique', { ...filters, ...patch }, { preserveState: true, replace: true });
    return (
        <AppLayout title="Historique">
            <PageHeader
                title="Historique des modifications"
                subtitle="Qui a changé quoi, et quand : inscriptions forcées, jauges, abonnements, paiements…"
            />
            <div className="mb-4 flex flex-wrap gap-2">
                <form
                    className="min-w-52 flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({ q });
                    }}
                >
                    <input
                        className="field"
                        placeholder="Rechercher (nom, cours…)"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </form>
                <select className="field w-auto" value={filters.type} onChange={(e) => apply({ type: e.target.value })}>
                    <option value="">Tout</option>
                    {types.map((t) => (
                        <option key={t} value={t}>
                            {entityLabel[t] ?? t}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    value={filters.acteur || ''}
                    onChange={(e) => apply({ acteur: e.target.value || undefined })}
                >
                    <option value="">Tout le monde</option>
                    {actors.map((a) => (
                        <option key={a.id} value={a.id}>
                            {fullName(a)}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    value={filters.action}
                    onChange={(e) => apply({ action: e.target.value })}
                >
                    <option value="">Toutes actions</option>
                    <option value="created">Créations</option>
                    <option value="updated">Modifications</option>
                    <option value="deleted">Suppressions</option>
                </select>
            </div>
            <div className="card overflow-hidden">
                <HistoryList logs={logs.data} />
                <Pagination page={logs} />
            </div>
        </AppLayout>
    );
}
