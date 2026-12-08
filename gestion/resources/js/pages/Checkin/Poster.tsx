import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';

import { time } from '@/lib/format';
import type { SharedProps } from '@/lib/types';
import { Icon } from '@/lib/ui';

interface Props {
    enabled: boolean;
    qr: string;
    link: string;
    expires_at: string;
    sessions: { id: number; name: string; starts_at: string; booked: number; checked_in: number }[];
}

// The QR code shown at the box's entrance, on a tablet or a screen: it changes every few minutes,
// so the page fetches the new one on its own, a little after each change...
export default function CheckinPoster({ enabled, qr, expires_at, sessions }: Props) {
    const { box } = usePage<SharedProps>().props;

    useEffect(() => {
        // The code is renewed 5 minutes before it expires; refresh soon after, and at least every 30 s for the counts...
        const renewal = new Date(expires_at).getTime() - 5 * 60_000 - Date.now() + 2_000;
        const id = setTimeout(
            () => router.reload({ only: ['qr', 'link', 'expires_at', 'sessions'] }),
            Math.max(2_000, Math.min(renewal, 30_000)),
        );
        return () => clearTimeout(id);
    }, [expires_at, sessions]);

    return (
        <div className="flex min-h-screen flex-col items-center bg-bg p-6 text-ink sm:p-10">
            <Head title="Pointage · QR code" />
            <header className="mb-8 flex w-full max-w-5xl flex-wrap items-center justify-between gap-4">
                <div className="flex items-center gap-4">
                    {box?.logo_url && <img src={box.logo_url} alt="" className="size-14 rounded-xl object-cover" />}
                    <div>
                        <div className="text-sm tracking-widest text-muted uppercase">{box?.name}</div>
                        <h1 className="h-display text-4xl sm:text-5xl">Pointe ta présence</h1>
                    </div>
                </div>
                <div className="flex gap-2">
                    <button className="btn" onClick={() => document.documentElement.requestFullscreen?.()}>
                        Plein écran
                    </button>
                    <Link href="/planning" className="btn btn-primary">
                        Retour
                    </Link>
                </div>
            </header>

            {!enabled ? (
                <div className="card max-w-xl p-6 text-center text-muted">
                    Le pointage par QR code n'est pas activé. Active-le dans{' '}
                    <Link href="/parametres" className="text-volt-text">
                        Paramètres box
                    </Link>
                    .
                </div>
            ) : (
                <div className="flex w-full max-w-5xl flex-col items-center gap-10 lg:flex-row lg:items-start lg:justify-center">
                    <div className="flex flex-col items-center gap-4">
                        <img
                            src={`data:image/svg+xml;utf8,${encodeURIComponent(qr)}`}
                            alt="QR code de pointage"
                            className="aspect-square w-[min(80vw,60vh)] rounded-3xl bg-white p-2"
                        />
                        <p className="flex items-center gap-2 text-lg text-muted">
                            <Icon name="qr" className="size-5" /> Scanne avec l'appareil photo de ton téléphone
                        </p>
                    </div>
                    <div className="w-full max-w-sm space-y-3">
                        <h2 className="text-sm tracking-widest text-muted uppercase">Pointage ouvert</h2>
                        {sessions.length === 0 ? (
                            <div className="card p-4 text-muted">Aucun cours en ce moment.</div>
                        ) : (
                            sessions.map((s) => (
                                <div key={s.id} className="card flex items-center justify-between gap-3 p-4">
                                    <div className="h-display text-2xl">
                                        {time(s.starts_at)} · {s.name || 'Cours'}
                                    </div>
                                    <div className="text-right">
                                        <div className="h-display text-3xl text-volt-text">
                                            {s.checked_in}/{s.booked}
                                        </div>
                                        <div className="text-xs text-muted">pointés</div>
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </div>
            )}
        </div>
    );
}
