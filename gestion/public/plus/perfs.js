// Performances : records par mouvement, scores de WOD et classement, formulaires et calcul des charges.
// Les objets reçus sont ceux de l'API (Performance, Exercise, Workout) : charges en grammes, temps en secondes.

const esc = (v) => String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const pad = (n) => String(n).padStart(2, '0');
const num = (n, digits = 1) => Number(n).toLocaleString('fr-FR', { maximumFractionDigits: digits });
const fmtDate = (d, o = { day: 'numeric', month: 'short', year: 'numeric' }) => parseDay(d).toLocaleDateString('fr-FR', o);
// Les jours de l'API (AAAA-MM-JJ) sont lus à midi pour ne pas changer de date avec le fuseau.
const parseDay = (d) => (/^\d{4}-\d{2}-\d{2}$/.test(d || '') ? new Date(`${d}T12:00`) : new Date(d));
export const norm = (s) => String(s || '').normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase().trim();

export const TYPE_LABEL = { load: 'Charge', time: 'Temps', reps: 'Répétitions', distance: 'Distance', rounds_reps: 'Tours + reps', calories: 'Calories' };
const UNIT = { load: 'kg', reps: 'reps', distance: 'm', calories: 'cal' };
export const PRESETS = [50, 60, 65, 70, 75, 80, 85, 90, 95];
const REPS = [1, 2, 3, 5, 10];

// ---------------------------------------------------------------- valeurs
export function fmtPerf(value, type, reps = 0) {
  if (value == null) return '—';
  switch (type) {
    case 'load': return `${num(value / 1000)} kg`;
    case 'time': {
      const t = Math.round(value);
      const h = Math.floor(t / 3600);
      return h ? `${h}:${pad(Math.floor((t % 3600) / 60))}:${pad(t % 60)}` : `${Math.floor(t / 60)}:${pad(t % 60)}`;
    }
    case 'reps': return `${num(value, 0)} reps`;
    case 'distance': return value >= 1000 ? `${num(value / 1000, 2)} km` : `${num(value, 0)} m`;
    case 'rounds_reps': return `${num(value, 0)} tour${value > 1 ? 's' : ''}${reps ? ` + ${num(reps, 0)}` : ''}`;
    case 'calories': return `${num(value, 0)} cal`;
    default: return num(value);
  }
}
const fmtP = (p) => fmtPerf(p.value, p.score_type, p.reps);

// Plus petit = meilleur pour un temps, plus grand sinon. Tours + reps : les tours d'abord.
export const lowerIsBetter = (type) => type === 'time';
const scoreKey = (p) => (p.score_type === 'rounds_reps' ? p.value * 1e4 + (p.reps || 0) : p.value);
const better = (a, b, low) => (low ? scoreKey(a) < scoreKey(b) : scoreKey(a) > scoreKey(b));
const bestOf = (list, low) => list.reduce((a, p) => (!a || better(p, a, low) ? p : a), null);

// 1RM estimé (formule d'Epley) à partir d'une série de `reps` répétitions, en grammes.
const epley = (g, reps) => (reps > 1 ? g * (1 + reps / 30) : g);
export const roundKg = (kg) => Math.round(kg * 2) / 2;

// Résumé d'un mouvement : meilleure valeur, meilleures par nombre de reps, progression.
export function summarize(ex, perfs) {
  const sorted = [...perfs].sort((a, b) => parseDay(a.date) - parseDay(b.date));
  const last = sorted.at(-1);
  if (ex.score_type === 'load') {
    const byReps = new Map();
    for (const p of sorted) {
      const r = p.reps || 1;
      if (!byReps.has(r) || p.value > byReps.get(r).value) byReps.set(r, p);
    }
    const oneRM = byReps.get(1);
    const est = Math.max(...sorted.filter((p) => (p.reps || 1) <= 10).map((p) => epley(p.value, p.reps || 1)), 0);
    return {
      main: oneRM ? fmtP(oneRM) : null, mainLabel: '1RM',
      est: est || null,
      ranges: [...byReps.entries()].sort(([a], [b]) => a - b).map(([reps, p]) => ({ reps, ...p })),
      points: sorted.map((p) => ({ date: p.date, value: epley(p.value, p.reps || 1) })),
      last, first: sorted[0], count: sorted.length,
    };
  }
  const low = lowerIsBetter(ex.score_type);
  const best = bestOf(sorted, low);
  return { main: best ? fmtP(best) : null, best, mainLabel: 'record', points: sorted.map((p) => ({ date: p.date, value: scoreKey(p) })), low, last, first: sorted[0], count: sorted.length };
}

