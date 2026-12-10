import { router } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import type { Feature } from '@/lib/types';
import { Card, PageHeader, settingsTabs, Tabs, Toggle } from '@/lib/ui';

interface Entry {
    name: Feature;
    label: string;
    about: string;
    on: boolean;
    requires?: Feature;
}

// FeatureSettings switches the box's optional features one by one: each switch applies at once.
export default function FeatureSettings({ catalogue: features }: { catalogue: Entry[] }) {
    const label = (name?: Feature) => features.find((f) => f.name === name)?.label;
    const on = features.filter((f) => f.on).length;
    const set = (f: Entry, value: boolean) =>
        router.put(`/parametres/fonctionnalites/${f.name}`, { on: value }, { preserveScroll: true });

    return (
        <AppLayout title="Fonctionnalités">
            <PageHeader title="Paramètres de la box" />
            <Tabs tabs={settingsTabs} current="features" />
            <Card title={`Fonctionnalités (${on} sur ${features.length})`}>
                <p className="mb-3 text-sm text-muted">
                    La base reste toujours active : planning, réservations, adhérents, formules, paiements, e-mails et équipe. Le
                    reste s'allume ici, une fonctionnalité à la fois. Une fonctionnalité éteinte disparaît des menus, pour l'équipe
                    comme pour les adhérents, et ses envois automatiques s'arrêtent. Ses données sont gardées et reviennent quand
                    on la rallume.
                </p>
                <ul className="divide-y divide-line">
                    {features.map((f) => {
                        const blocked = !!f.requires && !f.on && !features.find((x) => x.name === f.requires)?.on;
                        return (
                            <li key={f.name} className="flex items-center gap-4 py-3">
                                <div className="min-w-0 flex-1">
                                    <div className="font-semibold">{f.label}</div>
                                    <div className="text-xs text-muted">
                                        {f.about}
                                        {blocked && ` · demande d'abord « ${label(f.requires)} »`}
                                    </div>
                                </div>
                                {blocked ? (
                                    <span className="text-xs text-faint">Indisponible</span>
                                ) : (
                                    <Toggle checked={f.on} onChange={(v) => set(f, v)} label={<span className="sr-only">{f.label}</span>} />
                                )}
                            </li>
                        );
                    })}
                </ul>
            </Card>
        </AppLayout>
    );
}
