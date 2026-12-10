import { Link, router } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { Bars, Columns, Heatmap, Legend, Lines, series } from '@/components/Charts';
import AppLayout from '@/layouts/AppLayout';
import { date, dateTime, euros } from '@/lib/format';
import { Badge, Card, Empty, Icon, PageHeader } from '@/lib/ui';

interface Period {
    from: string;
    until: string;
}

interface Summary {
    revenue: number;
    revenue_no_shop: number;
    mrr: number;
    arpu: number;
    active_start: number;
    active_end: number;
    new: number;
    lost: number;
    churn_pc: number;
    retention_pc: number;
    fill_pc: number;
    attendance_pc: number;
    classes: number;
    visits: number;
    sessions_per_week: number;
}

interface RevenueMonth {
    month: string;
    formulas: number;
    fees: number;
    dropins: number;
    shop: number;
    other: number;
    total: number;
}

interface Load {
    key: string;
    label: string;
    color?: string;
    weekday?: number;
    hour?: number;
    classes: number;
    capacity: number;
    booked: number;
    present: number;
    absent: number;
    late_cancels: number;
    fill_pc: number;
    attendance_pc: number;
    average_booked: number;
}

interface Person {
    user_id: number;
    first_name: string;
    last_name: string;
}

interface Report {
    period: Period;
    previous: Period;
    chart: Period;
    summary: Summary;
    before: Summary;
    revenue: RevenueMonth[];
    forecast: { month: string; scheduled: number; pending: number; total: number }[];
    mrr: { day: string; mrr: number; payers: number; members: number }[];
    members: { month: string; active: number; new: number; lost: number }[];
    departures: (Person & {
        last_day: string;
        offer: string;
        kind: string;
        resiliated: boolean;
        payment_late: boolean;
    })[];
    classes: { total: Load; by_type: Load[]; by_slot: Load[]; by_weekday: Load[]; heatmap: Load[]; by_coach: Load[] };
    attendance: (Person & {
        offer: string;
        since: string;
        visits: number;
        per_week: number;
        last_visit: string | null;
    })[];
    inactive: (Person & { offer: string; last_visit: string | null; days: number | null })[];
}

interface Props {
    kind: 'mois' | 'trimestre' | 'annee' | 'perso';
    report: Report;
    today: string;
}

const kinds = [
    { key: 'mois', label: 'Mois' },
    { key: 'trimestre', label: 'Trimestre' },
    { key: 'annee', label: 'Année' },
    { key: 'perso', label: 'Personnalisée' },
] as const;

const revenueSeries = [
    { key: 'formulas', label: 'Formules' },
    { key: 'fees', label: "Frais d'inscription" },
    { key: 'dropins', label: 'Drop-in / essai' },
    { key: 'shop', label: 'Boutique' },
    { key: 'other', label: 'Autres' },
] as const;

const monthFmt = new Intl.DateTimeFormat('fr-FR', { month: 'short', year: '2-digit', timeZone: 'UTC' });
const monthLabel = (ym: string) => monthFmt.format(new Date(ym.slice(0, 7) + '-01T12:00:00Z'));
const longMonth = new Intl.DateTimeFormat('fr-FR', { month: 'long', year: 'numeric', timeZone: 'UTC' });

function addDays(iso: string, n: number) {
    const d = new Date(iso + 'T12:00:00Z');
    d.setUTCDate(d.getUTCDate() + n);
    return d.toISOString().slice(0, 10);
}

function addMonths(iso: string, n: number) {
    const d = new Date(iso.slice(0, 7) + '-01T12:00:00Z');
    d.setUTCMonth(d.getUTCMonth() + n);
    return d.toISOString().slice(0, 10);
}

function periodLabel(kind: string, p: Period) {
    const from = new Date(p.from + 'T12:00:00Z');
    if (kind === 'mois') return longMonth.format(from);
    if (kind === 'trimestre') return `${Math.floor(from.getUTCMonth() / 3) + 1}ᵉ trimestre ${from.getUTCFullYear()}`;
    if (kind === 'annee') return String(from.getUTCFullYear());
    return `du ${date(p.from)} au ${date(addDays(p.until, -1))}`;
}