// Petite courbe de progression (SVG), en ordre chronologique.
function sparkline(points, { low = false, w = 120, h = 34 } = {}) {
  if (points.length < 2) return '';
  const xs = points.map((p) => parseDay(p.date).getTime());
  const ys = points.map((p) => p.value);
  const [x0, x1] = [Math.min(...xs), Math.max(...xs)];
  const [y0, y1] = [Math.min(...ys), Math.max(...ys)];
  const X = (x) => (x1 === x0 ? w / 2 : 3 + ((x - x0) / (x1 - x0)) * (w - 6));
  const Y = (y) => { const t = y1 === y0 ? 0.5 : (y - y0) / (y1 - y0); return 3 + (low ? t : 1 - t) * (h - 6); };
  const pts = points.map((p) => `${X(parseDay(p.date).getTime()).toFixed(1)},${Y(p.value).toFixed(1)}`);
  return `<svg class="spark" viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" aria-hidden="true">
    <polyline points="${pts.join(' ')}" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>
    <circle cx="${pts.at(-1).split(',')[0]}" cy="${pts.at(-1).split(',')[1]}" r="3" fill="currentColor"/>
  </svg>`;
}

function progress(ex, s) {
  if (s.count < 2) return `le ${fmtDate(s.last.date)}`;
  const since = `depuis ${fmtDate(s.first.date, { month: 'short', year: 'numeric' })}`;
  const type = ex.score_type;
  // Tours + reps : on compare les tours, plus lisible.
  const from = type === 'rounds_reps' ? s.first.value : s.points[0].value;
  const to = type === 'load' ? s.est : type === 'rounds_reps' ? s.best.value : s.best.value;
  const diff = to - from;
  const good = s.low ? diff < 0 : diff > 0;
  if (!diff) return `${s.count} perfs ${since}`;
  // Les 1RM estimés tombent sur des décimales : on arrondit au demi-kilo.
  const val = type === 'load' ? `${num(roundKg(Math.abs(diff) / 1000))} kg` : fmtPerf(Math.abs(diff), type);
  return `<span class="${good ? 'up' : ''}">${diff > 0 ? '+' : '−'}${val}</span> ${since}`;
}

// Scores de WOD regroupés par titre (un benchmark comme Fran revient d'une séance à l'autre).
export function groupScores(perfs) {
  const map = new Map();
  for (const p of perfs || []) {
    if (!p.workout) continue;
    const k = `${norm(p.workout.title)}|${p.score_type}`;
    const g = map.get(k) || { title: p.workout.title, type: p.score_type, items: [] };
    g.items.push(p);
    map.set(k, g);
  }
  for (const g of map.values()) {
    g.items.sort((a, b) => parseDay(b.date) - parseDay(a.date));
    g.low = lowerIsBetter(g.type);
    g.best = bestOf(g.items, g.low);
  }
  return [...map.values()].sort((a, b) => parseDay(b.items[0].date) - parseDay(a.items[0].date));
}

