import type { Workout } from '@/lib/types';
import { blockSummary } from '@/lib/workout';

// WorkoutView prints a session's blocks; large is the whiteboard / TV size...
export default function WorkoutView({ workout, large, coachNotes = true }: { workout: Workout; large?: boolean; coachNotes?: boolean }) {
    return (
        <div className={large ? 'space-y-8' : 'space-y-3'}>
            <div className={`h-display ${large ? 'text-6xl' : 'text-2xl'}`}>{workout.title}</div>
            {(workout.blocks ?? []).map((block, i) => (
                <div key={i}>
                    <div className={`flex flex-wrap items-baseline gap-x-3 ${large ? 'mb-2' : ''}`}>
                        <span className={`font-semibold tracking-wider text-volt-text uppercase ${large ? 'text-2xl' : 'text-[11px]'}`}>{block.title}</span>
                        {blockSummary(block) && <span className={`text-muted ${large ? 'text-xl' : 'text-xs'}`}>{blockSummary(block)}</span>}
                    </div>
                    <p className={`whitespace-pre-line ${large ? 'text-4xl leading-snug font-medium' : 'text-sm'}`}>{block.content}</p>
                </div>
            ))}
            {coachNotes && workout.coach_notes && (
                <div className={`rounded-lg bg-surface-2 p-3 text-muted ${large ? 'text-xl' : 'text-xs'}`}>
                    <span className="font-semibold text-ink">Notes coach : </span>
                    {workout.coach_notes}
                </div>
            )}
        </div>
    );
}
