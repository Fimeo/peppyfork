import { router } from '@inertiajs/react';

import { methodLabel } from '@/lib/format';
import type { Payment } from '@/lib/types';

// What the desk takes in person: the member's usual method (a SEPA debit, the online payment)
// stays as it is for the next instalments...
const deskMethods = ['card', 'cash', 'check', 'transfer'];

export default function CollectPayment({ payment }: { payment: Payment }) {
    return (
        <select
            className="field h-8 w-auto py-0 text-xs"
            value=""
            aria-label="Encaisser à l'accueil"
            onChange={(e) =>
                e.target.value &&
                router.patch(
                    `/paiements/${payment.id}`,
                    { status: 'paid', method: e.target.value },
                    { preserveScroll: true },
                )
            }
        >
            <option value="">Encaisser…</option>
            {deskMethods.map((m) => (
                <option key={m} value={m}>
                    {methodLabel[m]}
                </option>
            ))}
        </select>
    );
}