// ---------------------------------------------------------------- page
export function viewPerfs({ exercises, perfs, toScore }) {
  const head = `<div class="perf-head"><h2>Mes perfs</h2><button class="btn primary sm" data-action="add-perf">+ Ajouter</button></div>`;
  if (!perfs || !exercises) {
    return `${head}<div class="perf-grid" style="margin-top:16px"><div class="skeleton"></div><div class="skeleton"></div><div class="skeleton"></div><div class="skeleton"></div></div>`;
  }
  const byEx = exerciseMap(perfs);
  const done = exercises.filter((e) => byEx.get(e.id)?.length)
    .map((ex) => ({ ex, s: summarize(ex, byEx.get(ex.id)) }))
    .sort((a, b) => parseDay(b.s.last.date) - parseDay(a.s.last.date));

  const cards = done.map(({ ex, s }) => {
    const value = s.main ?? `≈ ${num(roundKg(s.est / 1000))} kg`;
    return `<article class="card perf" data-action="open-ex" data-id="${ex.id}">
      <div class="perf-body">
        <b class="perf-name">${esc(ex.name)}</b>
        <div class="perf-val">${value}<small>${s.main != null ? s.mainLabel : '1RM estimé'}</small></div>
        ${s.ranges?.length > 1 ? `<div class="perf-ranges">${s.ranges.filter((r) => r.reps > 1).map((r) => `<span>${r.reps} reps <b>${num(r.value / 1000)}</b></span>`).join('')}</div>` : ''}
        <div class="perf-meta">${progress(ex, s)}</div>
      </div>
      ${sparkline(s.points, { low: s.low, w: 96, h: 40 })}
    </article>`;
  }).join('');

  return `${head}
    ${viewToScore(toScore)}
    <div class="section-title">Records</div>
    ${cards ? `<div class="perf-grid">${cards}</div>` : '<div class="empty"><b>Aucun record</b>Ajoute ta première perf avec le bouton ci-dessus.</div>'}
    ${viewScores(perfs)}`;
}

export const exerciseMap = (perfs) => {
  const map = new Map();
  for (const p of perfs || []) if (p.exercise_id != null) (map.get(String(p.exercise_id)) || map.set(String(p.exercise_id), []).get(String(p.exercise_id))).push(p);
  return map;
};

// WOD des derniers jours où l'adhérent est venu et n'a pas encore noté son score.
function viewToScore(list) {
  if (!list?.length) return '';
  return `<div class="section-title">À noter</div>
    <section class="card wod-list">${list.map((w) => `<div class="wod-row" data-action="open-workout" data-id="${w.id}">
      <span class="wod-main"><b class="wod-name">${esc(w.title)}</b><small class="wod-note" style="font-style:normal">${fmtDate(w.date, { weekday: 'long', day: 'numeric', month: 'long' })} · ${TYPE_LABEL[w.score_type] || ''}</small></span>
      <button class="btn primary sm" data-action="open-workout" data-id="${w.id}">Noter</button>
    </div>`).join('')}</section>`;
}

function viewScores(perfs) {
  const groups = groupScores(perfs);
  if (!groups.length) return '';
  return `<div class="section-title">WOD</div>
    <section class="card wod-list">${groups.map((g) => {
      const last = g.items[0];
      return `<div class="wod-row" data-action="open-workout" data-id="${last.workout.id}">
        <span class="wod-main"><b class="wod-name">${esc(g.title.trim())}</b>
          ${last.note?.trim() ? `<small class="wod-note">« ${esc(last.note.trim())} »</small>` : ''}</span>
        <span class="wod-score">${fmtP(last)}<small>${last.rx ? 'RX' : 'Scaled'} · ${fmtDate(last.date)}</small></span>
        ${g.items.length > 1 ? `<span class="wod-best">record ${fmtP(g.best)}<small>${g.items.length} fois</small></span>` : '<span class="wod-best"></span>'}
      </div>`;
    }).join('')}</section>`;
}

