import { useEffect, useId, useRef, useState, type CSSProperties, type ReactNode } from 'react';

// Chart colours for the light back office (surface #ffffff): categorical slots in a fixed order,
// each at least 3:1 on white, a single-hue blue ramp for magnitudes, and the chart chrome.
export const series = ['#2a6fc4', '#c9541a', '#00806a', '#9a6a00', '#c2387a'];
const surface = '#ffffff';
const grid = '#ececE7';
const axis = '#a1a1aa';
const ramp = ['#e3eefc', '#a9cdf5', '#5c9ee9', '#2a6fc4', '#0f4a96'];

export interface Series {
    key: string;
    label: string;
    color: string;
    values: number[];
    hatched?: boolean;
}

// niceMax rounds the top of an axis up to 1, 2, 2.5 or 5 times a power of ten.
function niceMax(max: number) {
    if (max <= 0) return 1;
    const power = 10 ** Math.floor(Math.log10(max));
    const step = [1, 2, 2.5, 5, 10].find((s) => s * power >= max)!;
    return step * power;
}

function ticks(max: number) {
    return [0, 0.25, 0.5, 0.75, 1].map((f) => f * max);
}

export function Legend({
    items,
    extra,
}: {
    items: { label: string; color: string; line?: boolean; hatched?: boolean }[];
    extra?: ReactNode;
}) {
    return (
        <ul className="mb-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted">
            {items.map((i) => (
                <li key={i.label} className="flex items-center gap-1.5">
                    {i.line ? (
                        <span className="h-0.5 w-3 rounded-full" style={{ background: i.color }} />
                    ) : (
                        <span
                            className="size-2.5 rounded-sm"
                            style={
                                i.hatched
                                    ? {
                                          background: `repeating-linear-gradient(135deg, ${i.color} 0 2px, transparent 2px 4px)`,
                                          outline: `1px solid ${i.color}`,
                                      }
                                    : { background: i.color }
                            }
                        />
                    )}
                    {i.label}
                </li>
            ))}
            {extra}
        </ul>
    );
}

// Tooltip follows the hovered mark inside a chart's frame; the value leads, the name follows.
function Tooltip({
    x,
    y,
    width,
    title,
    rows,
}: {
    x: number;
    y: number;
    width: number;
    title: string;
    rows: { label: string; value: string; color?: string; line?: boolean }[];
}) {
    const left = Math.min(Math.max(x, 80), width - 80);
    return (
        <div
            className="pointer-events-none absolute z-10 min-w-36 -translate-x-1/2 -translate-y-full rounded-lg border border-line bg-surface-2 px-3 py-2 text-xs shadow-xl"
            style={{ left, top: y - 8 }}
        >
            <div className="mb-1 font-semibold text-muted">{title}</div>
            {rows.map((r) => (
                <div key={r.label} className="flex items-center gap-2 py-0.5">
                    {r.color && <span className="h-0.5 w-3 shrink-0 rounded-full" style={{ background: r.color }} />}
                    <span className="font-semibold text-ink tabular-nums">{r.value}</span>
                    <span className="text-muted">{r.label}</span>
                </div>
            ))}
        </div>
    );
}

function useWidth() {
    const observe = useRef<HTMLDivElement>(null);
    const [width, setWidth] = useState(640);
    useEffect(() => {
        const el = observe.current;
        if (!el) return;
        const measure = () => setWidth(el.clientWidth || 640);
        measure();
        const ro = new ResizeObserver(measure);
        ro.observe(el);
        return () => ro.disconnect();
    }, []);
    return { observe, width };
}

const pad = { top: 12, right: 12, bottom: 26, left: 52 };

function YAxis({
    max,
    height,
    width,
    format,
}: {
    max: number;
    height: number;
    width: number;
    format: (n: number) => string;
}) {
    const plot = height - pad.top - pad.bottom;
    return (
        <g>
            {ticks(max).map((t) => {
                const y = pad.top + plot - (t / max) * plot;
                return (
                    <g key={t}>
                        <line
                            x1={pad.left}
                            x2={width - pad.right}
                            y1={y}
                            y2={y}
                            stroke={t === 0 ? axis : grid}
                            strokeWidth={1}
                        />
                        <text
                            x={pad.left - 8}
                            y={y + 4}
                            textAnchor="end"
                            className="fill-muted text-[10px] tabular-nums"
                        >
                            {format(t)}
                        </text>
                    </g>
                );
            })}
        </g>
    );
}

