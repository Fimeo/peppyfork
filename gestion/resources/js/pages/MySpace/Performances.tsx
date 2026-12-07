import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { deletePerformance, HistoryList, PerformanceBoard, PerformanceForm } from '@/components/Performances';
import MemberLayout from '@/layouts/MemberLayout';
import { date, fullName } from '@/lib/format';
import { formatScore } from '@/lib/performance';
import type { Exercise, Performance, Workout } from '@/lib/types';
import { Badge, Card, Icon, Modal } from '@/lib/ui';

interface Props {
    exercises: Exercise[];
    performances: Performance[];
    wods: Workout[];
}

export default function MyPerformances({ exercises, performances, wods }: Props) {
    const [editing, setEditing] = useState<Performance | 'new' | null>(null);
    const close = () => setEditing(null);
    const scores = performances.filter((p) => p.workout_id).reverse();
    const scoreOn = (w: Workout) => performances.find((p) => p.workout_id === w.id);
    const coachNote = (p: Performance) =>
        p.entered_by && p.entered_by_id !== p.user_id ? `noté par ${fullName(p.entered_by)}` : null;

    return (
        <MemberLayout title="Mes perfs">
            <div className="mb-4 flex items-end justify-between gap-3">
                <h1 className="h-display text-4xl">Mes perfs</h1>
                <button className="btn btn-primary" onClick={() => setEditing('new')}>
                    <Icon name="plus" className="size-4" /> Noter une perf
                </button>
            </div>

            {wods.length > 0 && (
                <Card title="WODs récents" className="mb-4" padded={false}>
                    <ul className="divide-y divide-line">
                        {wods.map((w) => {
                            const mine = scoreOn(w);
                            return (
                                <li key={w.id}>
                                    <Link
                                        href={`/espace/wods/${w.id}`}
                                        className="flex items-center justify-between gap-3 px-4 py-3 hover:bg-surface-2"
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate font-semibold">
                                                {w.title || 'WOD du jour'}
                                            </span>
                                            <span className="text-xs text-muted">{date(w.date)}</span>
                                        </span>
                                        {mine ? (
                                            <span className="flex items-center gap-2 text-sm">
                                                <span className="font-semibold">
                                                    {formatScore(mine.score_type, mine.value, mine.reps)}
                                                </span>
                                                <Badge tone={mine.rx ? 'ok' : 'muted'}>
                                                    {mine.rx ? 'RX' : 'Scaled'}
                                                </Badge>
                                            </span>
                                        ) : (
                                            <Badge tone="volt">Noter mon score</Badge>
                                        )}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </Card>
            )}

            <Card title="Mes records" className="mb-4">
                <PerformanceBoard performances={performances} onEdit={setEditing} entries={coachNote} />
            </Card>

            {scores.length > 0 && (
                <Card title="Mes scores WOD">
                    <HistoryList list={scores.slice(0, 20)} onEdit={setEditing} entries={coachNote} />
                </Card>
            )}

            <Modal
                open={editing !== null}
                onClose={close}
                title={editing === 'new' ? 'Noter une performance' : 'Modifier la performance'}
            >
                {editing === 'new' && (
                    <PerformanceForm exercises={exercises} url="/espace/performances" onDone={close} />
                )}
                {editing && editing !== 'new' && (
                    <PerformanceForm
                        key={editing.id}
                        exercises={exercises}
                        performance={editing}
                        url={`/espace/performances/${editing.id}`}
                        onDone={close}
                        onDelete={() => deletePerformance(`/espace/performances/${editing.id}`, close)}
                    />
                )}
            </Modal>
        </MemberLayout>
    );
}
