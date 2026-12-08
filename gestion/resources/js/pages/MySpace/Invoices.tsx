import { Link } from '@inertiajs/react';

import MemberLayout from '@/layouts/MemberLayout';
import { date, euros } from '@/lib/format';
import type { Invoice } from '@/lib/types';
import { Badge, Empty, Icon } from '@/lib/ui';

export default function MyInvoices({ invoices }: { invoices: Invoice[] }) {
    return (
        <MemberLayout title="Mes factures">
            <div className="mb-4 flex items-center justify-between gap-2">
                <h1 className="h-display text-3xl">Mes factures</h1>
                <Link href="/espace/compte" className="text-sm text-muted hover:text-ink">
                    ← Mon compte
                </Link>
            </div>
            <div className="card overflow-hidden">
                {invoices.length === 0 ? (
                    <Empty>Pas encore de facture : elles arrivent ici à chaque paiement.</Empty>
                ) : (
                    <ul className="divide-y divide-line text-sm">
                        {invoices.map((inv) => (
                            <li key={inv.id}>
                                <a href={`/espace/factures/${inv.id}`} className="flex items-center justify-between gap-3 px-4 py-3 hover:bg-surface-2">
                                    <span className="min-w-0">
                                        <span className="flex items-center gap-2 font-semibold">
                                            {inv.number} {inv.kind === 'credit_note' && <Badge tone="warn">Avoir</Badge>}
                                        </span>
                                        <span className="block truncate text-xs text-muted">
                                            {date(inv.issued_at)} · {inv.lines.map((l) => l.label).join(', ')}
                                            {inv.credited_invoice && ` · sur ${inv.credited_invoice.number}`}
                                        </span>
                                    </span>
                                    <span className="flex shrink-0 items-center gap-2">
                                        <span className="font-semibold">{euros(inv.kind === 'credit_note' ? -inv.total_incl_cents : inv.total_incl_cents)}</span>
                                        <Icon name="download" className="size-4 text-muted" />
                                    </span>
                                </a>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </MemberLayout>
    );
}
