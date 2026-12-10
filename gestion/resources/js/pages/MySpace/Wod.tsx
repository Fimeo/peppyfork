import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { MediaGrid, memberMediaActions } from '@/components/Media';
import { deletePerformance, PerformanceForm, WodScoreForm } from '@/components/Performances';
import WorkoutView from '@/components/WorkoutView';
import MemberLayout from '@/layouts/MemberLayout';
import { date } from '@/lib/format';
import { formatScore, scoreTypeLabel } from '@/lib/performance';
import type { LeaderboardEntry, MediaItem, Performance, SharedProps, Workout } from '@/lib/types';
import { Badge, Card, Icon, Modal } from '@/lib/ui';

interface Props {
    workout: Workout;
    score: Performance | null;
    leaderboard: LeaderboardEntry[] | null;
    photos: { workout: MediaItem[]; day: MediaItem[] };
}

export default function MyWod({ workout, score, leaderboard, photos }: Props) {
    const actions = memberMediaActions(usePage<SharedProps>().props.auth.user?.id);
    const [editing, setEditing] = useState(false);
    const close = () => setEditing(false);
    const type = workout.score_type!;

    return (
        <MemberLayout title={workout.title || 'WOD'}>
            <Link
                href="/espace/performances"
                className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink"
            >
                <Icon name="chevronLeft" className="size-4" /> Mes perfs
            </Link>
            <div className="mb-4">
                <div className="text-sm text-muted">WOD du {date(workout.date)}</div>
                <h1 className="h-display text-4xl">{workout.title || 'WOD du jour'}</h1>
                <div className="mt-1 text-xs text-faint">Score : {scoreTypeLabel(type)}</div>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-5">
                <div className="space-y-4 md:col-span-3">
                    <Card title="Mon score">
                        {score ? (
                            <div className="flex items-center justify-between gap-3">
                                <div>
                                    <div className="h-display text-3xl text-volt-text">
                                        {formatScore(score.score_type, score.value, score.reps)}
                                    </div>
                                    <div className="text-xs text-muted">
                                        {score.rx ? 'RX' : 'Scaled'}
                                        {score.note && ` · ${score.note}`}
                                    </div>
                                </div>
                                <button className="btn btn-sm" onClick={() => setEditing(true)}>
                                    <Icon name="edit" className="size-4" /> Modifier
                                </button>
                            </div>
                        ) : (
                            <WodScoreForm workoutId={workout.id} type={type} />
                        )}
                    </Card>
                    <Card title="Séance">
                        <WorkoutView workout={workout} coachNotes={false} />
                        <div className="mt-3">
                            <MediaGrid media={photos.workout} actions={actions} />
                        </div>
                    </Card>
                    {photos.day.length > 0 && (
                        <Card title={`Photos des cours du jour (${photos.day.length})`}>
                            <MediaGrid media={photos.day} actions={actions} />
                        </Card>
                    )}
                </div>
                <div className="md:col-span-2">
                    <Card title="Classement du jour" padded={leaderboard === null || leaderboard.length === 0}>
                        {leaderboard === null ? (
                            <p className="text-sm text-muted">Le classement n'est pas visible avec ta formule.</p>
                        ) : leaderboard.length === 0 ? (
                            <p className="text-sm text-muted">Personne n'a encore noté son score : lance-toi !</p>
                        ) : (
                            <ol className="divide-y divide-line text-sm">
                                {leaderboard.map((e, i) => (
                                    <li
                                        key={i}
                                        className={`flex items-center justify-between gap-2 px-4 py-2.5 ${e.mine ? 'bg-volt/10' : ''}`}
                                    >
                                        <span className="flex min-w-0 items-center gap-3">
                                            <span className="w-6 text-right font-bold text-muted">{e.rank}</span>
                                            <span className="truncate">{e.mine ? 'Toi' : e.name}</span>
                                        </span>
                                        <span className="flex shrink-0 items-center gap-2">
                                            <span className="font-semibold">
                                                {formatScore(e.score_type, e.value, e.reps)}
                                            </span>
                                            <Badge tone={e.rx ? 'ok' : 'muted'}>{e.rx ? 'RX' : 'Sc.'}</Badge>
                                        </span>
                                    </li>
                                ))}
                            </ol>
                        )}
                    </Card>
                </div>
            </div>

            <Modal open={editing} onClose={close} title="Modifier mon score">
                {score && (
                    <PerformanceForm
                        exercises={[]}
                        performance={{ ...score, workout }}
                        url={`/espace/performances/${score.id}`}
                        onDone={close}
                        onDelete={() => deletePerformance(`/espace/performances/${score.id}`, close)}
                    />
                )}
            </Modal>
        </MemberLayout>
    );
}
