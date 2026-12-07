import { useForm } from '@inertiajs/react';

import type { ClassSession, ClassType, User } from '@/lib/types';
import { Field } from '@/lib/ui';

const TZ = 'Europe/Paris';

function parts(iso: string) {
    const d = new Date(iso);
    return {
        date: new Intl.DateTimeFormat('en-CA', { timeZone: TZ }).format(d),
        time: new Intl.DateTimeFormat('fr-FR', { timeZone: TZ, hour: '2-digit', minute: '2-digit' }).format(d),
    };
}

export default function ClassForm({ session, types, coaches, day, onDone }: { session?: ClassSession; types: ClassType[]; coaches: User[]; day?: string; onDone: () => void }) {
    const start = session ? parts(session.starts_at) : null;
    const form = useForm({
        class_type_id: session?.class_type_id ?? types[0]?.id ?? 0,
        date: start?.date ?? day ?? '',
        start_time: start?.time ?? '18:00',
        duration_min: session ? Math.round((new Date(session.ends_at).getTime() - new Date(session.starts_at).getTime()) / 60000) : (types[0]?.default_duration_min ?? 60),
        capacity: session?.capacity ?? types[0]?.default_capacity ?? 12,
        coach_id: session?.coach_id ?? null,
        assistant_id: session?.assistant_id ?? null,
        title: session?.title ?? '',
        notes: session?.notes ?? '',
        notify_members: true,
    });
    const moved = !!start && (form.data.date !== start.date || form.data.start_time !== start.time);
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (session) form.put(`/cours/${session.id}`, { preserveScroll: true, onSuccess: onDone });
        else form.post('/cours', { onSuccess: onDone });
    };
    const pickType = (id: number) => {
        const t = types.find((x) => x.id === id);
        form.setData((d) => ({ ...d, class_type_id: id, ...(session || !t ? {} : { capacity: t.default_capacity, duration_min: t.default_duration_min }) }));
    };
    return (
        <form onSubmit={submit} className="grid grid-cols-2 gap-3">
            <Field label="Type de cours" error={form.errors.class_type_id} className="col-span-2">
                <select className="field" value={form.data.class_type_id} onChange={(e) => pickType(Number(e.target.value))}>
                    {types.map((t) => (
                        <option key={t.id} value={t.id}>
                            {t.name}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Date" error={form.errors.date}>
                <input type="date" className="field" value={form.data.date} onChange={(e) => form.setData('date', e.target.value)} required />
            </Field>
            <Field label="Heure" error={form.errors.start_time}>
                <input type="time" className="field" value={form.data.start_time} onChange={(e) => form.setData('start_time', e.target.value)} required />
            </Field>
            <Field label="Durée (min)" error={form.errors.duration_min}>
                <input type="number" className="field" value={form.data.duration_min} onChange={(e) => form.setData('duration_min', Number(e.target.value))} />
            </Field>
            <Field label="Jauge (places)" error={form.errors.capacity}>
                <input type="number" className="field" value={form.data.capacity} onChange={(e) => form.setData('capacity', Number(e.target.value))} />
            </Field>
            <Field label="Coach" error={form.errors.coach_id}>
                <select className="field" value={form.data.coach_id ?? ''} onChange={(e) => form.setData('coach_id', e.target.value ? Number(e.target.value) : null)}>
                    <option value="">—</option>
                    {coaches.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.first_name} {c.last_name}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Assistant" error={form.errors.assistant_id}>
                <select className="field" value={form.data.assistant_id ?? ''} onChange={(e) => form.setData('assistant_id', e.target.value ? Number(e.target.value) : null)}>
                    <option value="">—</option>
                    {coaches.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.first_name} {c.last_name}
                        </option>
                    ))}
                </select>
            </Field>
            <Field label="Titre (optionnel)" error={form.errors.title} className="col-span-2">
                <input className="field" value={form.data.title} onChange={(e) => form.setData('title', e.target.value)} placeholder="ex. Spécial Hyrox, Team WOD…" />
            </Field>
            <Field label="Notes internes" error={form.errors.notes} className="col-span-2">
                <textarea className="field" rows={2} value={form.data.notes} onChange={(e) => form.setData('notes', e.target.value)} />
            </Field>
            {moved && (
                <label className="col-span-2 flex items-center gap-2 rounded-xl bg-surface-2 px-3 py-2.5 text-sm">
                    <input type="checkbox" checked={form.data.notify_members} onChange={(e) => form.setData('notify_members', e.target.checked)} className="accent-[#d8ff3e]" />
                    Prévenir les inscrits et la liste d'attente du nouvel horaire par e-mail
                </label>
            )}
            <div className="col-span-2 flex justify-end gap-2">
                <button type="button" className="btn" onClick={onDone}>
                    Annuler
                </button>
                <button className="btn btn-primary" disabled={form.processing}>
                    {session ? 'Enregistrer' : 'Créer le cours'}
                </button>
            </div>
        </form>
    );
}
