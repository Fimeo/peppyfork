import { useEffect, useRef, useState } from 'react';

import { Icon } from '@/lib/ui';

export interface MemberOption {
    id: number;
    first_name: string;
    last_name: string;
    email: string;
    phone: string;
    offer_name: string | null;
    sub_status: string | null;
}

export default function MemberPicker({ onPick, placeholder = 'Rechercher un adhérent…', autoFocus }: { onPick: (m: MemberOption) => void; placeholder?: string; autoFocus?: boolean }) {
    const [q, setQ] = useState('');
    const [results, setResults] = useState<MemberOption[]>([]);
    const [open, setOpen] = useState(false);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

    useEffect(() => {
        clearTimeout(timer.current);
        if (q.trim().length < 2) {
            setResults([]);
            return;
        }
        timer.current = setTimeout(async () => {
            const res = await fetch(`/adherents?format=json&q=${encodeURIComponent(q)}`, { headers: { Accept: 'application/json' } });
            if (res.ok) {
                setResults(await res.json());
                setOpen(true);
            }
        }, 200);
    }, [q]);

    return (
        <div className="relative">
            <div className="relative">
                <Icon name="search" className="absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint" />
                <input value={q} onChange={(e) => setQ(e.target.value)} onFocus={() => setOpen(true)} placeholder={placeholder} autoFocus={autoFocus} className="field pl-9" />
            </div>
            {open && results.length > 0 && (
                <ul className="absolute z-20 mt-1 max-h-72 w-full overflow-y-auto rounded-xl border border-line bg-surface-2 shadow-2xl">
                    {results.map((m) => (
                        <li key={m.id}>
                            <button
                                type="button"
                                className="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-surface-3"
                                onClick={() => {
                                    onPick(m);
                                    setQ('');
                                    setResults([]);
                                    setOpen(false);
                                }}
                            >
                                <span className="min-w-0">
                                    <span className="block truncate font-semibold">
                                        {m.first_name} {m.last_name}
                                    </span>
                                    <span className="block truncate text-xs text-muted">{m.email}</span>
                                </span>
                                <span className={`shrink-0 text-xs ${m.sub_status === 'active' ? 'text-ok' : m.sub_status === 'past_due' ? 'text-danger' : 'text-faint'}`}>
                                    {m.offer_name ?? 'Sans formule'}
                                </span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
