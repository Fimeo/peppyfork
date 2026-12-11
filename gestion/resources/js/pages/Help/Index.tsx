import { Link, usePage } from '@inertiajs/react';
import { lazy, Suspense, useMemo, useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import MemberLayout from '@/layouts/MemberLayout';
import { audiences, journeys, type Audience, type Journey, type Shot } from '@/lib/help';
import type { SharedProps } from '@/lib/types';
import { Badge, Card, Empty, Icon, Modal, PageHeader } from '@/lib/ui';

// The player weighs about 55 KB: only fetched when someone opens a demo.
const DemoPlayer = lazy(() => import('@/components/DemoPlayer'));

interface Feature {
    name: string;
    label: string;
    about: string;
    on: boolean;
}

interface Props {
    audience: 'team' | 'member';
    catalogue: Feature[];
}

const teamAudiences: Audience[] = ['coach', 'desk', 'manager'];

const plain = (text: string) => text.toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '');

export default function HelpIndex({ audience, catalogue }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const team = audience === 'team';
    const [who, setWho] = useState<Audience | 'all'>(team ? (auth.user?.role === 'coach' ? 'coach' : 'all') : 'member');
    const [query, setQuery] = useState('');
    const [viewing, setViewing] = useState<Shot | null>(null);
    const [playing, setPlaying] = useState<Journey | null>(null);

    const on = useMemo(() => new Set(catalogue.filter((f) => f.on).map((f) => f.name)), [catalogue]);
    const shown = journeys.filter((j) => {
        if (j.feature && !on.has(j.feature)) return false;
        if (team ? j.audience.every((a) => a === 'member') : !j.audience.includes('member')) return false;
        if (who !== 'all' && !j.audience.includes(who)) return false;
        const q = plain(query.trim());
        return !q || plain([j.title, j.summary, ...j.steps].join(' ')).includes(q);
    });

    const Layout = team ? AppLayout : MemberLayout;

    return (
        <Layout title="Aide">
            <PageHeader title="Aide" subtitle="Les parcours pas à pas, avec des captures de la box de démonstration" />

            <div className="mb-4 flex flex-wrap items-center gap-2">
                <label className="relative min-w-0 flex-1 sm:max-w-sm">
                    <span className="sr-only">Rechercher dans l’aide</span>
                    <Icon
                        name="search"
                        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
                    />
                    <input
                        type="search"
                        className="input w-full pl-9"
                        placeholder="Rechercher : réserver, facture, IBAN…"
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                    />
                </label>
                {team && (
                    <div className="flex flex-wrap gap-1" role="group" aria-label="Rôle">
                        {(['all', ...teamAudiences] as const).map((a) => (
                            <button
                                key={a}
                                className={`btn btn-sm ${who === a ? 'btn-primary' : ''}`}
                                aria-pressed={who === a}
                                onClick={() => setWho(a)}
                            >
                                {a === 'all' ? 'Tous' : audiences[a]}
                            </button>
                        ))}
                    </div>
                )}
            </div>

            <div className="grid grid-cols-[minmax(0,1fr)] gap-4">
                {shown.length === 0 && <Empty>Aucun parcours ne correspond à cette recherche.</Empty>}
                {shown.map((j) => (
                    <JourneyCard key={j.id} journey={j} team={team} onView={setViewing} onPlay={setPlaying} />
                ))}
            </div>

            {team && (
                <Card title="Les fonctionnalités" className="mt-6" padded={false}>
                    <ul className="divide-y divide-line">
                        {catalogue.map((f) => (
                            <li key={f.name} className="flex items-start justify-between gap-3 px-4 py-3">
                                <div className="min-w-0">
                                    <p className="font-semibold">{f.label}</p>
                                    <p className="text-sm text-muted">{f.about}</p>
                                </div>
                                <Badge tone={f.on ? 'ok' : 'muted'}>{f.on ? 'Activée' : 'Désactivée'}</Badge>
                            </li>
                        ))}
                    </ul>
                    {auth.user?.is_admin && (
                        <p className="border-t border-line px-4 py-3 text-sm">
                            <Link href="/parametres/fonctionnalites" className="link">
                                Choisir les fonctionnalités de la box
                            </Link>
                        </p>
                    )}
                </Card>
            )}

            <Modal open={viewing !== null} onClose={() => setViewing(null)} title={viewing?.caption ?? ''} wide>
                {viewing && (
                    <img src={viewing.src} alt={viewing.caption} className="w-full rounded-lg border border-line" />
                )}
            </Modal>

            <Modal
                open={playing !== null}
                onClose={() => setPlaying(null)}
                title={playing?.title ?? ''}
                wide={playing?.demo?.phone ? true : 'xl'}
            >
                {playing?.demo && (
                    <Suspense fallback={<p className="py-10 text-center text-muted">Chargement de la démo…</p>}>
                        <DemoPlayer demo={playing.demo} />
                    </Suspense>
                )}
                <p className="mt-3 text-sm text-muted">Cliquez sur les points lumineux pour avancer dans la démo.</p>
            </Modal>
        </Layout>
    );
}

function JourneyCard({
    journey: j,
    team,
    onView,
    onPlay,
}: {
    journey: Journey;
    team: boolean;
    onView: (shot: Shot) => void;
    onPlay: (journey: Journey) => void;
}) {
    return (
        <Card
            title={j.title}
            actions={
                team && (
                    <div className="flex flex-wrap gap-1">
                        {j.audience.map((a) => (
                            <Badge key={a}>{audiences[a]}</Badge>
                        ))}
                    </div>
                )
            }
        >
            <p className="text-muted">{j.summary}</p>
            <ol className="mt-3 list-decimal space-y-1.5 pl-5">
                {j.steps.map((s) => (
                    <li key={s}>{s}</li>
                ))}
            </ol>
            {j.shots.length > 0 && (
                <div className="mt-4 flex gap-3 overflow-x-auto pb-1">
                    {j.shots.map((s) => (
                        <button
                            key={s.src}
                            className="w-56 shrink-0 text-left"
                            onClick={() => onView(s)}
                            aria-label={`Agrandir : ${s.caption}`}
                        >
                            <img
                                src={s.src}
                                alt=""
                                loading="lazy"
                                className="aspect-[4/3] w-full rounded-lg border border-line object-cover object-top"
                            />
                            <span className="mt-1 block text-xs text-muted">{s.caption}</span>
                        </button>
                    ))}
                </div>
            )}
            <div className="mt-4 flex flex-wrap gap-2">
                {j.demo && (
                    <button className="btn btn-primary btn-sm" onClick={() => onPlay(j)}>
                        <Icon name="play" className="size-4" /> Voir la démo
                    </button>
                )}
                {j.link && (
                    <Link href={j.link} className="btn btn-sm">
                        Y aller <Icon name="send" className="size-4" />
                    </Link>
                )}
            </div>
        </Card>
    );
}
