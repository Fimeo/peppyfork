import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import MemberPicker from '@/components/MemberPicker';
import { date, dateTime, day, euros, fullName, time, todayISO } from '@/lib/format';
import type { MemberNote, NoShow, SharedProps, StaffTask, User } from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal, Toggle } from '@/lib/ui';

// NoteAlerts shows the pinned notes on a member where the team runs a class: an injury, a warning...
export function NoteAlerts({ notes }: { notes?: MemberNote[] }) {
    if (!notes?.length) return null;
    return (
        <div className="mt-1 space-y-1">
            {notes.map((n) => (
                <div key={n.id} className="flex w-fit max-w-full items-start gap-2 rounded-lg bg-[#fdf3df] py-1 pr-2.5 pl-1 text-xs text-[#5a3a00]">
                    <AlertDot small />
                    <span className="whitespace-pre-line">{n.body}</span>
                </div>
            ))}
        </div>
    );
}

function AlertDot({ small }: { small?: boolean }) {
    return (
        <span
            className={`flex shrink-0 items-center justify-center rounded-full bg-[#e9a23b] font-bold text-white ${small ? 'size-4.5 text-[11px]' : 'size-6.5 text-sm'}`}
            aria-hidden="true"
        >
            !
        </span>
    );
}

// PinnedNotes puts a member's pinned notes at the top of their file, calm but impossible to miss...
export function PinnedNotes({ notes }: { notes: MemberNote[] }) {
    const pinned = notes.filter((n) => n.pinned);
    if (!pinned.length) return null;
    return (
        <div className="mb-5 space-y-2">
            {pinned.map((n) => (
                <div key={n.id} role="note" className="flex items-center gap-3 rounded-xl bg-[#fdf3df] px-4 py-3 text-[#5a3a00]">
                    <AlertDot />
                    <span className="flex-1 whitespace-pre-line">
                        {n.body}
                        <span className="text-[#8a6a3a]">
                            {' '}
                            · {n.author ? n.author.first_name : 'Équipe'}, {date(n.created_at)}
                        </span>
                    </span>
                </div>
            ))}
        </div>
    );
}

function NoteForm({ memberId, note, onDone }: { memberId: number; note?: MemberNote; onDone: () => void }) {
    const form = useForm({
        body: note?.body ?? '',
        pinned: note?.pinned ?? false,
        visibility: note?.visibility ?? ('team' as 'team' | 'managers'),
    });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (note) form.put(`/notes/${note.id}`, options);
                else form.post(`/adherents/${memberId}/notes`, options);
            }}
            className="space-y-3"
        >
            <Field error={form.errors.body}>
                <textarea
                    className="field"
                    rows={4}
                    value={form.data.body}
                    onChange={(e) => form.setData('body', e.target.value)}
                    placeholder="Blessure, objectif, échange à l'accueil…"
                    required
                    autoFocus
                />
            </Field>
            <Field label="Visible par" error={form.errors.visibility}>
                <select
                    className="field"
                    value={form.data.visibility}
                    onChange={(e) => form.setData('visibility', e.target.value as 'team' | 'managers')}
                >
                    <option value="team">Toute l'équipe</option>
                    <option value="managers">Les gérants seulement (et moi)</option>
                </select>
            </Field>
            <Toggle
                checked={form.data.pinned}
                onChange={(v) => form.setData('pinned', v)}
                label="Épingler : affichée en alerte sur ses cours"
            />
            <div className="flex justify-end gap-2">
                {note && (
                    <button type="button" className="btn" onClick={onDone}>
                        Annuler
                    </button>
                )}
                <button className="btn btn-primary" disabled={form.processing}>
                    {note ? 'Enregistrer' : 'Ajouter la note'}
                </button>
            </div>
        </form>
    );
}

