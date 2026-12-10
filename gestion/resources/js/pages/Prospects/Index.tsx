import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { classLabel, date, fullName, relative, todayISO } from '@/lib/format';
import type { ClassSession, SharedProps, User } from '@/lib/types';
import { Avatar, Badge, Card, Empty, Field, Icon, Modal, PageHeader, Pagination } from '@/lib/ui';
import { ask } from '@/lib/confirm';

type Status = 'new' | 'contacted' | 'trial_booked' | 'trial_done' | 'converted' | 'lost';

interface Prospect {
    id: number;
    first_name: string;
    last_name: string;
    email: string;
    phone: string;
    level: string;
    goal: string;
    source: string;
    status: Status;
    lost_reason: string;
    notes: string;
    next_follow_up: string | null;
    assigned_to_id: number | null;
    user_id: number | null;
    booking_id: number | null;
    created_at: string;
    converted_at: string | null;
    assigned_to?: User;
    booking?: { id: number; status: string; attendance: string | null; class?: ClassSession };
}

interface Props {
    prospects: {
        data: Prospect[];
        current_page: number;
        last_page: number;
        total: number;
        from: number;
        to: number;
        prev_page_url: string | null;
        next_page_url: string | null;
    };
    filters: { statut: string; source: string; responsable: number; q: string };
    counts: Record<string, number>;
    due: Prospect[];
    staff: User[];
    classes: (ClassSession & { bookings_count?: number })[];
    levels: Record<string, string>;
}

const statusLabel: Record<Status, string> = {
    new: 'Nouveau',
    contacted: 'Contacté',
    trial_booked: 'Essai réservé',
    trial_done: 'Essai fait',
    converted: 'Converti',
    lost: 'Perdu',
};
const statusTones: Record<Status, string> = {
    new: 'info',
    contacted: 'muted',
    trial_booked: 'warn',
    trial_done: 'volt',
    converted: 'ok',
    lost: 'danger',
};
const sourceLabel: Record<string, string> = {
    form: 'Formulaire',
    desk: 'Accueil',
    social: 'Réseaux',
    referral: 'Parrainage',
    other: 'Autre',
};
const tabs: { key: string; label: string }[] = [
    { key: '', label: 'En cours' },
    ...(Object.keys(statusLabel) as Status[]).map((key) => ({ key, label: statusLabel[key] })),
    { key: 'tous', label: 'Tous' },
];

