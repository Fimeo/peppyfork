import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { date, day, euros, fullName, hours, time, todayISO } from '@/lib/format';
import type { ClassSession, CoachHours, CoachTimeEntry, SharedProps, User } from '@/lib/types';
import { Avatar, Card, Empty, Field, Icon, Modal, PageHeader } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    month: string;
    coachId: number;
    report: CoachHours[];
    entries: CoachTimeEntry[];
    classes: ClassSession[];
    coaches: User[];
}

const kindLabel: Record<string, string> = {
    admin: 'Administratif',
    cleaning: 'Ménage / rangement',
    event: 'Événement / compétition',
    training: 'Formation',
    personal: 'Coaching privé',
    other: 'Autre',
};

function shiftMonth(month: string, n: number) {
    const [y, m] = month.split('-').map(Number);
    const d = new Date(Date.UTC(y, m - 1 + n, 1));
    return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}`;
}

export default function Hours({ month, coachId, report, entries, classes, coaches }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const me = auth.user!;
    const [adding, setAdding] = useState(false);
    const go = (patch: Record<string, unknown>) => router.get('/heures', { mois: month, coach: coachId || undefined, ...patch }, { preserveScroll: true });
    const label = new Intl.DateTimeFormat('fr-FR', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(month + '-01T12:00:00Z'));
    const totalAmount = report.reduce((s, r) => s + r.amount_cents, 0);
    const totalMinutes = report.reduce((s, r) => s + r.total_minutes, 0);

    return (
        <AppLayout title="Temps de travail">
            <PageHeader
                title="Temps de travail"
                subtitle={<span className="capitalize">{label}</span>}
                actions={
                    <>
                        <div className="flex">
                            <button className="btn rounded-r-none" onClick={() => go({ mois: shiftMonth(month, -1) })} aria-label="Mois précédent">
                                <Icon name="chevronLeft" className="size-4" />
                            </button>
                            <button className="btn rounded-l-none border-l-0" onClick={() => go({ mois: shiftMonth(month, 1) })} aria-label="Mois suivant">
                                <Icon name="chevronRight" className="size-4" />
                            </button>
                        </div>
                        {me.is_admin && (
                            <select className="field w-auto" value={coachId || ''} onChange={(e) => go({ coach: e.target.value || undefined })}>
                                <option value="">Toute l'équipe</option>
                                {coaches.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {fullName(c)}
                                    </option>
                                ))}
                            </select>
                        )}
                        <a className="btn" href={`/heures/export?mois=${month}${coachId ? `&coach=${coachId}` : ''}`}>
                            <Icon name="download" className="size-4" /> CSV
                        </a>
                        <button className="btn btn-primary" onClick={() => setAdding(true)}>
                            <Icon name="plus" className="size-4" /> Temps hors cours
                        </button>
                    </>
                }
            />

            <div className="card mb-5 overflow-x-auto">
                <table className="tbl">
                    <thead>
                        <tr>
                            <th>Coach</th>
                            <th className="text-right">Cours</th>
                            <th className="text-right">Heures de cours</th>
                            <th className="text-right">Autres heures</th>
                            <th className="text-right">Total</th>
                            <th className="text-right">Remplissage</th>
                            <th className="text-right">À payer</th>
                        </tr>
                    </thead>
                    <tbody>
                        {report.map((r) => (
                            <tr key={r.coach.id} className="cursor-pointer" onClick={() => me.is_admin && go({ coach: r.coach.id })}>
                                <td>
                                    <div className="flex items-center gap-2">
                                        <Avatar name={fullName(r.coach)} color={r.coach.color} size="size-7" />
                                        <span className="font-semibold">{fullName(r.coach)}</span>
                                    </div>
                                </td>
                                <td className="text-right">{r.classes}</td>
                                <td className="text-right">{hours(r.class_minutes)}</td>
                                <td className="text-right">{hours(r.other_minutes)}</td>
                                <td className="h-display text-right text-lg">{hours(r.total_minutes)}</td>
                                <td className="text-right text-muted">{r.average_fill_pc} %</td>
                                <td className="text-right font-semibold">{r.coach.hourly_rate_cents ? euros(r.amount_cents) : '—'}</td>
                            </tr>
                        ))}
                    </tbody>
                    {report.length > 1 && (
                        <tfoot>
                            <tr>
                                <td className="font-semibold">Total</td>
                                <td colSpan={3} />
                                <td className="h-display text-right text-lg text-volt-text">{hours(totalMinutes)}</td>
                                <td />
                                <td className="text-right font-semibold text-volt-text">{euros(totalAmount)}</td>
                            </tr>
                        </tfoot>
                    )}
                </table>
            </div>
            <p className="mb-5 text-xs text-faint">Les heures de cours comptent les cours passés non annulés, comme coach ou assistant.</p>

            <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
                <Card title="Temps hors cours" padded={false}>
                    {entries.length === 0 ? (
                        <Empty>Rien de saisi ce mois-ci.</Empty>
                    ) : (
                        <ul className="divide-y divide-line text-sm">
                            {entries.map((e) => (
                                <li key={e.id} className="flex items-center justify-between gap-2 px-4 py-2.5">
                                    <span className="min-w-0">
                                        <span className="block font-semibold">
                                            {kindLabel[e.kind]} · {hours(e.minutes)}
                                        </span>
                                        <span className="block truncate text-xs text-muted">
                                            {date(e.date)} · {e.coach ? fullName(e.coach) : ''} {e.note && `· ${e.note}`}
                                        </span>
                                    </span>
                                    <button className="btn btn-sm" onClick={() => ask('Supprimer cette saisie ?').then((ok) => ok && router.delete(`/heures/${e.id}`, { preserveScroll: true }))} aria-label="Supprimer">
                                        <Icon name="trash" className="size-3.5" />
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
                <Card title={`Cours (${classes.length})`} padded={false}>
                    {classes.length === 0 ? (
                        <Empty>Aucun cours.</Empty>
                    ) : (
                        <ul className="max-h-[480px] divide-y divide-line overflow-y-auto text-sm">
                            {classes.map((c) => (
                                <li key={c.id} className="flex items-center justify-between gap-2 px-4 py-2">
                                    <span>
                                        <span className="capitalize">{day(c.starts_at)}</span> · {time(c.starts_at)} · {c.class_type?.name}
                                    </span>
                                    <span className="text-xs text-muted">{c.assistant_id === (coachId || -1) ? 'assistant' : c.coach ? c.coach.first_name : ''}</span>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            <Modal open={adding} onClose={() => setAdding(false)} title="Temps hors cours">
                {adding && <EntryForm coaches={coaches} defaultCoach={me.is_admin ? coachId || coaches[0]?.id : me.id} canPick={me.is_admin} onDone={() => setAdding(false)} />}
            </Modal>
        </AppLayout>
    );
}

function EntryForm({ coaches, defaultCoach, canPick, onDone }: { coaches: User[]; defaultCoach: number; canPick: boolean; onDone: () => void }) {
    const form = useForm({ coach_id: defaultCoach, date: todayISO(), minutes: 60, kind: 'admin', note: '' });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post('/heures', { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            {canPick && (
                <Field label="Coach" className="col-span-2">
                    <select className="field" value={form.data.coach_id} onChange={(e) => form.setData('coach_id', Number(e.target.value))}>
                        {coaches.map((c) => (
                            <option key={c.id} value={c.id}>
                                {fullName(c)}
                            </option>
                        ))}
                    </select>
                </Field>
            )}
            <Field label="Date" error={form.errors.date}>
                <input type="date" className="field" value={form.data.date} onChange={(e) => form.setData('date', e.target.value)} />
            </Field>
            <Field label="Durée (minutes)" error={form.errors.minutes}>
                <input type="number" step={15} className="field" value={form.data.minutes} onChange={(e) => form.setData('minutes', Number(e.target.value))} />
            </Field>
            <Field label="Type" className="col-span-2">
                <select className="field" value={form.data.kind} onChange={(e) => form.setData('kind', e.target.value)}>
                    {Object.entries(kindLabel).map(([k, v]) => (
                        <option key={k} value={k}>
                            {v}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Note" className="col-span-2">
                <input className="field" value={form.data.note} onChange={(e) => form.setData('note', e.target.value)} />
            </Field>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Ajouter
                </button>
            </div>
        </form>
    );
}