// ---------------------------------------------------------------- fiche d'un mouvement
export function viewExercise(ex, perfs, favs) {
  const s = summarize(ex, perfs);
  const t = ex.score_type;
  const history = [...perfs].sort((a, b) => parseDay(b.date) - parseDay(a.date));
  const base = roundKg((s.ranges?.find((r) => r.reps === 1)?.value ?? s.est ?? 0) / 1000);
  return `<div class="sheet-body">
    <div class="row" style="justify-content:space-between"><h3>${esc(ex.name)}</h3><span class="tag neutral">${TYPE_LABEL[t] || t}</span></div>
    <div class="ex-hero">
      <div><b>${s.main ?? `≈ ${num(roundKg(s.est / 1000))} kg`}</b><small>${s.main != null ? s.mainLabel : '1RM estimé'}</small></div>
      ${sparkline(s.points, { low: s.low, w: 160, h: 46 })}
    </div>
    ${t === 'load' ? viewCalc(base, favs, s.main == null) : ''}
    <div class="section-title">Historique · ${history.length}</div>
    <ul class="invoices">${history.map((p) => `<li><span class="grow">${fmtDate(p.date, { day: 'numeric', month: 'long', year: 'numeric' })}${p.note?.trim() ? `<small>${esc(p.note.trim())}</small>` : ''}</span><b>${fmtP(p)}</b>${t === 'load' ? `<span class="tag neutral">${p.reps || 1} rep${(p.reps || 1) > 1 ? 's' : ''}</span>` : ''}${p.is_record ? '<span class="tag ok">PR</span>' : ''}<button class="icon-x" data-action="del-perf" data-id="${p.id}" title="Supprimer" aria-label="Supprimer ce résultat">×</button></li>`).join('')}</ul>
    <div class="sheet-actions">
      <button class="btn block primary" data-action="add-perf" data-id="${ex.id}">+ Nouvelle perf</button>
      <button class="btn block ghost" data-action="close">Fermer</button>
    </div>
  </div>`;
}

// ---------------------------------------------------------------- fiche d'un WOD : séance, mon score, classement
export function viewBlocks(blocks) {
  return (blocks || []).map((b) => {
    const meta = [b.format, b.time_cap_min ? `cap ${b.time_cap_min} min` : ''].filter(Boolean).join(' · ');
    return `<div class="block"><h4><i></i>${esc(b.title || 'Bloc')}${meta ? `<span class="block-meta">${esc(meta)}</span>` : ''}</h4><div class="rich">${esc((b.content || '').trim())}</div></div>`;
  }).join('');
}

