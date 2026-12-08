import type { WorkoutBlock, WorkoutVisibility } from '@/lib/types';

// The parts a session is made of. Each one is written as free text: the "macros" only set its
// kind, format and time cap, or insert a ready-made line in the text.
export const blockKinds = [
    { kind: 'warmup', title: 'Échauffement' },
    { kind: 'mobility', title: 'Mobilité' },
    { kind: 'skill', title: 'Skill' },
    { kind: 'strength', title: 'Force' },
    { kind: 'weightlifting', title: 'Haltéro' },
    { kind: 'metcon', title: 'WOD' },
    { kind: 'accessory', title: 'Accessoires' },
    { kind: 'cooldown', title: 'Retour au calme' },
] as const;

export const formats: { key: string; label: string; template: string; cap?: number }[] = [
    { key: 'for_time', label: 'For Time', template: '', cap: 12 },
    { key: 'amrap', label: 'AMRAP', template: '', cap: 12 },
    { key: 'emom', label: 'EMOM', template: 'Min 1 : \nMin 2 : ', cap: 10 },
    { key: 'e2mom', label: 'E2MOM', template: 'Toutes les 2 min × 5 :\n', cap: 10 },
    { key: 'tabata', label: 'Tabata', template: '8 × 20 s / 10 s :\n', cap: 4 },
    { key: 'rounds', label: 'Rounds', template: '5 rounds :\n', cap: 20 },
    { key: 'chipper', label: 'Chipper', template: '50 \n40 \n30 \n20 \n10 ', cap: 25 },
    { key: 'intervals', label: 'Intervalles', template: '5 × (3 min de travail / 1 min de repos) :\n', cap: 20 },
    { key: 'ladder', label: 'Échelle', template: '1-2-3-4… :\n', cap: 10 },
    { key: 'max', label: 'Max reps', template: '', cap: 5 },
    { key: 'sets', label: 'Séries', template: '5 × 5 @ 75 %\nRepos 2 min' },
];

export const formatLabel = (key?: string) => formats.find((f) => f.key === key)?.label;

export const kindTitle = (kind: string) => blockKinds.find((k) => k.kind === kind)?.title ?? kind;

// One-click lines for the text of a block...
export const snippets = [
    '21-15-9',
    '5 × 5 @ 75 %',
    '3 × 10',
    '1 RM du jour',
    'Repos 2 min',
    'En binôme',
    'En équipe de 3',
    'Scaling : ',
    'RX : ',
];

// A few classic benchmark sessions, to start from...
export const benchmarks: { name: string; format: string; cap: number; content: string }[] = [
    { name: 'Fran', format: 'for_time', cap: 10, content: '21-15-9\nThrusters 43/30 kg\nTractions' },
    { name: 'Grace', format: 'for_time', cap: 8, content: '30 clean & jerks 61/43 kg' },
    { name: 'Helen', format: 'rounds', cap: 18, content: '3 rounds :\n400 m run\n21 KB swings 24/16 kg\n12 tractions' },
    { name: 'Cindy', format: 'amrap', cap: 20, content: '5 tractions\n10 pompes\n15 air squats' },
    { name: 'Annie', format: 'for_time', cap: 12, content: '50-40-30-20-10\nDouble unders\nSit-ups' },
    { name: 'Karen', format: 'for_time', cap: 15, content: '150 wall balls 9/6 kg' },
    { name: 'Diane', format: 'for_time', cap: 12, content: '21-15-9\nDeadlifts 102/70 kg\nHandstand push-ups' },
    {
        name: 'Murph',
        format: 'for_time',
        cap: 60,
        content: '1 mile run\n100 tractions\n200 pompes\n300 air squats\n1 mile run\n(gilet 9/6 kg en RX)',
    },
];

// Ready-made session structures for a new day...
export const structures: { name: string; blocks: WorkoutBlock[] }[] = [
    {
        name: 'Classique',
        blocks: [
            { kind: 'warmup', title: 'Échauffement', content: '' },
            { kind: 'strength', title: 'Force', format: 'sets', content: '' },
            { kind: 'metcon', title: 'WOD', format: 'for_time', time_cap_min: 12, content: '' },
        ],
    },
    {
        name: 'Skill + WOD',
        blocks: [
            { kind: 'warmup', title: 'Échauffement', content: '' },
            { kind: 'skill', title: 'Skill', format: 'emom', time_cap_min: 10, content: '' },
            { kind: 'metcon', title: 'WOD', format: 'amrap', time_cap_min: 15, content: '' },
        ],
    },
    {
        name: 'Haltéro',
        blocks: [
            { kind: 'mobility', title: 'Mobilité', content: '' },
            { kind: 'weightlifting', title: 'Haltéro', format: 'sets', content: '' },
            { kind: 'accessory', title: 'Accessoires', content: '' },
        ],
    },
    {
        name: 'Endurance',
        blocks: [
            { kind: 'warmup', title: 'Échauffement', content: '' },
            { kind: 'metcon', title: 'WOD', format: 'intervals', time_cap_min: 30, content: '' },
            { kind: 'cooldown', title: 'Retour au calme', content: '' },
        ],
    },
];

export const visibilities: { key: WorkoutVisibility; label: string; hint: string; tone: string }[] = [
    { key: 'draft', label: 'Brouillon', hint: 'Visible par les gérants et son auteur', tone: 'warn' },
    { key: 'coaches', label: 'Coachs', hint: "L'équipe le voit pour préparer le cours et le tableau", tone: 'info' },
    { key: 'members', label: 'Adhérents', hint: 'Aussi visible des adhérents (selon leur formule)', tone: 'ok' },
];

export type WorkoutStatus = WorkoutVisibility | 'empty';

// The state of a class type's (or class's) programming for a day, as the week and the day show it.
export const statuses: Record<WorkoutStatus, { label: string; tone: string }> = {
    empty: { label: 'Vide', tone: 'muted' },
    draft: { label: 'Brouillon', tone: 'warn' },
    coaches: { label: 'Coachs', tone: 'info' },
    members: { label: 'Adhérents', tone: 'ok' },
};

export function addDays(iso: string, n: number) {
    const d = new Date(iso.slice(0, 10) + 'T12:00:00Z');
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

export const dayLabel = (iso: string, weekday: 'long' | 'short' = 'long') =>
    new Intl.DateTimeFormat('fr-FR', { weekday, day: 'numeric', month: 'long', timeZone: 'UTC' }).format(
        new Date(iso.slice(0, 10) + 'T12:00:00Z'),
    );

export function blockSummary(b: WorkoutBlock) {
    return [formatLabel(b.format), b.time_cap_min ? `Cap ${b.time_cap_min} min` : null].filter(Boolean).join(' · ');
}
