import { Tabs } from '@/lib/ui';

export default function CommTabs({ current }: { current: string }) {
    return (
        <Tabs
            current={current}
            tabs={[
                { key: 'emails', href: '/emails', label: 'Modèles & envois' },
                { key: 'reminders', href: '/relances', label: 'Relances automatiques' },
                { key: 'feed', href: '/feed', label: 'Feed' },
            ]}
        />
    );
}