const compactEuros = (cents: number) => {
    const e = cents / 100;
    if (e >= 10000) return `${Math.round(e / 1000)} k€`;
    if (e >= 1000) return `${(e / 1000).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} k€`;
    return `${Math.round(e)} €`;
};
const pct = (n: number) => `${n.toLocaleString('fr-FR', { maximumFractionDigits: 1 })} %`;
const num = (n: number) => n.toLocaleString('fr-FR', { maximumFractionDigits: 1 });

// Delta compares with the previous period; up is good unless the measure says otherwise.
function Delta({
    now,
    before,
    format,
    downIsGood,
}: {
    now: number;
    before: number;
    format: (n: number) => string;
    downIsGood?: boolean;
}) {
    const diff = now - before;
    if (Math.abs(diff) < 1e-9) return <span className="text-muted">= période précédente</span>;
    const good = diff > 0 !== !!downIsGood;
    return (
        <span className="inline-flex items-center gap-1">
            <Icon name={diff > 0 ? 'arrowUp' : 'arrowDown'} className={`size-3 ${good ? 'text-ok' : 'text-danger'}`} />
            <span className="text-ink">
                {diff > 0 ? '+' : '−'}
                {format(Math.abs(diff))}
            </span>
            <span className="text-muted">vs {format(before)}</span>
        </span>
    );
}

function Tile({ label, value, children }: { label: string; value: ReactNode; children?: ReactNode }) {
    return (
        <div className="card p-4">
            <div className="label">{label}</div>
            <div className="text-2xl font-semibold">{value}</div>
            {children && <div className="mt-1 text-xs">{children}</div>}
        </div>
    );
}

function Export({ table, query, label = 'CSV' }: { table: string; query: string; label?: string }) {
    return (
        <a className="btn btn-sm" href={`/statistiques/export/${table}?${query}`} title="Exporter en CSV">
            <Icon name="download" className="size-4" /> {label}
        </a>
    );
}