export function viewWorkout(w, { editing = false } = {}) {
  const t = w.score_type;
  const mine = w.my_score;
  let score = '';
  if (t && mine && !editing) {
    const rank = w.leaderboard?.find((e) => e.mine)?.rank;
    score = `<div class="ex-hero"><div><b>${fmtP(mine)}</b><small>mon score · ${mine.rx ? 'RX' : 'Scaled'}${rank ? ` · ${rank}${rank === 1 ? 'er' : 'e'} sur ${w.leaderboard.length}` : ''}</small></div>
      <button class="btn ghost sm" data-action="edit-score" data-id="${w.id}">Modifier</button></div>
      ${mine.note?.trim() ? `<p class="score-note">${esc(mine.note.trim())}</p>` : ''}`;
  } else if (t && (w.can_score || mine)) {
    score = `<form id="score-form" data-id="${w.id}" ${mine ? `data-perf="${mine.id}"` : ''} autocomplete="off">
      <div class="section-title">${mine ? 'Modifier mon score' : 'Noter mon score'}</div>
      <label class="field">${TYPE_LABEL[t]}${scoreInput(t, mine)}</label>
      <div class="field" style="margin-top:12px">Niveau
        <div class="chips">${[[1, 'RX'], [0, 'Scaled']].map(([v, l]) => `<label class="chip"><input type="radio" name="rx" value="${v}" ${(mine ? mine.rx : true) === !!v ? 'checked' : ''}><span>${l}</span></label>`).join('')}</div></div>
      <label class="field" style="margin-top:12px">Commentaire<textarea name="note" rows="2" maxlength="500" placeholder="Charges utilisées, stratégie, sensations…">${esc(mine?.note || '')}</textarea></label>
      <button class="btn block primary" type="submit" style="margin-top:14px">Enregistrer</button>
    </form>`;
  } else if (t) {
    score = '<p class="muted" style="font-size:13px;margin-top:14px">Tu pourras noter ton score si tu étais au cours ce jour-là.</p>';
  }

  const board = !t ? '' : w.leaderboard == null
    ? '<div class="section-title">Classement</div><p class="muted" style="font-size:13px">Le classement n\'est pas visible avec ta formule.</p>'
    : `<div class="section-title">Classement · ${w.leaderboard.length}</div>
      ${w.leaderboard.length ? `<ol class="board">${w.leaderboard.map((e) => `<li class="${e.mine ? 'me' : ''}"><span class="pos">${e.rank}</span><span class="grow">${esc(e.name)}</span><b>${fmtPerf(e.value, e.score_type || t, e.reps)}</b><span class="tag ${e.rx ? 'ok' : 'neutral'}">${e.rx ? 'RX' : 'Sc.'}</span></li>`).join('')}</ol>` : '<p class="muted" style="font-size:13px">Aucun score pour l\'instant.</p>'}`;

  return `<div class="sheet-body" data-workout="${w.id}">
    <div class="row" style="justify-content:space-between"><h3>${esc(w.title)}</h3>${w.type ? `<span class="tag neutral">${esc(w.type.name)}</span>` : ''}</div>
    <div class="muted cap">${fmtDate(w.date, { weekday: 'long', day: 'numeric', month: 'long' })}${t ? ` · ${TYPE_LABEL[t]}` : ''}</div>
    <div class="wod-desc">${viewBlocks(w.blocks) || '<p class="muted" style="margin:0">Pas de détail.</p>'}</div>
    ${score}
    ${board}
    <div class="sheet-actions"><button class="btn block ghost" data-action="close">Fermer</button></div>
  </div>`;
}

// ---------------------------------------------------------------- saisie d'un score
function scoreInput(t, p) {
  if (t === 'time') {
    const v = p?.value ?? null;
    return `<div class="time-in"><input name="min" type="number" inputmode="numeric" min="0" placeholder="min" required value="${v != null ? Math.floor(v / 60) : ''}"><span>:</span><input name="sec" type="number" inputmode="numeric" min="0" max="59" placeholder="sec" value="${v != null ? v % 60 : ''}"></div>`;
  }
  if (t === 'rounds_reps') {
    return `<div class="time-in"><input name="value" type="number" inputmode="numeric" min="0" placeholder="tours" required value="${p?.value ?? ''}"><span>+</span><input name="reps" type="number" inputmode="numeric" min="0" placeholder="reps" value="${p?.reps || ''}"></div>`;
  }
  const v = p?.value == null ? '' : t === 'load' ? p.value / 1000 : p.value;
  return `<div class="value-in"><input name="value" type="number" inputmode="decimal" step="any" min="0" required placeholder="0" value="${v}"><span>${UNIT[t] || ''}</span></div>`;
}

// Lit le score saisi et le convertit dans les unités de l'API (secondes, grammes…).
export function readScore(form, t) {
  const f = new FormData(form);
  const n = (k) => Number(String(f.get(k) ?? '').replace(',', '.')) || 0;
  let value; let reps = 0;
  if (t === 'time') value = Math.round(n('min') * 60 + n('sec'));
  else if (t === 'load') { value = Math.round(n('value') * 1000); reps = Number(f.get('repsOther') || f.get('reps') || 1); }
  else if (t === 'rounds_reps') { value = Math.round(n('value')); reps = Math.round(n('reps')); }
  else value = t === 'distance' ? n('value') : Math.round(n('value'));
  const ok = t === 'rounds_reps' ? value + reps > 0 : value > 0;
  return ok ? { value, reps } : null;
}

