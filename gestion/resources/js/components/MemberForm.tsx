import { useForm } from '@inertiajs/react';

import type { User } from '@/lib/types';
import { Field } from '@/lib/ui';

export default function MemberForm({ member, onDone }: { member?: User; onDone: () => void }) {
    const form = useForm({
        first_name: member?.first_name ?? '',
        last_name: member?.last_name ?? '',
        email: member?.email ?? '',
        phone: member?.phone ?? '',
        birthdate: member?.birthdate?.slice(0, 10) ?? '',
        address: member?.address ?? '',
        zip: member?.zip ?? '',
        city: member?.city ?? '',
        emergency_contact: member?.emergency_contact ?? '',
        medical_certificate_until: member?.medical_certificate_until?.slice(0, 10) ?? '',
        notes: member?.notes ?? '',
        source: member?.source ?? '',
        send_welcome: true,
    });
    const input = (key: keyof typeof form.data, label: string, props: React.InputHTMLAttributes<HTMLInputElement> = {}, className = '') => (
        <Field label={label} error={form.errors[key]} className={className}>
            <input className="field" value={String(form.data[key] ?? '')} onChange={(e) => form.setData(key, e.target.value as never)} {...props} />
        </Field>
    );
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (member) form.put(`/adherents/${member.id}`, { preserveScroll: true, onSuccess: onDone });
                else form.post('/adherents', { onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            {input('first_name', 'Prénom', { required: true, autoFocus: true })}
            {input('last_name', 'Nom', { required: true })}
            {input('email', 'E-mail', { type: 'email', required: true })}
            {input('phone', 'Téléphone', { type: 'tel' })}
            {input('address', 'Adresse', {}, 'col-span-2')}
            {input('zip', 'Code postal')}
            {input('city', 'Ville')}
            {input('birthdate', 'Date de naissance', { type: 'date' })}
            {input('medical_certificate_until', 'Certificat médical valable jusqu’au', { type: 'date' })}
            {input('emergency_contact', "Contact d'urgence", { placeholder: 'Nom et téléphone' }, 'col-span-2')}
            <Field label="Comment nous a-t-il/elle connus ?" error={form.errors.source} className="col-span-2">
                <select className="field" value={form.data.source} onChange={(e) => form.setData('source', e.target.value)}>
                    <option value="">—</option>
                    {['Instagram', 'Bouche-à-oreille', 'Google', 'Passage devant la box', 'Entreprise', 'Autre'].map((s) => (
                        <option key={s}>{s}</option>
                    ))}
                </select>
            </Field>
            <Field label="Notes internes" error={form.errors.notes} className="col-span-2">
                <textarea className="field" rows={2} value={form.data.notes} onChange={(e) => form.setData('notes', e.target.value)} placeholder="Blessures, objectifs, infos utiles…" />
            </Field>
            {!member && (
                <label className="col-span-2 flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.data.send_welcome} onChange={(e) => form.setData('send_welcome', e.target.checked)} className="accent-[#d8ff3e]" />
                    Envoyer l'e-mail de bienvenue avec un mot de passe provisoire
                </label>
            )}
            <div className="col-span-2 flex justify-end gap-2">
                <button type="button" className="btn" onClick={onDone}>
                    Annuler
                </button>
                <button className="btn btn-primary" disabled={form.processing}>
                    {member ? 'Enregistrer' : 'Créer le compte'}
                </button>
            </div>
        </form>
    );
}