// MemberNotes are the team's notes on a member's file, the pinned ones first...
export function MemberNotes({ memberId, notes }: { memberId: number; notes: MemberNote[] }) {
    const { auth } = usePage<SharedProps>().props;
    const me = auth.user!;
    const [adding, setAdding] = useState(false);
    const [editing, setEditing] = useState<number | null>(null);
    return (
        <Card
            title="Notes de suivi"
            padded={false}
            actions={
                <button className="btn btn-sm btn-primary" onClick={() => setAdding(true)}>
                    <Icon name="plus" className="size-4" /> Note
                </button>
            }
        >
            {notes.length === 0 ? (
                <Empty>Aucune note.</Empty>
            ) : (
                <ul className="divide-y divide-line">
                    {notes.map((n) => {
                        const mine = me.is_admin || n.author_id === me.id;
                        return (
                            <li key={n.id} className={`px-4 py-3 ${n.pinned ? 'bg-warn/5' : ''}`}>
                                {editing === n.id ? (
                                    <NoteForm memberId={memberId} note={n} onDone={() => setEditing(null)} />
                                ) : (
                                    <>
                                        <div className="mb-1 flex flex-wrap items-center gap-1.5 text-xs text-muted">
                                            {n.pinned && (
                                                <Badge tone="warn">
                                                    <Icon name="pin" className="mr-0.5 size-3" /> Épinglée
                                                </Badge>
                                            )}
                                            {n.visibility === 'managers' && (
                                                <Badge tone="info">
                                                    <Icon name="lock" className="mr-0.5 size-3" /> Gérants
                                                </Badge>
                                            )}
                                            <span>
                                                {n.author ? fullName(n.author) : 'Ancien membre de l’équipe'} ·{' '}
                                                {dateTime(n.created_at)}
                                                {n.updated_at !== n.created_at && ' (modifiée)'}
                                            </span>
                                        </div>
                                        <p className="text-sm whitespace-pre-line">{n.body}</p>
                                        {mine && (
                                            <div className="mt-2 flex gap-2">
                                                <button className="btn btn-sm" onClick={() => setEditing(n.id)}>
                                                    <Icon name="edit" className="size-3.5" /> Modifier
                                                </button>
                                                <button
                                                    className="btn btn-sm btn-danger"
                                                    onClick={() =>
                                                        confirm('Supprimer cette note ?') &&
                                                        router.delete(`/notes/${n.id}`, { preserveScroll: true })
                                                    }
                                                >
                                                    <Icon name="trash" className="size-3.5" />
                                                </button>
                                            </div>
                                        )}
                                    </>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}
            <Modal open={adding} onClose={() => setAdding(false)} title="Nouvelle note">
                {adding && <NoteForm memberId={memberId} onDone={() => setAdding(false)} />}
            </Modal>
        </Card>
    );
}

function waive(n: NoShow) {
    const reason = prompt('Lever la pénalité de cette absence ? Motif (facultatif) :', '');
    if (reason === null) return;
    router.post(`/absences/${n.id}/levee`, { reason }, { preserveScroll: true });
}

// NoShowList is the member's absences, what each cost them, and the button to waive it...
export function NoShowList({
    noShows,
    penalties,
}: {
    noShows: NoShow[];
    penalties: { banned_until: string | null; recent: number };
}) {
    return (
        <Card title={`Absences (${penalties.recent} récente${penalties.recent > 1 ? 's' : ''})`} padded={false}>
            {penalties.banned_until && (
                <div className="flex items-start gap-2 border-b border-line bg-danger/10 px-4 py-3 text-sm text-danger">
                    <Icon name="lock" className="mt-0.5 size-4 shrink-0" />
                    Réservations suspendues jusqu'au {dateTime(penalties.banned_until)}. Lever une absence met fin à la
                    suspension si le seuil n'est plus atteint.
                </div>
            )}
            {noShows.length === 0 ? (
                <Empty>Aucune absence.</Empty>
            ) : (
                <ul className="divide-y divide-line text-sm">
                    {noShows.map((n) => (
                        <li key={n.id} className={`px-4 py-2.5 ${n.waived_at ? 'opacity-60' : ''}`}>
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <Link href={`/cours/${n.class_id}`} className="hover:text-volt-text">
                                    <span className="capitalize">{day(n.occurred_at)}</span> · {time(n.occurred_at)}
                                    {n.class?.class_type && ` · ${n.class.class_type.name}`}
                                </Link>
                                {n.waived_at ? (
                                    <Badge>Levée</Badge>
                                ) : (
                                    <button className="btn btn-sm" onClick={() => waive(n)}>
                                        Lever
                                    </button>
                                )}
                            </div>
                            <div className="mt-1 flex flex-wrap gap-1 text-xs text-muted">
                                <span>{n.source === 'checkin' ? 'Pas pointé' : "Marqué absent par l'équipe"}</span>
                                {n.session_used && <Badge tone="warn">Séance décomptée</Badge>}
                                {n.payment && (
                                    <Badge
                                        tone={
                                            n.payment.status === 'paid'
                                                ? 'ok'
                                                : n.payment.status === 'cancelled'
                                                  ? 'muted'
                                                  : 'danger'
                                        }
                                    >
                                        Frais {euros(n.payment.amount_cents)}
                                        {n.payment.status === 'paid'
                                            ? ' payés'
                                            : n.payment.status === 'cancelled'
                                              ? ' annulés'
                                              : ' à encaisser'}
                                    </Badge>
                                )}
                                {n.banned_until && (
                                    <Badge tone="danger">Suspension jusqu'au {date(n.banned_until)}</Badge>
                                )}
                                {n.waived_at && (
                                    <span>
                                        · levée le {date(n.waived_at)}
                                        {n.waived_by && ` par ${n.waived_by.first_name}`}
                                        {n.waive_reason && ` : ${n.waive_reason}`}
                                    </span>
                                )}
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

export function TaskForm({
    staff,
    task,
    member,
    onDone,
}: {
    staff: User[];
    task?: StaffTask;
    member?: User;
    onDone: () => void;
}) {
    const form = useForm({
        title: task?.title ?? '',
        description: task?.description ?? '',
        due_on: task?.due_on?.slice(0, 10) ?? '',
        assignee_id: (task?.assignee_id ?? '') as number | '',
        member_id: (task?.member_id ?? member?.id ?? '') as number | '',
    });
    const [picked, setPicked] = useState<{ id: number; first_name: string; last_name: string } | null>(
        task?.member ?? member ?? null,
    );
    form.transform((data) => ({
        ...data,
        due_on: data.due_on || null,
        assignee_id: data.assignee_id || null,
        member_id: data.member_id || null,
    }));
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (task) form.put(`/taches/${task.id}`, options);
                else form.post('/taches', options);
            }}
            className="space-y-3"
        >
            <Field label="Tâche" error={form.errors.title}>
                <input
                    className="field"
                    value={form.data.title}
                    onChange={(e) => form.setData('title', e.target.value)}
                    required
                    autoFocus
                />
            </Field>
            <Field label="Détails" error={form.errors.description}>
                <textarea
                    className="field"
                    rows={3}
                    value={form.data.description}
                    onChange={(e) => form.setData('description', e.target.value)}
                />
            </Field>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <Field label="Pour le" error={form.errors.due_on}>
                    <input
                        type="date"
                        className="field"
                        value={form.data.due_on}
                        onChange={(e) => form.setData('due_on', e.target.value)}
                    />
                </Field>
                <Field label="Confiée à" error={form.errors.assignee_id}>
                    <select
                        className="field"
                        value={form.data.assignee_id}
                        onChange={(e) => form.setData('assignee_id', e.target.value ? Number(e.target.value) : '')}
                    >
                        <option value="">Personne en particulier</option>
                        {staff.map((s) => (
                            <option key={s.id} value={s.id}>
                                {fullName(s)}
                            </option>
                        ))}
                    </select>
                </Field>
            </div>
            <Field label="Adhérent concerné" error={form.errors.member_id}>
                {picked ? (
                    <div className="flex items-center justify-between gap-2 rounded-lg bg-surface-2 px-3 py-2 text-sm">
                        {fullName(picked)}
                        <button
                            type="button"
                            className="btn btn-sm"
                            onClick={() => {
                                setPicked(null);
                                form.setData('member_id', '');
                            }}
                            aria-label="Retirer l'adhérent"
                        >
                            <Icon name="x" className="size-3.5" />
                        </button>
                    </div>
                ) : (
                    <MemberPicker
                        placeholder="Aucun (facultatif)"
                        onPick={(m) => {
                            setPicked(m);
                            form.setData('member_id', m.id);
                        }}
                    />
                )}
            </Field>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    {task ? 'Enregistrer' : 'Ajouter la tâche'}
                </button>
            </div>
        </form>
    );
}

export function isOverdue(t: StaffTask) {
    return t.status === 'todo' && !!t.due_on && t.due_on.slice(0, 10) < todayISO();
}

export function toggleTask(t: StaffTask) {
    const url = `/taches/${t.id}/fait`;
    if (t.status === 'todo') router.post(url, {}, { preserveScroll: true });
    else router.delete(url, { preserveScroll: true });
}

export function TaskCheck({ task }: { task: StaffTask }) {
    const done = task.status === 'done';
    return (
        <button
            onClick={() => toggleTask(task)}
            className={`flex size-6 shrink-0 items-center justify-center rounded-md border ${done ? 'border-ok bg-ok text-volt-ink' : 'border-line hover:border-volt-text'}`}
            aria-label={done ? 'Remettre à faire' : 'Marquer comme faite'}
            title={done ? 'Remettre à faire' : 'Marquer comme faite'}
        >
            {done && <Icon name="check" className="size-4" />}
        </button>
    );
}

// MemberTasks are the team's tasks about a member, on their file...
export function MemberTasks({ member, tasks, staff }: { member: User; tasks: StaffTask[]; staff: User[] }) {
    const [adding, setAdding] = useState(false);
    return (
        <Card
            title="Tâches"
            padded={false}
            actions={
                <button className="btn btn-sm" onClick={() => setAdding(true)}>
                    <Icon name="plus" className="size-4" /> Tâche
                </button>
            }
        >
            {tasks.length === 0 ? (
                <Empty>Aucune tâche sur cet adhérent.</Empty>
            ) : (
                <ul className="divide-y divide-line text-sm">
                    {tasks.map((t) => (
                        <li
                            key={t.id}
                            className={`flex items-start gap-3 px-4 py-2.5 ${t.status === 'done' ? 'opacity-60' : ''}`}
                        >
                            <TaskCheck task={t} />
                            <div className="min-w-0 flex-1">
                                <div className={t.status === 'done' ? 'line-through' : ''}>{t.title}</div>
                                <div className="text-xs text-muted">
                                    {t.due_on && (
                                        <span className={isOverdue(t) ? 'text-danger' : ''}>
                                            pour le {date(t.due_on)} ·{' '}
                                        </span>
                                    )}
                                    {t.assignee ? t.assignee.first_name : 'Sans responsable'}
                                </div>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
            <Modal open={adding} onClose={() => setAdding(false)} title={`Tâche sur ${member.first_name}`}>
                {adding && <TaskForm staff={staff} member={member} onDone={() => setAdding(false)} />}
            </Modal>
        </Card>
    );
}