// ---------------------------------------------------------------- calcul des charges
export function viewCalc(base, favs, estimated = false) {
  return `<div class="calc">
    <div class="calc-head">
      <span class="section-title" style="margin:0">Calcul des charges</span>
      <label class="calc-base">${estimated ? '1RM estimé' : '1RM'} <input id="calc-base" type="number" inputmode="decimal" step="0.5" min="1" value="${base}"> kg</label>
    </div>
    <div id="calc-out">${calcGrid(base, favs)}</div>
    <div class="calc-custom">
      <input id="calc-pct" type="number" inputmode="numeric" min="1" max="120" placeholder="%" aria-label="Pourcentage personnalisé">
      <span>% =</span><b id="calc-custom-val">—</b>
      <button class="btn ghost sm" data-action="fav-custom">★ Favori</button>
    </div>
  </div>`;
}

// Favoris en premier, puis les préréglages. ★ pour ajouter ou retirer des favoris.
export function calcGrid(base, favs) {
  const all = [...new Set([...favs].sort((a, b) => a - b).concat(PRESETS))];
  return `<div class="calc-grid">${all.map((p) => `<button class="pct ${favs.has(p) ? 'fav' : ''}" data-action="fav" data-pct="${p}" title="${favs.has(p) ? 'Retirer des favoris' : 'Ajouter aux favoris'}">
      <small>${favs.has(p) ? '★' : '☆'} ${p} %</small><b>${base > 0 ? num(roundKg((base * p) / 100)) : '—'}</b>
    </button>`).join('')}</div>`;
}

// ---------------------------------------------------------------- formulaire d'ajout (mouvements)
export function viewAdd(sel) {
  return `<form class="sheet-body" id="perf-form" autocomplete="off">
    <h3>Ajouter une perf</h3>
    ${sel ? viewSelected(sel) : `<input id="perf-search" class="perf-search" type="search" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false" enterkeyhint="go" placeholder="Mouvement : squat, clean, 500 m row…" autofocus>
      <div id="perf-results" class="perf-results"></div>`}
    <div class="sheet-actions">
      ${sel ? '<button class="btn block primary" type="submit">Enregistrer</button>' : ''}
      <button class="btn block ghost" type="button" data-action="close">Annuler</button>
    </div>
  </form>`;
}

export function viewResults(items, query) {
  if (!query) return '<p class="muted perf-hint">Tape quelques lettres pour chercher parmi les mouvements de la box. Les scores de WOD se notent depuis la fiche du WOD.</p>';
  if (!items.length) return '<p class="muted perf-hint">Aucun résultat.</p>';
  return items.map((i) => `<button type="button" class="perf-result" data-action="pick" data-id="${i.id}">
      <span>${esc(i.name.trim())}${i.mine ? ' <em>déjà fait</em>' : ''}</span><small>${TYPE_LABEL[i.score_type] || i.score_type}</small>
    </button>`).join('');
}

const today = () => { const d = new Date(); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; };

function viewSelected(sel) {
  const t = sel.score_type;
  return `<div class="picked"><span><b>${esc(sel.name.trim())}</b><small>${TYPE_LABEL[t] || t}</small></span><button type="button" class="btn ghost sm" data-action="unpick">Changer</button></div>
    <label class="field">${TYPE_LABEL[t] || 'Valeur'}${scoreInput(t)}</label>
    ${t === 'load' ? `<div class="field">Répétitions
      <div class="chips">${REPS.map((r) => `<label class="chip"><input type="radio" name="reps" value="${r}" ${r === 1 ? 'checked' : ''}><span>${r}</span></label>`).join('')}
      <input class="chip-in" name="repsOther" type="number" inputmode="numeric" min="1" placeholder="autre"></div></div>` : ''}
    <label class="field">Date<input name="date" type="date" value="${today()}" max="${today()}" required></label>
    <label class="field">Commentaire<textarea name="note" rows="2" maxlength="500" placeholder="Facultatif"></textarea></label>`;
}