function DataTable({
    head,
    rows,
    summary = 'Voir le tableau',
}: {
    head: string[];
    rows: ReactNode[][];
    summary?: string;
}) {
    return (
        <details className="mt-3 text-sm">
            <summary className="cursor-pointer text-xs font-semibold text-muted hover:text-ink">{summary}</summary>
            <div className="mt-2 overflow-x-auto">
                <table className="tbl">
                    <thead>
                        <tr>
                            {head.map((h, i) => (
                                <th key={h} className={i > 0 ? 'text-right' : ''}>
                                    {h}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((r, i) => (
                            <tr key={i}>
                                {r.map((c, j) => (
                                    <td key={j} className={j > 0 ? 'text-right tabular-nums' : ''}>
                                        {c}
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </details>
    );
}

function LoadTable({ rows, first }: { rows: Load[]; first: string }) {
    if (rows.length === 0) return <Empty>Aucun cours sur la période.</Empty>;
    return (
        <div className="overflow-x-auto">
            <table className="tbl">
                <thead>
                    <tr>
                        <th>{first}</th>
                        <th className="text-right">Cours</th>
                        <th className="text-right">Moy. inscrits</th>
                        <th className="text-right">Remplissage</th>
                        <th className="text-right">Présence</th>
                        <th className="text-right">Absents</th>
                        <th className="text-right">Annul. tardives</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((l) => (
                        <tr key={l.key}>
                            <td>
                                <span className="flex items-center gap-2">
                                    {l.color && (
                                        <span className="size-2.5 rounded-full" style={{ background: l.color }} />
                                    )}
                                    {l.label}
                                </span>
                            </td>
                            <td className="text-right tabular-nums">{l.classes}</td>
                            <td className="text-right tabular-nums">
                                {num(l.average_booked)}{' '}
                                <span className="text-faint">/ {num(l.capacity / Math.max(1, l.classes))}</span>
                            </td>
                            <td className="text-right tabular-nums">{pct(l.fill_pc)}</td>
                            <td className="text-right tabular-nums">{pct(l.attendance_pc)}</td>
                            <td className="text-right tabular-nums">{l.absent}</td>
                            <td className="text-right tabular-nums">{l.late_cancels}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

const name = (p: Person) => `${p.first_name} ${p.last_name}`.trim();

export default function Statistics({ kind, report, today }: Props) {
    const { period, previous, summary: s, before: b } = report;
    const [from, setFrom] = useState(period.from);
    const [to, setTo] = useState(addDays(period.until, -1));
    const query =
        kind === 'perso'
            ? `periode=perso&du=${period.from}&au=${addDays(period.until, -1)}`
            : `periode=${kind}&du=${period.from}`;
    const go = (params: Record<string, string>) => router.get('/statistiques', params, { preserveScroll: true });
    const shift = (n: number) => {
        if (kind === 'perso') {
            const days = Math.round((Date.parse(period.until) - Date.parse(period.from)) / 86400000);
            go({ periode: 'perso', du: addDays(period.from, n * days), au: addDays(period.until, n * days - 1) });
        } else {
            go({
                periode: kind,
                du: addMonths(period.from, n * (kind === 'mois' ? 1 : kind === 'trimestre' ? 3 : 12)),
            });
        }
    };

    // The coming dues stack on top of the running month and fill the months after it, when the chart reaches today.
    const months = report.revenue.map((r) => r.month);
    const forecast = months.includes(today.slice(0, 7)) ? report.forecast : [];
    const columns = [...new Set([...months, ...forecast.map((f) => f.month)])].sort();
    const revenueData = revenueSeries
        .map((r, i) => ({
            key: r.key,
            label: r.label,
            color: series[i],
            values: columns.map((m) => report.revenue.find((x) => x.month === m)?.[r.key] ?? 0),
        }))
        .filter((r) => r.key !== 'other' || r.values.some((v) => v > 0));
    const revenueChart = [
        ...revenueData,
        {
            key: 'forecast',
            label: 'Prévu',
            color: series[0],
            hatched: true,
            values: columns.map((m) => forecast.find((f) => f.month === m)?.total ?? 0),
        },
    ];
    const currentCollected = report.revenue.find((r) => r.month === today.slice(0, 7))?.total ?? 0;
    const departing = report.departures;

    return (
        <AppLayout title="Statistiques">
            <PageHeader
                title="Statistiques"
                subtitle={
                    <>
                        <span className="capitalize">{periodLabel(kind, period)}</span>, comparé à{' '}
                        <span>{periodLabel(kind, previous)}</span>
                        {period.until > today && ' · période en cours, comptée jusqu’à aujourd’hui'}
                    </>
                }
            />

            <div className="mb-5 flex flex-wrap items-center gap-2">
                <div className="flex rounded-xl border border-line bg-surface p-0.5">
                    {kinds.map((k) => (
                        <button
                            key={k.key}
                            className={`rounded-lg px-3 py-1.5 text-sm font-semibold ${kind === k.key ? 'bg-volt text-volt-ink' : 'text-muted hover:text-ink'}`}
                            onClick={() =>
                                k.key === 'perso'
                                    ? go({ periode: 'perso', du: period.from, au: addDays(period.until, -1) })
                                    : go({ periode: k.key, du: period.from })
                            }
                            aria-pressed={kind === k.key}
                        >
                            {k.label}
                        </button>
                    ))}
                </div>
                <div className="flex">
                    <button className="btn rounded-r-none" onClick={() => shift(-1)} aria-label="Période précédente">
                        <Icon name="chevronLeft" className="size-4" />
                    </button>
                    <button
                        className="btn rounded-l-none border-l-0"
                        onClick={() => shift(1)}
                        aria-label="Période suivante"
                    >
                        <Icon name="chevronRight" className="size-4" />
                    </button>
                </div>
                {kind === 'perso' && (
                    <form
                        className="flex flex-wrap items-center gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            go({ periode: 'perso', du: from, au: to });
                        }}
                    >
                        <input
                            type="date"
                            className="field w-auto"
                            value={from}
                            onChange={(e) => setFrom(e.target.value)}
                            aria-label="Du"
                        />
                        <span className="text-sm text-muted">au</span>
                        <input
                            type="date"
                            className="field w-auto"
                            value={to}
                            min={from}
                            onChange={(e) => setTo(e.target.value)}
                            aria-label="Au"
                        />
                        <button className="btn btn-primary">Afficher</button>
                    </form>
                )}
            </div>

            <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Tile label="Encaissé" value={euros(s.revenue)}>
                    <Delta now={s.revenue} before={b.revenue} format={euros} />
                </Tile>
                <Tile label="MRR (revenu récurrent mensuel)" value={euros(s.mrr)}>
                    <Delta now={s.mrr} before={b.mrr} format={euros} />
                </Tile>
                <Tile label="Revenu moyen / adhérent / mois" value={euros(s.arpu)}>
                    <Delta now={s.arpu} before={b.arpu} format={euros} />
                </Tile>
                <Tile label="Adhérents actifs" value={s.active_end}>
                    <Delta now={s.active_end} before={b.active_end} format={num} />
                </Tile>
                <Tile label="Arrivées / départs" value={`+${s.new} / −${s.lost}`}>
                    <Delta now={s.new - s.lost} before={b.new - b.lost} format={num} />
                </Tile>
                <Tile label="Taux d'attrition" value={pct(s.churn_pc)}>
                    <Delta now={s.churn_pc} before={b.churn_pc} format={pct} downIsGood />
                    <div className="mt-0.5 text-muted">Rétention {pct(s.retention_pc)}</div>
                </Tile>
                <Tile label="Remplissage des cours" value={pct(s.fill_pc)}>
                    <Delta now={s.fill_pc} before={b.fill_pc} format={pct} />
                    <div className="mt-0.5 text-muted">
                        Présence {pct(s.attendance_pc)} · {s.classes} cours
                    </div>
                </Tile>
                <Tile label="Séances / semaine / adhérent" value={num(s.sessions_per_week)}>
                    <Delta now={s.sessions_per_week} before={b.sessions_per_week} format={num} />
                </Tile>
            </div>

            <div className="grid grid-cols-1 gap-5 xl:grid-cols-3">
                <Card
                    title="Encaissements et prévisions"
                    className="xl:col-span-2"
                    actions={
                        <span className="flex flex-wrap justify-end gap-2">
                            <Export table="revenus" query={query} label="Encaissements" />
                            <Export table="previsions" query={query} label="Prévisions" />
                        </span>
                    }
                >
                    <Legend
                        items={[
                            ...revenueData.map((r) => ({ label: r.label, color: r.color })),
                            { label: 'Prévu (échéances à venir)', color: series[0], hatched: true },
                        ]}
                    />
                    <Columns
                        label="Encaissements par mois et par nature, puis prévisions"
                        labels={columns.map(monthLabel)}
                        data={revenueChart}
                        format={compactEuros}
                    />
                    <p className="mt-2 text-xs text-muted">
                        Les colonnes hachurées sont prévues : échéances des abonnements en cours (hors pauses, jusqu'à
                        leur date de fin) et paiements déjà émis non encaissés. Ce mois-ci, {euros(currentCollected)}{' '}
                        déjà encaissés.
                    </p>
                    <DataTable
                        head={['Mois', ...revenueData.map((r) => r.label), 'Total']}
                        rows={report.revenue.map((r) => [
                            monthLabel(r.month),
                            ...revenueData.map((d) => euros(r[d.key as keyof RevenueMonth] as number)),
                            euros(r.total),
                        ])}
                    />
                    <DataTable
                        summary="Voir les prévisions"
                        head={['Mois', 'Échéances', 'Déjà émis', 'Total prévu']}
                        rows={report.forecast.map((f) => [
                            monthLabel(f.month),
                            euros(f.scheduled),
                            euros(f.pending),
                            euros(f.total),
                        ])}
                    />
                </Card>

                <Card title="MRR" actions={<Export table="mrr" query={query} />}>
                    <p className="mb-3 text-xs text-muted">
                        Somme des abonnements mensuels en cours en fin de mois (prix de chaque abonné, hors pauses).
                    </p>
                    <Lines
                        label="MRR en fin de mois"
                        labels={report.mrr.map((m) => monthLabel(m.day))}
                        data={[{ key: 'mrr', label: 'MRR', color: series[0], values: report.mrr.map((m) => m.mrr) }]}
                        format={compactEuros}
                    />
                    <DataTable
                        head={['Fin de mois', 'MRR', 'Abonnés mensuels', 'Adhérents actifs']}
                        rows={report.mrr.map((m) => [date(m.day), euros(m.mrr), m.payers, m.members])}
                    />
                </Card>

                <Card title="Adhérents" className="xl:col-span-2" actions={<Export table="adherents" query={query} />}>
                    <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
                        <div>
                            <div className="label">Actifs en fin de mois</div>
                            <Lines
                                label="Adhérents actifs en fin de mois"
                                labels={report.members.map((m) => monthLabel(m.month))}
                                data={[
                                    {
                                        key: 'active',
                                        label: 'Actifs',
                                        color: series[0],
                                        values: report.members.map((m) => m.active),
                                    },
                                ]}
                                format={(n) => String(Math.round(n))}
                                height={200}
                            />
                        </div>
                        <div>
                            <div className="label">Arrivées et départs</div>
                            <Legend
                                items={[
                                    { label: 'Arrivées', color: series[0] },
                                    { label: 'Départs', color: series[1] },
                                ]}
                            />
                            <Columns
                                label="Arrivées et départs par mois"
                                stacked={false}
                                labels={report.members.map((m) => monthLabel(m.month))}
                                data={[
                                    {
                                        key: 'new',
                                        label: 'Arrivées',
                                        color: series[0],
                                        values: report.members.map((m) => m.new),
                                    },
                                    {
                                        key: 'lost',
                                        label: 'Départs',
                                        color: series[1],
                                        values: report.members.map((m) => m.lost),
                                    },
                                ]}
                                format={(n) => String(Math.round(n))}
                                height={176}
                            />
                        </div>
                    </div>
                    <p className="mt-2 text-xs text-muted">
                        Un adhérent est actif tant qu'il a un abonnement ou une carte (essais et drop-in exclus). Une
                        reprise dans les 7 jours n'est pas un départ. Attrition : départs de la période ÷ actifs au
                        début. Rétention : actifs au début encore actifs à la fin.
                    </p>
                    <DataTable
                        head={['Mois', 'Actifs', 'Arrivées', 'Départs']}
                        rows={report.members.map((m) => [monthLabel(m.month), m.active, m.new, m.lost])}
                    />
                </Card>

                <Card title="Départs à venir (30 j)" padded={false} actions={<Export table="departs" query={query} />}>
                    {departing.length === 0 ? (
                        <Empty>Aucun départ prévu.</Empty>
                    ) : (
                        <ul className="max-h-96 divide-y divide-line overflow-y-auto text-sm">
                            {departing.map((d) => (
                                <li key={d.user_id}>
                                    <Link
                                        href={`/adherents/${d.user_id}`}
                                        className="flex items-center justify-between gap-2 px-4 py-2.5 hover:bg-surface-2"
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate font-medium">{name(d)}</span>
                                            <span className="block truncate text-xs text-muted">
                                                {d.offer} · {d.resiliated ? 'résilié' : 'sans renouvellement'}
                                                {d.payment_late && ' · impayé'}
                                            </span>
                                        </span>
                                        <Badge tone="warn">{date(d.last_day)}</Badge>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            <h2 className="h-display mt-8 mb-3 text-2xl">Cours</h2>
            <div className="grid grid-cols-1 gap-5 xl:grid-cols-3">
                <Card title="Remplissage par type" actions={<Export table="types" query={query} />}>
                    {report.classes.by_type.length === 0 ? (
                        <Empty>Aucun cours sur la période.</Empty>
                    ) : (
                        <Bars
                            rows={report.classes.by_type.map((t) => ({
                                label: t.label,
                                value: t.fill_pc,
                                hint: `${t.booked} réservations sur ${t.capacity} places`,
                            }))}
                            format={pct}
                        />
                    )}
                    <p className="mt-3 text-xs text-muted">
                        Réservations gardées ÷ places, sur les cours passés et non annulés.
                    </p>
                </Card>
                <Card
                    title="Créneaux les plus pleins et les plus vides"
                    className="xl:col-span-2"
                    actions={<Export table="grille" query={query} />}
                >
                    {report.classes.heatmap.length === 0 ? (
                        <Empty>Aucun cours sur la période.</Empty>
                    ) : (
                        <Heatmap
                            cells={report.classes.heatmap.map((c) => ({
                                weekday: c.weekday ?? 0,
                                hour: c.hour ?? 0,
                                fill_pc: c.fill_pc,
                                classes: c.classes,
                                booked: c.booked,
                                capacity: c.capacity,
                            }))}
                        />
                    )}
                </Card>
            </div>
            <div className="mt-5 grid grid-cols-1 gap-5 2xl:grid-cols-3">
                <Card title="Par créneau" padded={false} actions={<Export table="creneaux" query={query} />}>
                    <LoadTable rows={report.classes.by_slot} first="Heure" />
                </Card>
                <Card title="Par jour" padded={false} actions={<Export table="jours" query={query} />}>
                    <LoadTable rows={report.classes.by_weekday} first="Jour" />
                </Card>
                <Card title="Par coach" padded={false} actions={<Export table="coachs" query={query} />}>
                    <LoadTable rows={report.classes.by_coach} first="Coach" />
                </Card>
            </div>
            <p className="mt-2 text-xs text-muted">
                Présence : présents ÷ réservations. Absents : réservations marquées absentes (no-show). Annulations
                tardives : annulées après le délai.
            </p>

            <h2 className="h-display mt-8 mb-3 text-2xl">Fréquentation</h2>
            <div className="grid grid-cols-1 gap-5 xl:grid-cols-3">
                <Card
                    title="Inactifs depuis 14 jours"
                    padded={false}
                    actions={<Export table="inactifs" query={query} />}
                >
                    {report.inactive.length === 0 ? (
                        <Empty>Tout le monde vient.</Empty>
                    ) : (
                        <ul className="max-h-[28rem] divide-y divide-line overflow-y-auto text-sm">
                            {report.inactive.map((m) => (
                                <li key={m.user_id}>
                                    <Link
                                        href={`/adherents/${m.user_id}`}
                                        className="flex items-center justify-between gap-2 px-4 py-2.5 hover:bg-surface-2"
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate font-medium">{name(m)}</span>
                                            <span className="block truncate text-xs text-muted">
                                                {m.offer} ·{' '}
                                                {m.last_visit ? `dernière séance ${date(m.last_visit)}` : 'jamais venu'}
                                            </span>
                                        </span>
                                        <Badge tone={m.days === null || m.days > 30 ? 'danger' : 'warn'}>
                                            {m.days === null ? 'jamais' : `${m.days} j`}
                                        </Badge>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                    <div className="border-t border-line px-4 py-3">
                        <Link href="/relances" className="text-xs font-semibold text-volt-text">
                            Relances automatiques →
                        </Link>
                    </div>
                </Card>
                <Card
                    title="Séances par adhérent"
                    className="xl:col-span-2"
                    padded={false}
                    actions={<Export table="frequentation" query={query} />}
                >
                    {report.attendance.length === 0 ? (
                        <Empty>Aucun adhérent actif sur la période.</Empty>
                    ) : (
                        <div className="max-h-[32rem] overflow-auto">
                            <table className="tbl">
                                <thead>
                                    <tr>
                                        <th>Adhérent</th>
                                        <th>Formule</th>
                                        <th className="text-right">Séances</th>
                                        <th className="text-right">/ semaine</th>
                                        <th className="text-right">Dernière séance</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {[...report.attendance]
                                        .sort((x, y) => y.per_week - x.per_week)
                                        .map((a) => (
                                            <tr key={a.user_id}>
                                                <td>
                                                    <Link href={`/adherents/${a.user_id}`} className="hover:text-volt-text">
                                                        {name(a)}
                                                    </Link>
                                                </td>
                                                <td className="text-muted">{a.offer}</td>
                                                <td className="text-right tabular-nums">{a.visits}</td>
                                                <td className="text-right tabular-nums">{num(a.per_week)}</td>
                                                <td className="text-right text-muted tabular-nums">
                                                    {a.last_visit ? dateTime(a.last_visit) : '—'}
                                                </td>
                                            </tr>
                                        ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                    <p className="border-t border-line px-4 py-3 text-xs text-muted">
                        Moyenne : {num(s.sessions_per_week)} séance(s) par semaine, sur les adhérents actifs en fin de
                        période, depuis le début de la période ou leur arrivée. Un cours sans appel compte comme venu.
                    </p>
                </Card>
            </div>
        </AppLayout>
    );
}