// topRounded draws a bar whose data end has 4px rounded corners and whose base stays square.
function topRounded(x: number, y: number, w: number, h: number, r = 4) {
    const rr = Math.min(r, h, w / 2);
    return `M${x},${y + h} V${y + rr} Q${x},${y} ${x + rr},${y} H${x + w - rr} Q${x + w},${y} ${x + w},${y + rr} V${y + h} Z`;
}

/**
 * Columns by period, stacked (parts of a whole) or grouped (series side by side). A hatched series
 * is a projection, not a measure.
 */
export function Columns({
    labels,
    data,
    format,
    stacked = true,
    height = 240,
    label,
}: {
    labels: string[];
    data: Series[];
    format: (n: number) => string;
    stacked?: boolean;
    height?: number;
    label: string;
}) {
    const { observe, width } = useWidth();
    const [hover, setHover] = useState<number | null>(null);
    const pattern = useId().replace(/:/g, '');
    const totals = labels.map((_, i) => data.reduce((s, d) => s + Math.max(0, d.values[i] ?? 0), 0));
    const max = niceMax(stacked ? Math.max(0, ...totals) : Math.max(0, ...data.flatMap((d) => d.values)));
    const plotW = width - pad.left - pad.right;
    const plotH = height - pad.top - pad.bottom;
    const band = plotW / Math.max(1, labels.length);
    const groups = stacked ? 1 : data.length;
    const barW = Math.min(24, (band * 0.7 - 2 * (groups - 1)) / groups);
    const scale = (v: number) => (v / max) * plotH;
    const every = Math.ceil(labels.length / Math.max(1, Math.floor(plotW / 56)));

    return (
        <div ref={observe} className="relative" onMouseLeave={() => setHover(null)}>
            <svg width={width} height={height} role="img" aria-label={label} className="block">
                <defs>
                    {data.map((d) => (
                        <pattern
                            key={d.key}
                            id={`${pattern}-${d.key}`}
                            width="4"
                            height="4"
                            patternUnits="userSpaceOnUse"
                            patternTransform="rotate(45)"
                        >
                            <rect width="4" height="4" fill={d.color} fillOpacity={0.25} />
                            <line x1="0" y1="0" x2="0" y2="4" stroke={d.color} strokeWidth="2" />
                        </pattern>
                    ))}
                </defs>
                <YAxis max={max} height={height} width={width} format={format} />
                {labels.map((l, i) => {
                    const cx = pad.left + band * i + band / 2;
                    let base = pad.top + plotH;
                    const visible = data.filter((d) => (d.values[i] ?? 0) > 0);
                    return (
                        <g key={l} opacity={hover === null || hover === i ? 1 : 0.55}>
                            {stacked
                                ? visible.map((d, k) => {
                                      const h = scale(d.values[i]);
                                      const y = base - h;
                                      const top = k === visible.length - 1;
                                      const gap = k > 0 ? 2 : 0;
                                      base = y;
                                      const fill = d.hatched ? `url(#${pattern}-${d.key})` : d.color;
                                      return top ? (
                                          <path
                                              key={d.key}
                                              d={topRounded(cx - barW / 2, y, barW, Math.max(0, h - gap))}
                                              fill={fill}
                                          />
                                      ) : (
                                          <rect
                                              key={d.key}
                                              x={cx - barW / 2}
                                              y={y}
                                              width={barW}
                                              height={Math.max(0, h - gap)}
                                              fill={fill}
                                          />
                                      );
                                  })
                                : data.map((d, k) => {
                                      const v = d.values[i] ?? 0;
                                      if (v <= 0) return null;
                                      const x = cx - (groups * barW + 2 * (groups - 1)) / 2 + k * (barW + 2);
                                      return (
                                          <path
                                              key={d.key}
                                              d={topRounded(x, base - scale(v), barW, scale(v))}
                                              fill={d.color}
                                          />
                                      );
                                  })}
                            {i % every === 0 && (
                                <text x={cx} y={height - 8} textAnchor="middle" className="fill-muted text-[10px]">
                                    {l}
                                </text>
                            )}
                            <rect
                                x={pad.left + band * i}
                                y={pad.top}
                                width={band}
                                height={plotH}
                                fill="transparent"
                                tabIndex={0}
                                aria-label={`${l} : ${data.map((d) => `${d.label} ${format(d.values[i] ?? 0)}`).join(', ')}`}
                                onMouseEnter={() => setHover(i)}
                                onFocus={() => setHover(i)}
                                onBlur={() => setHover(null)}
                            />
                        </g>
                    );
                })}
            </svg>
            {hover !== null && (
                <Tooltip
                    x={pad.left + band * hover + band / 2}
                    y={
                        pad.top +
                        plotH -
                        scale(stacked ? totals[hover] : Math.max(...data.map((d) => d.values[hover] ?? 0)))
                    }
                    width={width}
                    title={labels[hover]}
                    rows={[
                        ...data
                            .filter((d) => !d.hatched || (d.values[hover] ?? 0) > 0)
                            .map((d) => ({ label: d.label, value: format(d.values[hover] ?? 0), color: d.color })),
                        ...(stacked && data.length > 1 ? [{ label: 'Total', value: format(totals[hover]) }] : []),
                    ]}
                />
            )}
        </div>
    );
}

