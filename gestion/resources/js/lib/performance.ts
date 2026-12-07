import type { ExerciseCategory, Performance, ScoreType } from '@/lib/types';

// Scores are whole numbers in the unit of their type: grams, seconds, reps, metres, calories, or
// rounds with the extra reps beside them.
export const scoreTypes: { key: ScoreType; label: string; hint: string }[] = [
    { key: 'load', label: 'Charge (kg)', hint: 'plus lourd = mieux' },
    { key: 'time', label: 'Temps', hint: 'plus rapide = mieux' },
    { key: 'reps', label: 'Répétitions', hint: 'plus = mieux' },
    { key: 'distance', label: 'Distance (m)', hint: 'plus loin = mieux' },
    { key: 'rounds_reps', label: 'Rounds + reps', hint: 'plus = mieux' },
    { key: 'calories', label: 'Calories', hint: 'plus = mieux' },
];

export const scoreTypeLabel = (t: ScoreType) => scoreTypes.find((s) => s.key === t)?.label ?? t;

export const categories: { key: ExerciseCategory; label: string }[] = [
    { key: 'strength', label: 'Force' },
    { key: 'weightlifting', label: 'Haltérophilie' },
    { key: 'gymnastics', label: 'Gymnastique' },
    { key: 'cardio', label: 'Cardio' },
    { key: 'benchmark', label: 'Benchmark WOD' },
    { key: 'other', label: 'Autre' },
];

export const categoryLabel = (c: string) => categories.find((x) => x.key === c)?.label ?? c;

const number = (n: number, digits = 2) => new Intl.NumberFormat('fr-FR', { maximumFractionDigits: digits }).format(n);

export function formatScore(type: ScoreType, value: number, reps = 0) {
    switch (type) {
        case 'load':
            return `${number(value / 1000)} kg`;
        case 'time': {
            const h = Math.floor(value / 3600);
            const m = Math.floor((value % 3600) / 60);
            const s = String(value % 60).padStart(2, '0');
            return h ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
        }
        case 'distance':
            return `${number(value, 0)} m`;
        case 'rounds_reps':
            return reps ? `${value} rounds + ${reps}` : `${value} rounds`;
        case 'calories':
            return `${number(value, 0)} cal`;
        default:
            return `${number(value, 0)} reps`;
    }
}

export const lowerIsBetter = (type: ScoreType) => type === 'time';

// scoreOf is a single number to compare and chart, the extra reps of an AMRAP as a fraction of a round.
export const scoreOf = (p: Pick<Performance, 'score_type' | 'value' | 'reps'>) =>
    p.score_type === 'rounds_reps' ? p.value + Math.min(p.reps, 999) / 1000 : p.value;
