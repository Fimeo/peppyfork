import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { euros, relative, roleLabel } from '@/lib/format';
import type { SharedProps, User } from '@/lib/types';
import { Avatar, Badge, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { ask } from '@/lib/confirm';

export default function TeamIndex({ team }: { team: User[] }) {
    const [editing, setEditing] = useState<User | 'new' | null>(null);
    return (
        <AppLayout title="Équipe">
            <PageHeader
                title="Équipe"
                subtitle="Gérant, admins (accueil, gestion) et coachs. Les coachs voient le planning, la programmation, les adhérents, la boutique et leurs heures."
                actions={
                    <button className="btn btn-primary" onClick={() => setEditing('new')}>
                        <Icon name="plus" className="size-4" /> Membre de l'équipe
                    </button>
                }
            />
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
                {team.map((u) => (
                    <button key={u.id} onClick={() => setEditing(u)} className={`card flex items-center gap-4 p-4 text-left hover:border-volt-text/60 ${u.status === 'archived' ? 'opacity-50' : ''}`}>
                        <Avatar name={`${u.first_name} ${u.last_name}`} color={u.color} size="size-12" />
                        <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-center gap-2">
                                <span className="font-semibold">
                                    {u.first_name} {u.last_name}
                                </span>
                                <Badge tone={u.role === 'owner' ? 'volt' : u.role === 'admin' ? 'info' : 'muted'}>{roleLabel[u.role]}</Badge>
                                {u.status === 'archived' && <Badge tone="danger">Archivé</Badge>}
                            </div>
                            <div className="truncate text-xs text-muted">{u.email}</div>
                            <div className="text-xs text-faint">
                                {u.hourly_rate_cents > 0 ? `${euros(u.hourly_rate_cents)}/h · ` : ''}
                                {u.last_login_at ? `connecté ${relative(u.last_login_at)}` : 'jamais connecté'}
                            </div>
                        </div>
                    </button>
                ))}
            </div>
            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? "Ajouter à l'équipe" : 'Modifier'}>
                {editing !== null && <StaffForm user={editing === 'new' ? undefined : editing} onDone={() => setEditing(null)} />}
            </Modal>
        </AppLayout>
    );
}

function StaffForm({ user, onDone }: { user?: User; onDone: () => void }) {
    const { auth } = usePage<SharedProps>().props;
    const form = useForm({
        first_name: user?.first_name ?? '',
        last_name: user?.last_name ?? '',
        email: user?.email ?? '',
        phone: user?.phone ?? '',
        role: user?.role ?? 'coach',
        hourly_rate_cents: user?.hourly_rate_cents ?? 2500,
        color: user?.color || '#9db4ff',
        status: user?.status ?? 'active',
    });
    const roles = auth.user!.role === 'owner' ? ['owner', 'admin', 'coach'] : ['admin', 'coach'];
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (user) form.put(`/equipe/${user.id}`, { preserveScroll: true, onSuccess: onDone });
                else form.post('/equipe', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Prénom" error={form.errors.first_name}>
                <input className="field" value={form.data.first_name} onChange={(e) => form.setData('first_name', e.target.value)} required />
            </Field>
            <Field label="Nom" error={form.errors.last_name}>
                <input className="field" value={form.data.last_name} onChange={(e) => form.setData('last_name', e.target.value)} required />
            </Field>
            <Field label="E-mail (identifiant)" error={form.errors.email} className="col-span-2">
                <input type="email" className="field" value={form.data.email} onChange={(e) => form.setData('email', e.target.value)} required />
            </Field>
            <Field label="Téléphone" error={form.errors.phone}>
                <input className="field" value={form.data.phone} onChange={(e) => form.setData('phone', e.target.value)} />
            </Field>
            <Field label="Rôle" error={form.errors.role}>
                <select className="field" value={form.data.role} onChange={(e) => form.setData('role', e.target.value as User['role'])}>
                    {roles.map((r) => (
                        <option key={r} value={r}>
                            {roleLabel[r]}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Taux horaire (€)" error={form.errors.hourly_rate_cents}>
                <input type="number" step="0.5" min="0" className="field" value={form.data.hourly_rate_cents / 100} onChange={(e) => form.setData('hourly_rate_cents', Math.round(Number(e.target.value) * 100))} />
            </Field>
            <Field label="Couleur (planning)" error={form.errors.color}>
                <input type="color" className="field h-[38px] p-1" value={form.data.color} onChange={(e) => form.setData('color', e.target.value)} />
            </Field>
            {user && (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.data.status === 'archived'} onChange={(e) => form.setData('status', e.target.checked ? 'archived' : 'active')} className="accent-volt-text" />
                    Accès désactivé (a quitté la box)
                </label>
            )}
            {!user && <p className="col-span-2 text-xs text-muted">Un mot de passe provisoire lui est envoyé par e-mail.</p>}
            <div className="col-span-2 flex justify-between gap-2">
                {user ? (
                    <button type="button" className="btn" onClick={() => ask('Envoyer un nouveau mot de passe provisoire ?').then((ok) => ok && router.post(`/equipe/${user.id}/mot-de-passe`, {}, { preserveScroll: true }))}>
                        Nouveau mot de passe
                    </button>
                ) : (
                    <span />
                )}
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