/** Lines over time, with a crosshair that snaps to the nearest period. */
export function Lines({
    labels,
    data,
    format,
    height = 220,
    label,
}: {
    labels: string[];
    data: Series[];
    format: (n: number) => string;
    height?: number;
    label: string;
}) {
    const { observe, width } = useWidth();
    const [hover, setHover] = useState<number | null>(null);
    const max = niceMax(Math.max(0, ...data.flatMap((d) => d.values)));
    const plotW = width - pad.left - pad.right;
    const plotH = height - pad.top - pad.bottom;
    const step = labels.length > 1 ? plotW / (labels.length - 1) : 0;
    const x = (i: number) => pad.left + (labels.length > 1 ? step * i : plotW / 2);
    const y = (v: number) => pad.top + plotH - (v / max) * plotH;
    const every = Math.ceil(labels.length / Math.max(1, Math.floor(plotW / 56)));
    const last = labels.length - 1;

    const pick = (clientX: number, el: SVGSVGElement) => {
        const px = clientX - el.getBoundingClientRect().left;
        setHover(Math.max(0, Math.min(last, Math.round((px - pad.left) / Math.max(1, step)))));
    };

    return (
        <div ref={observe} className="relative">
            <svg
                width={width}
                height={height}
                role="img"
                aria-label={label}
                className="block"
                onMouseMove={(e) => pick(e.clientX, e.currentTarget)}
                onMouseLeave={() => setHover(null)}
            >
                <YAxis max={max} height={height} width={width} format={format} />
                {labels.map(
                    (l, i) =>
                        i % every === 0 && (
                            <text
                                key={l}
                                x={x(i)}
                                y={height - 8}
                                textAnchor="middle"
                                className="fill-muted text-[10px]"
                            >
                                {l}
                            </text>
                        ),
                )}
                {hover !== null && (
                    <line x1={x(hover)} x2={x(hover)} y1={pad.top} y2={pad.top + plotH} stroke={axis} strokeWidth={1} />
                )}
                {data.map((d) => {
                    const points = d.values.map((v, i) => `${x(i)},${y(v)}`).join(' ');
                    return (
                        <g key={d.key}>
                            {data.length === 1 && d.values.length > 1 && (
                                <polygon
                                    points={`${x(0)},${y(0)} ${points} ${x(last)},${y(0)}`}
                                    fill={d.color}
                                    fillOpacity={0.1}
                                />
                            )}
                            <polyline
                                points={points}
                                fill="none"
                                stroke={d.color}
                                strokeWidth={2}
                                strokeLinejoin="round"
                                strokeLinecap="round"
                            />
                            {d.values.length > 0 && (
                                <circle
                                    cx={x(last)}
                                    cy={y(d.values[last])}
                                    r={4}
                                    fill={d.color}
                                    stroke={surface}
                                    strokeWidth={2}
                                />
                            )}
                            {hover !== null && (
                                <circle
                                    cx={x(hover)}
                                    cy={y(d.values[hover])}
                                    r={4}
                                    fill={d.color}
                                    stroke={surface}
                                    strokeWidth={2}
                                />
                            )}
                        </g>
                    );
                })}
            </svg>
            {hover !== null && (
                <Tooltip
                    x={x(hover)}
                    y={y(Math.max(...data.map((d) => d.values[hover] ?? 0)))}
                    width={width}
                    title={labels[hover]}
                    rows={data.map((d) => ({ label: d.label, value: format(d.values[hover] ?? 0), color: d.color }))}
                />
            )}
        </div>
    );
}

function mix(a: string, b: string, t: number) {
    const pa = parseInt(a.slice(1), 16);
    const pb = parseInt(b.slice(1), 16);
    const c = (shift: number) =>
        Math.round(((pa >> shift) & 255) + (((pb >> shift) & 255) - ((pa >> shift) & 255)) * t);
    return `rgb(${c(16)}, ${c(8)}, ${c(0)})`;
}