export default function ProspectsIndex({ prospects, filters, counts, due, staff, classes, levels }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const canManage = auth.user!.is_admin;
    const [q, setQ] = useState(filters.q ?? '');
    const [creating, setCreating] = useState(false);
    const [open, setOpen] = useState<Prospect | null>(null);
    const apply = (patch: Record<string, unknown>) =>
        router.get(
            '/prospects',
            { ...filters, page: undefined, ...patch },
            { preserveState: true, preserveScroll: true, replace: true },
        );

    useEffect(() => {
        if (q === (filters.q ?? '')) return;
        const t = setTimeout(() => apply({ q }), 300);
        return () => clearTimeout(t);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [q]);

    // Keep the open card in step with the list after an update...
    useEffect(() => {
        if (!open) return;
        const fresh = prospects.data.find((p) => p.id === open.id) ?? due.find((p) => p.id === open.id);
        if (fresh && fresh !== open) setOpen(fresh);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [prospects, due]);

    const today = todayISO();

    return (
        <AppLayout title="Prospects">
            <PageHeader
                title="Prospects"
                subtitle="Les personnes qui veulent essayer la box, de la demande à l'abonnement"
                actions={
                    canManage && (
                        <button className="btn btn-primary" onClick={() => setCreating(true)}>
                            <Icon name="plus" className="size-4" /> Nouveau prospect
                        </button>
                    )
                }
            />

            {due.length > 0 && (
                <Card title={`À relancer aujourd'hui (${due.length})`} className="mb-4" padded={false}>
                    <ul className="divide-y divide-line">
                        {due.map((p) => (
                            <li key={p.id}>
                                <button
                                    onClick={() => setOpen(p)}
                                    className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left hover:bg-surface-2"
                                >
                                    <span className="min-w-0">
                                        <span className="block truncate font-semibold">{fullName(p)}</span>
                                        <span className="block truncate text-xs text-muted">
                                            {p.phone || p.email} · {statusLabel[p.status]}
                                            {p.assigned_to && ` · ${fullName(p.assigned_to)}`}
                                        </span>
                                    </span>
                                    <span
                                        className={`text-xs whitespace-nowrap ${p.next_follow_up! < today ? 'text-danger' : 'text-warn'}`}
                                    >
                                        {p.next_follow_up! < today
                                            ? `en retard · ${date(p.next_follow_up)}`
                                            : "aujourd'hui"}
                                    </span>
                                </button>
                            </li>
                        ))}
                    </ul>
                </Card>
            )}

            <div className="mb-4 flex gap-1 overflow-x-auto">
                {tabs.map((t) => (
                    <button
                        key={t.key}
                        onClick={() => apply({ statut: t.key || undefined })}
                        className={`rounded-full px-3 py-1.5 text-sm font-semibold whitespace-nowrap ${(filters.statut ?? '') === t.key ? 'bg-volt text-volt-ink' : 'bg-surface text-muted hover:text-ink'}`}
                    >
                        {t.label} <span className="opacity-60">{counts[t.key] ?? 0}</span>
                    </button>
                ))}
            </div>

            <div className="mb-4 flex flex-wrap gap-2">
                <div className="relative min-w-60 flex-1">
                    <Icon name="search" className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint" />
                    <input
                        className="field pl-9"
                        placeholder="Nom, e-mail ou téléphone…"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
                <select
                    className="field w-auto"
                    value={filters.source || ''}
                    onChange={(e) => apply({ source: e.target.value || undefined })}
                >
                    <option value="">Toutes les sources</option>
                    {Object.entries(sourceLabel).map(([key, label]) => (
                        <option key={key} value={key}>
                            {label}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    value={filters.responsable || ''}
                    onChange={(e) => apply({ responsable: e.target.value || undefined })}
                >
                    <option value="">Tous les responsables</option>
                    {staff.map((s) => (
                        <option key={s.id} value={s.id}>
                            {fullName(s)}
                        </option>
                    ))}
                </select>
            </div>

            <div className="card overflow-hidden">
                {prospects.data.length === 0 ? (
                    <Empty>Aucun prospect ne correspond.</Empty>
                ) : (
                    <ul className="divide-y divide-line">
                        {prospects.data.map((p) => (
                            <li key={p.id}>
                                <button
                                    onClick={() => setOpen(p)}
                                    className="flex w-full flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3 text-left hover:bg-surface-2"
                                >
                                    <span className="min-w-48 flex-1">
                                        <span className="block font-semibold">{fullName(p)}</span>
                                        <span className="block truncate text-xs text-muted">
                                            {[p.phone, p.email].filter(Boolean).join(' · ')}
                                        </span>
                                    </span>
                                    <span className="flex flex-wrap items-center gap-1.5">
                                        <Badge tone={statusTones[p.status]}>{statusLabel[p.status]}</Badge>
                                        <Badge>{sourceLabel[p.source] ?? p.source}</Badge>
                                    </span>
                                    <span className="w-56 truncate text-xs text-muted">
                                        {p.booking?.class
                                            ? `Essai : ${classLabel(p.booking.class)}`
                                            : p.status === 'lost'
                                              ? p.lost_reason
                                              : `Arrivé ${relative(p.created_at)}`}
                                    </span>
                                    <span className="flex w-40 items-center gap-2 text-xs text-muted">
                                        {p.next_follow_up && (
                                            <span
                                                className={
                                                    p.next_follow_up <= today &&
                                                    !['converted', 'lost'].includes(p.status)
                                                        ? 'text-warn'
                                                        : ''
                                                }
                                            >
                                                <Icon name="bell" className="mr-1 inline size-3.5" />
                                                {date(p.next_follow_up)}
                                            </span>
                                        )}
                                        {p.assigned_to && (
                                            <Avatar
                                                name={fullName(p.assigned_to)}
                                                color={p.assigned_to.color}
                                                size="size-6"
                                            />
                                        )}
                                    </span>
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
                <Pagination page={prospects as never} />
            </div>

            <Modal open={creating} onClose={() => setCreating(false)} title="Nouveau prospect" wide>
                <ProspectForm staff={staff} levels={levels} onDone={() => setCreating(false)} />
            </Modal>
            <Modal open={!!open} onClose={() => setOpen(null)} title={open ? fullName(open) : ''} wide>
                {open &&
                    (canManage ? (
                        <>
                            <ProspectForm
                                key={open.id + open.status}
                                prospect={open}
                                staff={staff}
                                levels={levels}
                                onDone={() => setOpen(null)}
                            />
                            <ProspectActions prospect={open} classes={classes} onDeleted={() => setOpen(null)} />
                        </>
                    ) : (
                        <ProspectDetails prospect={open} levels={levels} />
                    ))}
            </Modal>
        </AppLayout>
    );
}

function ProspectForm({
    prospect,
    staff,
    levels,
    onDone,
}: {
    prospect?: Prospect;
    staff: User[];
    levels: Record<string, string>;
    onDone: () => void;
}) {
    const form = useForm({
        first_name: prospect?.first_name ?? '',
        last_name: prospect?.last_name ?? '',
        email: prospect?.email ?? '',
        phone: prospect?.phone ?? '',
        level: prospect?.level ?? '',
        goal: prospect?.goal ?? '',
        source: prospect?.source ?? 'desk',
        status: prospect?.status ?? 'new',
        lost_reason: prospect?.lost_reason ?? '',
        notes: prospect?.notes ?? '',
        next_follow_up: prospect?.next_follow_up ?? '',
        assigned_to_id: prospect?.assigned_to_id ? String(prospect.assigned_to_id) : '',
    });
    const set = (key: keyof typeof form.data) => (e: { target: { value: string } }) =>
        form.setData(key, e.target.value);
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (prospect) form.put(`/prospects/${prospect.id}`, options);
                else form.post('/prospects', options);
            }}
            className="grid grid-cols-1 gap-3 sm:grid-cols-2"
        >
            <Field label="Prénom" error={form.errors.first_name}>
                <input className="field" value={form.data.first_name} onChange={set('first_name')} required />
            </Field>
            <Field label="Nom" error={form.errors.last_name}>
                <input className="field" value={form.data.last_name} onChange={set('last_name')} />
            </Field>
            <Field label="Téléphone" error={form.errors.phone}>
                <input className="field" type="tel" value={form.data.phone} onChange={set('phone')} />
            </Field>
            <Field label="E-mail" error={form.errors.email}>
                <input className="field" type="email" value={form.data.email} onChange={set('email')} />
            </Field>
            <Field label="Statut" error={form.errors.status}>
                <select className="field" value={form.data.status} onChange={set('status')}>
                    {Object.entries(statusLabel).map(([key, label]) => (
                        <option key={key} value={key}>
                            {label}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Source" error={form.errors.source}>
                <select className="field" value={form.data.source} onChange={set('source')}>
                    {Object.entries(sourceLabel).map(([key, label]) => (
                        <option key={key} value={key}>
                            {label}
                        </option>
                    ))}
                </select>
            </Field>
            {form.data.status === 'lost' && (
                <Field label="Raison de la perte" error={form.errors.lost_reason} className="sm:col-span-2">
                    <input
                        className="field"
                        value={form.data.lost_reason}
                        onChange={set('lost_reason')}
                        placeholder="Trop cher, trop loin, horaires…"
                        required
                    />
                </Field>
            )}
            <Field label="Prochaine relance" error={form.errors.next_follow_up}>
                <input
                    className="field"
                    type="date"
                    value={form.data.next_follow_up}
                    onChange={set('next_follow_up')}
                />
            </Field>
            <Field label="Suivi par" error={form.errors.assigned_to_id}>
                <select className="field" value={form.data.assigned_to_id} onChange={set('assigned_to_id')}>
                    <option value="">Personne</option>
                    {staff.map((s) => (
                        <option key={s.id} value={s.id}>
                            {fullName(s)}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Niveau" error={form.errors.level}>
                <select className="field" value={form.data.level} onChange={set('level')}>
                    <option value="">Non précisé</option>
                    {Object.entries(levels).map(([key, label]) => (
                        <option key={key} value={key}>
                            {label}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Objectif" error={form.errors.goal}>
                <input className="field" value={form.data.goal} onChange={set('goal')} />
            </Field>
            <Field label="Notes" error={form.errors.notes} className="sm:col-span-2">
                <textarea className="field" rows={3} value={form.data.notes} onChange={set('notes')} />
            </Field>
            <div className="flex justify-end sm:col-span-2">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}

function ProspectActions({
    prospect,
    classes,
    onDeleted,
}: {
    prospect: Prospect;
    classes: Props['classes'];
    onDeleted: () => void;
}) {
    const trial = useForm({ class_id: '', force: false });
    const closed = prospect.status === 'converted' || prospect.status === 'lost';
    return (
        <div className="mt-5 space-y-4 border-t border-line pt-4">
            {prospect.booking?.class && (
                <p className="text-sm">
                    Essai :{' '}
                    <Link href={`/cours/${prospect.booking.class.id}`} className="text-volt-text hover:underline">
                        {classLabel(prospect.booking.class)}
                    </Link>
                    {prospect.booking.attendance === 'present' && <Badge tone="ok">Venu(e)</Badge>}
                    {prospect.booking.status === 'cancelled' && <Badge>Annulé</Badge>}
                </p>
            )}
            {!closed && (
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        trial.post(`/prospects/${prospect.id}/essai`, {
                            preserveScroll: true,
                            onSuccess: () => trial.reset(),
                        });
                    }}
                    className="flex flex-wrap items-end gap-2"
                >
                    <Field
                        label="Réserver une séance d'essai"
                        error={trial.errors.class_id}
                        className="min-w-64 flex-1"
                    >
                        <select
                            className="field"
                            value={trial.data.class_id}
                            onChange={(e) => trial.setData('class_id', e.target.value)}
                            required
                        >
                            <option value="">Choisir un cours…</option>
                            {classes.map((c) => (
                                <option key={c.id} value={c.id}>
                                    {classLabel(c)} · {c.capacity - (c.bookings_count ?? 0)} place(s)
                                </option>
                            ))}
                        </select>
                    </Field>
                    <label className="flex items-center gap-2 py-2 text-sm text-muted">
                        <input
                            type="checkbox"
                            checked={trial.data.force}
                            onChange={(e) => trial.setData('force', e.target.checked)}
                            className="accent-volt-text"
                        />
                        Même si complet
                    </label>
                    <button className="btn" disabled={trial.processing || !trial.data.class_id}>
                        <Icon name="calendar" className="size-4" /> Réserver
                    </button>
                </form>
            )}
            <div className="flex flex-wrap justify-between gap-2">
                <button
                    className="btn btn-sm text-danger"
                    onClick={() =>
                        ask(`Supprimer ${fullName(prospect)} des prospects ?`).then((ok) => ok && router.delete(`/prospects/${prospect.id}`, { onSuccess: onDeleted }))
                    }
                >
                    <Icon name="trash" className="size-4" /> Supprimer
                </button>
                {prospect.user_id ? (
                    <Link href={`/adherents/${prospect.user_id}`} className="btn btn-sm">
                        <Icon name="user" className="size-4" /> Fiche adhérent{' '}
                        {prospect.status !== 'converted' && '· ajouter une formule'}
                    </Link>
                ) : (
                    <button
                        className="btn btn-sm"
                        onClick={() => router.post(`/prospects/${prospect.id}/compte`, { send_welcome: true })}
                    >
                        <Icon name="user" className="size-4" /> Créer son compte pour l'abonner
                    </button>
                )}
            </div>
            <p className="text-xs text-faint">
                Le prospect passe en « Converti » dès qu'il prend sa première formule (hors formule d'essai).
            </p>
        </div>
    );
}

function ProspectDetails({ prospect, levels }: { prospect: Prospect; levels: Record<string, string> }) {
    const rows: [string, string][] = [
        [
            'Statut',
            statusLabel[prospect.status] +
                (prospect.status === 'lost' && prospect.lost_reason ? ` · ${prospect.lost_reason}` : ''),
        ],
        ['Source', sourceLabel[prospect.source] ?? prospect.source],
        ['Téléphone', prospect.phone],
        ['E-mail', prospect.email],
        ['Niveau', levels[prospect.level] ?? ''],
        ['Objectif', prospect.goal],
        ['Essai', prospect.booking?.class ? classLabel(prospect.booking.class) : ''],
        ['Prochaine relance', prospect.next_follow_up ? date(prospect.next_follow_up) : ''],
        ['Suivi par', prospect.assigned_to ? fullName(prospect.assigned_to) : ''],
        ['Notes', prospect.notes],
    ];
    return (
        <dl className="grid grid-cols-1 gap-x-4 gap-y-2 text-sm sm:grid-cols-[10rem_1fr]">
            {rows
                .filter(([, v]) => v)
                .map(([k, v]) => (
                    <div key={k} className="contents">
                        <dt className="text-muted">{k}</dt>
                        <dd className="whitespace-pre-line">{v}</dd>
                    </div>
                ))}
        </dl>
    );
}
