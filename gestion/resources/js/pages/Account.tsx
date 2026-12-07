import { useForm } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import { roleLabel } from '@/lib/format';
import type { User } from '@/lib/types';
import { Card, Field, PageHeader } from '@/lib/ui';

export default function Account({ me }: { me: User }) {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });
    return (
        <AppLayout title="Mon compte">
            <PageHeader title="Mon compte" subtitle={`${me.first_name} ${me.last_name} · ${roleLabel[me.role]} · ${me.email}`} />
            <Card title="Changer de mot de passe" className="max-w-lg">
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put('/compte/mot-de-passe', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                    className="space-y-3"
                >
                    <Field label="Mot de passe actuel" error={form.errors.current_password}>
                        <input type="password" autoComplete="current-password" className="field" value={form.data.current_password} onChange={(e) => form.setData('current_password', e.target.value)} />
                    </Field>
                    <Field label="Nouveau mot de passe" error={form.errors.password} hint="8 caractères minimum">
                        <input type="password" autoComplete="new-password" className="field" value={form.data.password} onChange={(e) => form.setData('password', e.target.value)} />
                    </Field>
                    <Field label="Confirmation" error={form.errors.password_confirmation}>
                        <input type="password" autoComplete="new-password" className="field" value={form.data.password_confirmation} onChange={(e) => form.setData('password_confirmation', e.target.value)} />
                    </Field>
                    <button className="btn btn-primary" disabled={form.processing}>
                        Enregistrer
                    </button>
                </form>
            </Card>
        </AppLayout>
    );
}