// heat reads a fill rate (0 to 100) on the blue ramp, pale when empty, deep when full.
export function heat(pct: number) {
    const t = (Math.max(0, Math.min(100, pct)) / 100) * (ramp.length - 1);
    const i = Math.min(ramp.length - 2, Math.floor(t));
    return mix(ramp[i], ramp[i + 1], t - i);
}

const days = ['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'];

/** The week's grid of class hours, each cell coloured by how full its classes were. */
export function Heatmap({
    cells,
}: {
    cells: { weekday: number; hour: number; fill_pc: number; classes: number; booked: number; capacity: number }[];
}) {
    const [hover, setHover] = useState<string | null>(null);
    const hours = [...new Set(cells.map((c) => c.hour))].sort((a, b) => a - b);
    const at = (d: number, h: number) => cells.find((c) => c.weekday === d && c.hour === h);
    const style = (pct: number): CSSProperties => ({ background: heat(pct), color: pct > 55 ? '#ffffff' : '#18181b' });
    if (hours.length === 0) return null;
    return (
        <div>
            <div className="overflow-x-auto">
                <table className="w-full border-separate" style={{ borderSpacing: 2 }}>
                    <thead>
                        <tr>
                            <th />
                            {hours.map((h) => (
                                <th
                                    key={h}
                                    className="px-1 text-center text-[10px] font-normal text-muted tabular-nums"
                                >
                                    {h}h
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {days.map((d, i) => (
                            <tr key={d}>
                                <th className="pr-2 text-left text-[11px] font-normal text-muted">{d}</th>
                                {hours.map((h) => {
                                    const c = at(i + 1, h);
                                    const key = `${i}-${h}`;
                                    if (!c) return <td key={h} className="h-8 min-w-9 rounded bg-surface-2/40" />;
                                    return (
                                        <td
                                            key={h}
                                            tabIndex={0}
                                            className={`relative h-8 min-w-9 rounded text-center text-[10px] font-semibold tabular-nums ${hover === key ? 'outline-2 outline-ink' : ''}`}
                                            style={style(c.fill_pc)}
                                            onMouseEnter={() => setHover(key)}
                                            onMouseLeave={() => setHover(null)}
                                            onFocus={() => setHover(key)}
                                            onBlur={() => setHover(null)}
                                            aria-label={`${d} ${h}h : ${Math.round(c.fill_pc)} % de remplissage, ${c.booked} réservations sur ${c.capacity} places, ${c.classes} cours`}
                                        >
                                            {Math.round(c.fill_pc)}
                                            {hover === key && (
                                                <div className="pointer-events-none absolute bottom-full left-1/2 z-10 mb-1 w-max -translate-x-1/2 rounded-lg border border-line bg-surface-2 px-3 py-2 text-left text-xs font-normal text-ink shadow-xl">
                                                    <div className="mb-0.5 text-muted">
                                                        {d} {h}h · {c.classes} cours
                                                    </div>
                                                    <div>
                                                        <b>{Math.round(c.fill_pc)} %</b>{' '}
                                                        <span className="text-muted">remplissage</span>
                                                    </div>
                                                    <div>
                                                        <b>
                                                            {c.booked}/{c.capacity}
                                                        </b>{' '}
                                                        <span className="text-muted">réservations / places</span>
                                                    </div>
                                                </div>
                                            )}
                                        </td>
                                    );
                                })}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <div className="mt-2 flex items-center gap-2 text-[10px] text-muted">
                <span>0 %</span>
                <span
                    className="h-2 w-32 rounded-full"
                    style={{ background: `linear-gradient(90deg, ${ramp.join(', ')})` }}
                />
                <span>100 % de remplissage</span>
            </div>
        </div>
    );
}

/** One horizontal bar per row, for a single measure; the value sits at the tip. */
export function Bars({
    rows,
    max = 100,
    format,
}: {
    rows: { label: string; value: number; hint?: string }[];
    max?: number;
    format: (n: number) => string;
}) {
    return (
        <ul className="space-y-2.5">
            {rows.map((r) => (
                <li
                    key={r.label}
                    className="grid grid-cols-[minmax(0,9rem)_1fr] items-center gap-3 text-sm"
                    title={r.hint}
                >
                    <span className="truncate text-muted">{r.label}</span>
                    <span className="flex items-center gap-2">
                        <span
                            className="h-3 rounded-r"
                            style={{ width: `${Math.max(0.5, (r.value / max) * 85)}%`, background: series[0] }}
                        />
                        <span className="text-xs font-semibold tabular-nums">{format(r.value)}</span>
                    </span>
                </li>
            ))}
        </ul>
    );
}
