// Peppy+ pour la box : l'espace adhérent sur l'API REST de la box (voir gestion/API.md).
import { computeStats, viewStats } from './stats.js';
import { viewPerfs, viewExercise, viewWorkout, viewBlocks, viewAdd, viewResults, calcGrid, roundKg, norm, readScore, exerciseMap } from './perfs.js';

// Affichée sous le formulaire de connexion : à augmenter à chaque mise en ligne.
const VERSION = '2.0.0';

const API = window.PEPPY_API || '/api/v1';

// ---------------------------------------------------------------- utils
const $ = (s, el = document) => el.querySelector(s);
const esc = (v) => String(v ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const store = {
  get(k) { try { return JSON.parse(localStorage.getItem(k)); } catch { return null; } },
  set(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch {} },
  del(k) { try { localStorage.removeItem(k); } catch {} },
};

const pad = (n) => String(n).padStart(2, '0');
const startOfDay = (d) => { const x = new Date(d); x.setHours(0, 0, 0, 0); return x; };
const addDays = (d, n) => { const x = new Date(d); x.setDate(x.getDate() + n); return x; };
const startOfWeek = (d) => { const x = startOfDay(d); return addDays(x, -((x.getDay() + 6) % 7)); };
const startOfMonth = (d) => { const x = startOfDay(d); x.setDate(1); return x; };
const dayKey = (d) => { d = new Date(d); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; };
// Jour de l'API (AAAA-MM-JJ, fuseau de la box) : lu à midi pour ne pas glisser d'un jour.
const parseDay = (v) => (/^\d{4}-\d{2}-\d{2}$/.test(v || '') ? new Date(`${v}T12:00`) : new Date(v));
const sameDay = (a, b) => dayKey(a) === dayKey(b);
const fmtTime = (d) => new Date(d).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });
const fmtDay = (d, opts = { weekday: 'long', day: 'numeric', month: 'long' }) => new Date(d).toLocaleDateString('fr-FR', opts);
const fmtDate = (d) => fmtDay(parseDay(d), { day: 'numeric', month: 'long', year: 'numeric' });
const minutes = (a, b) => Math.round((new Date(b) - new Date(a)) / 60000);
const cap = (v) => (v ? v[0].toUpperCase() + v.slice(1) : '');
const initials = (u) => `${u?.firstname?.[0] ?? ''}${u?.lastname?.[0] ?? ''}`.toUpperCase() || '?';
const money = (cents) => (cents / 100).toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' });
const plural = (n, word, many = `${word}s`) => `${n} ${n > 1 ? many : word}`;

function relative(d) {
  d = new Date(d);
  const mins = Math.round((d - Date.now()) / 60000);
  if (mins < 0) return 'en cours';
  if (mins < 60) return `dans ${mins} min`;
  if (sameDay(d, new Date())) return `dans ${Math.floor(mins / 60)} h ${pad(mins % 60)}`;
  if (sameDay(d, addDays(new Date(), 1))) return `demain à ${fmtTime(d)}`;
  return `dans ${Math.round((startOfDay(d) - startOfDay(new Date())) / 864e5)} jours`;
}

const ICONS = {
  calendar: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="5" width="18" height="16" rx="3"/><path d="M3 10h18M8 3v4M16 3v4"/></svg>',
  ticket: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v2a2 2 0 0 0 0 6v2a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-2a2 2 0 0 0 0-6z"/><path d="M14 5v14" stroke-dasharray="2 3"/></svg>',
  card: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="5" width="18" height="14" rx="3"/><path d="M3 10h18M7 15h4"/></svg>',
  logout: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l5-5-5-5M15 12H3"/></svg>',
  refresh: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M20 11a8 8 0 1 0-2.3 5.7M20 4v7h-7"/></svg>',
  chart: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/></svg>',
  hourglass: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h12M6 21h12M7 3v3a5 5 0 0 0 10 0V3M7 21v-3a5 5 0 0 1 10 0v3"/></svg>',
  doc: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5M9 13h6M9 17h4"/></svg>',
  spark: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v4M12 17v4M3 12h4M17 12h4M6 6l2.5 2.5M15.5 15.5 18 18M18 6l-2.5 2.5M8.5 15.5 6 18"/></svg>',
  dumbbell: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 7v10M3 9.5v5M18 7v10M21 9.5v5M6 12h12"/></svg>',
  phone: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 3h4l2 5-2.5 1.5a11 11 0 0 0 6 6L16 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 5a2 2 0 0 1 2-2"/></svg>',
  mail: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="3"/><path d="m4 7 8 6 8-6"/></svg>',
  pin: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21s-7-6.2-7-12a7 7 0 0 1 14 0c0 5.8-7 12-7 12"/><circle cx="12" cy="9" r="2.5"/></svg>',
  globe: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>',
  chev: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"><path d="m6 9 6 6 6-6"/></svg>',
};

// ---------------------------------------------------------------- API REST
// Incrémenté à chaque déconnexion : une réponse arrivée après coup appartient à l'ancien compte
// et ne doit rien écrire dans l'état.
let session = 0;
const STALE = 'session terminée';
const staleError = () => new Error(STALE);

const HTTP_ERRORS = {
  404: 'Élément introuvable : il a peut-être été supprimé. Rafraîchis la page.',
  429: 'Trop de tentatives : réessaie dans une minute.',
};

// Les erreurs de l'API ont la forme {"message": "…"} (en français, à afficher tel quel).
async function api(path, { method = 'GET', body, raw = false } = {}) {
  const sid = session;
  const headers = { accept: raw ? '*/*' : 'application/json' };
  if (body !== undefined) headers['content-type'] = 'application/json';
  if (state.token) headers.authorization = `Bearer ${state.token}`;
  let res;
  try {
    res = await fetch(API + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch {
    throw new Error('Pas de connexion : vérifie ton réseau puis réessaie.');
  }
  if (sid !== session) throw staleError();
  if (res.ok && raw) return res;
  if (res.status === 204) return null;
  const json = await res.json().catch(() => null);
  if (res.ok) return json;
  if (res.status === 401 && state.token) {
    logout('Session expirée, reconnecte-toi.');
    throw staleError();
  }
  const err = new Error(json?.message || HTTP_ERRORS[res.status] || (res.status >= 500 ? 'La box ne répond pas pour le moment, réessaie dans un instant.' : `Erreur ${res.status}`));
  err.status = res.status;
  err.errors = json?.errors;
  throw err;
}

const q = (params) => `?${new URLSearchParams(Object.entries(params).filter(([, v]) => v != null)).toString()}`;

// ---------------------------------------------------------------- adaptateurs API → structures des vues
// Les vues reprennent celles de Peppy+ : on convertit ici les objets REST vers les formes qu'elles attendent.
// Les identifiants deviennent des chaînes, comme ceux lus dans les attributs data-*.

// Person → { id, firstname, lastname, color }
const toPerson = (p) => p && { id: String(p.id), firstname: p.first_name || '', lastname: p.last_name || '', color: p.color };

// Class → créneau (slot)
function toSlot(c) {
  return {
    id: String(c.id),
    start: c.starts_at,
    end: c.ends_at,
    listSize: c.capacity ?? 0,
    numberOfReservation: c.booked ?? 0,
    numberOfWaiting: c.waitlisted ?? 0,
    alternativeTitle: c.title && c.title !== c.type?.name ? c.title : '',
    slotType: c.type ? { id: String(c.type.id), name: c.type.name, color: c.type.color } : null,
    coaches: c.coach ? [toPerson(c.coach)] : [],
    cancelled: !!c.cancelled,
    cancelReason: c.cancel_reason || '',
    booking: c.booking || null, // réservation active de l'adhérent (forme API)
  };
}

// Champs en plus de la fiche d'un cours (GET /classes/{id}).
function toSlotDetail(c) {
  return {
    ...toSlot(c),
    detail: true,
    attendees: c.attendees ?? null,
    workout: c.workout || null,
    lateCancellation: !!c.late_cancellation,
    cancellationDeadline: c.cancellation_deadline || null,
    bookingOpensAt: c.booking_opens_at || null,
    bookingClosesAt: c.booking_closes_at || null,
    checkin: c.checkin || null,
  };
}

// Booking → réservation. VALIDATED = réservé, WAITING = liste d'attente, CANCELLED = annulé, ABSENT = absence notée.
const BOOKING_STATUS = { booked: 'VALIDATED', waitlist: 'WAITING', cancelled: 'CANCELLED', late_cancel: 'CANCELLED' };
function toResa(b, slot) {
  return {
    id: String(b.id),
    slotId: String(b.class_id),
    status: b.attendance === 'absent' ? 'ABSENT' : BOOKING_STATUS[b.status] || b.status,
    waitlistPosition: b.waitlist_position,
    late: b.status === 'late_cancel',
    checkedIn: !!b.checked_in_at || b.attendance === 'present',
    createdAt: b.created_at || null,
    updatedAt: b.cancelled_at || b.created_at || null,
    slot,
  };
}
// Élément de GET /bookings : la réservation avec son cours.
const fromBooking = (b) => toResa(b, toSlot(b.class));

// Workout → WOD du planning.
function toWod(w) {
  return { ...w, id: String(w.id), name: w.title, wodDate: w.date, slotType: w.type };
}

// ---------------------------------------------------------------- thème de la box
const hexRgb = (h) => { h = String(h || '').replace('#', ''); if (h.length === 3) h = [...h].map((c) => c + c).join(''); const n = parseInt(h, 16); return /^[0-9a-f]{6}$/i.test(h) ? [n >> 16, (n >> 8) & 255, n & 255] : null; };
const rgbHex = (c) => `#${c.map((v) => pad(Math.round(v).toString(16))).join('')}`;
const mix = (a, b, t) => a.map((v, i) => v + (b[i] - v) * t);
const lum = (c) => { const [r, g, b] = c.map((v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; }); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
const contrast = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m); return (x + 0.05) / (y + 0.05); };

// primary : fonds d'accent ; primary_ink : texte posé dessus. primary_text est prévu pour un fond blanc :
// l'interface est sombre, donc l'accent utilisé comme texte ou trait est éclairci jusqu'à être lisible.
function themeVars(theme) {
  const primary = hexRgb(theme?.primary);
  if (!primary) return null;
  const surface = [21, 21, 23];
  let text = hexRgb(theme.primary_text) || primary;
  for (let t = 0.1; contrast(text, surface) < 4.5 && t <= 1; t += 0.1) text = mix(primary, [255, 255, 255], t);
  const rgb = (c, a) => `rgb(${c.map(Math.round).join(' ')} / ${a})`;
  const bg = [11, 11, 12];
  return {
    '--volt': rgbHex(primary),
    '--on-volt': hexRgb(theme.primary_ink) ? theme.primary_ink : (lum(primary) > 0.4 ? '#0b0b0c' : '#ffffff'),
    '--volt-text': rgbHex(text),
    '--volt-dim': rgb(text, 0.12),
    '--volt-glow': rgb(text, 0.08),
    '--volt-hatch': rgb(text, 0.06),
    '--viz-1': rgbHex(mix(bg, text, 0.35)),
    '--viz-2': rgbHex(mix(bg, text, 0.65)),
    '--viz-3': rgbHex(text),
  };
}

function favicon(box, vars) {
  if (box.logo_url) return box.logo_url;
  const letters = (box.name || '?').split(/\s+/).map((w) => w[0]).join('').slice(0, 2).toUpperCase();
  const svg = `<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><rect width='32' height='32' rx='8' fill='${vars?.['--volt'] || '#d8ff3e'}'/><text x='16' y='22' font-size='15' text-anchor='middle' fill='${vars?.['--on-volt'] || '#0b0b0c'}' font-family='Arial Narrow,sans-serif' font-weight='800'>${esc(letters)}</text></svg>`;
  return `data:image/svg+xml,${encodeURIComponent(svg)}`;
}

// Applique le thème, le nom et le logo de la box, et les garde en cache pour le prochain chargement (voir index.html).
function applyBrand(box) {
  const vars = themeVars(box.theme);
  const root = document.documentElement.style;
  for (const [k, v] of Object.entries(vars || {})) root.setProperty(k, v);
  const icon = favicon(box, vars);
  document.title = box.name || 'Espace adhérent';
  $('link[rel=icon]').href = icon;
  store.set('box.themeVars', vars);
  store.set('box.brand', { name: box.name, logo: box.logo_url || '', icon });
}

// ---------------------------------------------------------------- state
// Tout ce qui appartient au compte connecté : remis à zéro à la déconnexion.
const accountState = () => ({
  user: null,
  membership: null,
  box: null,
  messages: null, // actus de la box (/posts)
  slots: [],
  slotsWeek: null,
  visibleUntil: null,
  nextSlots: null,
  wods: [],
  heroWod: null, // { day, has } : WOD révélé ou non pour le jour de la prochaine séance
  upcoming: [],
  history: null,
  subscriptions: null,
  invoices: null,
  stats: undefined,
  exercises: null,
  perfs: null, // toutes les performances de l'adhérent (mouvements et WOD)
  toScore: null, // WOD récents à noter
  workouts: new Map(), // fiches de WOD avec classement, par id
  details: new Map(), // fiches de cours (GET /classes/{id}), par id
  addSel: null,
  skipped: new Set(),
  loading: false,
  pending: new Set(),
});
// Clés du navigateur propres au compte. Le thème de la box et les préférences de l'appareil (% favoris) restent.
const ACCOUNT_KEYS = ['box.token', 'box.user', 'box.skipped', 'box.msgSeen'];

const state = {
  ...accountState(),
  token: store.get('box.token'),
  user: store.get('box.user'),
  skipped: new Set(store.get('box.skipped') || []),
  tab: ['planning', 'resas', 'perfs', 'stats', 'abo'].includes(location.hash.slice(1)) ? location.hash.slice(1) : 'planning',
  day: startOfDay(new Date()),
  weekStart: startOfWeek(new Date()),
  pctFav: new Set(store.get('box.pctFav') || [70, 80, 90]),
};

function logout(message) {
  if (state.token && !message) fetch(`${API}/tokens/current`, { method: 'DELETE', headers: { authorization: `Bearer ${state.token}` } }).catch(() => {});
  session++; // les réponses encore en route pour ce compte seront ignorées
  ACCOUNT_KEYS.forEach(store.del);
  Object.assign(state, accountState(), { token: null });
  perfsLoading = false;
  lastResults = new Map();
  closeSheet();
  render();
  if (message) toast(message, true);
}

// ---------------------------------------------------------------- règles et formule
const rules = () => state.box?.rules || {};
const checkin = () => state.box?.checkin || {};
const subscription = () => state.membership?.subscription || null;
const offer = () => subscription()?.offer || null;
// Quota de séances de la formule : { max, period: 'week' | 'month' | … } ou null.
const quota = () => (offer()?.max_sessions ? { max: offer().max_sessions, period: offer().quota_period } : null);
const weeklyMax = () => (quota()?.period === 'week' ? quota().max : null);
const maxFuture = () => offer()?.max_future_bookings || null;
const PERIOD = { week: 'semaine', month: 'mois', day: 'jour', year: 'année' };

// ---------------------------------------------------------------- data
async function loadBox() {
  const box = await api('/box');
  state.box = box;
  applyBrand(box);
  render();
}

async function loadMe() {
  const me = await api('/me');
  state.user = me.user;
  state.membership = me.membership;
  store.set('box.user', me.user);
  render();
}

async function loadWeek({ silent = false } = {}) {
  const ws = state.weekStart;
  const weekId = dayKey(ws);
  if (!silent) { state.loading = state.slotsWeek !== weekId; render(); }

  // Réservations : depuis le début de la semaine affichée (ou du mois en cours, pour les quotas) jusqu'à 45 jours.
  const now = new Date();
  const from = new Date(Math.min(ws, startOfWeek(now), startOfMonth(now)));
  const to = addDays(new Date(Math.max(addDays(ws, 7), now)), 45);
  const range = { from: dayKey(ws), to: dayKey(addDays(ws, 6)) };

  const [classes, bookings, wods] = await Promise.allSettled([
    api(`/classes${q(range)}`),
    api(`/bookings${q({ from: dayKey(from), to: dayKey(to), status: 'active' })}`),
    api(`/workouts${q(range)}`),
  ]);
  if (dayKey(state.weekStart) !== weekId) return; // l'utilisateur a changé de semaine entre-temps

  if (classes.status === 'fulfilled') {
    state.slots = classes.value.data.map(toSlot).sort((a, b) => new Date(a.start) - new Date(b.start));
    state.visibleUntil = classes.value.visible_until || null;
    state.slotsWeek = weekId;
  } else if (!silent) toast(classes.reason.message, true);
  if (bookings.status === 'fulfilled') {
    state.upcoming = bookings.value.data.map(fromBooking).sort((a, b) => new Date(a.slot.start) - new Date(b.slot.start));
  }
  state.wods = wods.status === 'fulfilled' ? wods.value.data.map(toWod) : [];
  state.loading = false;
  render();
  loadHeroWod().catch((e) => console.warn('wod prochaine séance', e));
}

const nextSession = () => state.upcoming.find((r) => new Date(r.slot.end) > new Date() && r.status !== 'CANCELLED');
const hasWodOn = (list, d) => list.some((w) => w.wodDate && sameDay(parseDay(w.wodDate), d));

// Le WOD du jour de la prochaine séance est-il révélé ? (souvent la veille : revérifié à chaque rafraîchissement)
async function loadHeroWod() {
  const next = nextSession();
  if (!next) return;
  const d = startOfDay(next.slot.start);
  if (startOfWeek(d).getTime() === state.weekStart.getTime()) {
    state.heroWod = { day: dayKey(d), has: hasWodOn(state.wods, d), at: Date.now() };
    return render();
  }
  if (state.heroWod?.day === dayKey(d) && Date.now() - state.heroWod.at < 5 * 60000) return;
  const data = await api(`/workouts${q({ from: dayKey(d), to: dayKey(d) })}`);
  state.heroWod = { day: dayKey(d), has: data.data.length > 0, at: Date.now() };
  render();
}

async function loadHistory() {
  const now = new Date();
  const data = await api(`/bookings${q({ from: dayKey(addDays(now, -90)), to: dayKey(now), status: 'all' })}`);
  state.history = data.data.map(fromBooking)
    .filter((r) => new Date(r.slot.start) < now)
    .sort((a, b) => new Date(b.slot.start) - new Date(a.slot.start));
  render();
}

async function loadBilling() {
  const [subs, invoices] = await Promise.all([api('/subscriptions'), api('/invoices')]);
  state.subscriptions = subs.data;
  state.invoices = invoices.data;
  render();
}

// Total facturé (factures moins avoirs), en euros.
const invoicedTotal = () => (state.invoices || []).reduce((a, i) => a + (i.kind === 'credit_note' ? -Math.abs(i.total_incl_cents) : i.total_incl_cents), 0) / 100;

async function loadStats() {
  const data = await api(`/bookings${q({ from: dayKey(addDays(new Date(), -5 * 365)), to: dayKey(addDays(new Date(), 60)), status: 'all' })}`);
  if (state.invoices == null) await loadBilling().catch(() => {});
  state.stats = computeStats(data.data.map(fromBooking), { frequency: weeklyMax(), paid: invoicedTotal(), lateUsesSession: rules().late_cancel_uses_session });
  render();
}

// ---------------------------------------------------------------- perfs
let perfsLoading = false;
async function loadPerfs() {
  if (perfsLoading || state.perfs) return;
  perfsLoading = true;
  try {
    const now = new Date();
    const [exercises, perfs, recent] = await Promise.all([
      state.exercises ? null : api('/exercises'),
      api('/performances'),
      api(`/workouts${q({ from: dayKey(addDays(now, -41)), to: dayKey(now) })}`).catch(() => ({ data: [] })),
    ]);
    if (exercises) state.exercises = exercises.data.map((e) => ({ ...e, id: String(e.id) }));
    state.perfs = perfs.data;
    state.toScore = recent.data.filter((w) => w.score_type && w.can_score && !w.my_score).sort((a, b) => parseDay(b.date) - parseDay(a.date));
    if (state.tab === 'perfs') render();
  } catch (e) {
    toast(e.message, true);
  } finally {
    perfsLoading = false;
  }
}

async function reloadPerfs() {
  state.perfs = null;
  await loadPerfs();
}

// Actus de la box. « Non lu » = publié après la dernière ouverture de la fiche de la box ici.
async function loadMessages() {
  state.messages = (await api('/posts')).data;
  render();
}
function unreadMessages() {
  const seen = store.get('box.msgSeen');
  // Première visite : seules les actus de la semaine sont signalées.
  const since = seen ? new Date(seen) : addDays(new Date(), -7);
  return (state.messages || []).filter((m) => new Date(m.created_at) > since);
}

async function loadNextSlots() {
  const now = new Date();
  const [classes] = await Promise.all([
    api(`/classes${q({ from: dayKey(now), to: dayKey(addDays(startOfWeek(now), 13)) })}`),
    state.history ? null : loadHistory(),
  ]);
  state.nextSlots = classes.data.map(toSlot).filter((s) => !s.cancelled);
  render();
}

// Fiche détaillée si elle est chargée, sinon le cours des listes.
const findSlot = (id) => state.details.get(id) || state.slots.find((s) => s.id === id) || state.nextSlots?.find((s) => s.id === id) || state.upcoming.find((r) => r.slot.id === id)?.slot;

function myReservationFor(slotId) {
  const r = state.upcoming.find((x) => x.slotId === slotId && ACTIVE.includes(x.status));
  if (r) return r;
  const s = findSlot(slotId);
  return s?.booking ? toResa(s.booking, s) : null;
}

// ---------------------------------------------------------------- actions
async function book(slotId) {
  await withPending(slotId, async () => {
    const res = await api(`/classes/${slotId}/bookings`, { method: 'POST', body: {} });
    toast(res.message || (res.booking?.status === 'waitlist' ? 'Ajouté à la liste d\'attente' : 'Réservé ✓'));
  });
}

async function cancel(resId, slotId) {
  await withPending(slotId || resId, async () => {
    const res = await api(`/bookings/${resId}`, { method: 'DELETE' });
    toast(res?.message || 'Réservation annulée');
  });
}

async function confirmPresence(slotId) {
  const pos = await new Promise((ok, ko) => {
    if (!navigator.geolocation) return ko(new Error('Géolocalisation indisponible sur cet appareil.'));
    navigator.geolocation.getCurrentPosition(ok, () => ko(new Error('Position refusée : impossible de valider ta présence.')), { enableHighAccuracy: true, timeout: 15000 });
  }).catch((e) => { toast(e.message, true); });
  if (!pos) return;
  await withPending(slotId, async () => {
    const { latitude, longitude, accuracy } = pos.coords;
    const res = await api('/checkins', { method: 'POST', body: { class_id: Number(slotId), method: 'geo', latitude, longitude, accuracy } });
    toast(res.message || 'Présence validée ✓');
  });
}

async function withPending(id, fn) {
  state.pending.add(id);
  render();
  try {
    await fn();
    closeSheet();
    state.details.delete(id);
    await Promise.all([loadWeek({ silent: true }), loadNextSlots().catch(() => {}), loadMe().catch(() => {})]);
  } catch (e) {
    toast(e.message, true);
  } finally {
    state.pending.delete(id);
    render();
  }
}

// ---------------------------------------------------------------- UI helpers
let toastTimer;
function toast(msg, isError = false) {
  if (msg === STALE) return;
  const el = $('#toast');
  el.textContent = msg;
  el.className = `show${isError ? ' err' : ''}`;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => (el.className = ''), isError ? 5000 : 2600);
}

function avatar(u) {
  return `<span class="av" data-name="${esc(`${u?.firstname ?? ''} ${u?.lastname ?? ''}`)}" ${u?.color ? `style="background:${esc(u.color)};color:#fff"` : ''}>${esc(initials(u))}</span>`;
}

const ACTIVE = ['VALIDATED', 'WAITING'];
const isBooked = (r) => r?.status === 'VALIDATED';

// « cette semaine », « semaine prochaine », « semaine dernière » ou « semaine du 12 oct. ».
function weekName(ws) {
  const diff = Math.round((startOfWeek(ws) - startOfWeek(new Date())) / (7 * 864e5));
  return { 0: 'cette semaine', 1: 'semaine prochaine', [-1]: 'semaine dernière' }[diff] ?? `semaine du ${fmtDay(ws, { day: 'numeric', month: 'short' })}`;
}

// Séances réservées sur la période du quota qui contient `d` (semaine ou mois).
function bookedInPeriod(d, period = 'week') {
  const start = period === 'month' ? startOfMonth(d) : startOfWeek(d);
  const end = period === 'month' ? new Date(start.getFullYear(), start.getMonth() + 1, 1) : addDays(start, 7);
  return state.upcoming.filter((r) => isBooked(r) && new Date(r.slot.start) >= start && new Date(r.slot.start) < end).length;
}
const futureCount = () => state.upcoming.filter((r) => ACTIVE.includes(r.status) && new Date(r.slot.start) > new Date()).length;

// Compteurs de la semaine affichée, en une ligne discrète sous son titre.
function weekSummary() {
  const inWeek = bookedInPeriod(state.weekStart);
  const freq = weeklyMax();
  const max = maxFuture();
  const item = (n, m, label) => `<span class="${m && n >= m ? 'full' : ''}"><b>${n}${m ? `/${m}` : ''}</b> ${label}</span>`;
  return `<div class="week-sum">${item(inWeek, freq, `séance${(freq || inWeek) > 1 ? 's' : ''}`)}${max ? item(futureCount(), max, 'résas à venir') : ''}</div>`;
}

const fmtDuration = (min) => {
  min = Math.max(0, Math.round(min));
  if (min < 60) return `${min} min`;
  if (min < 48 * 60) return `${Math.floor(min / 60)} h${min % 60 ? ` ${pad(min % 60)}` : ''}`;
  return `${Math.round(min / 1440)} j`;
};

// Pointage par géolocalisation : fenêtre donnée par la fiche du cours, sinon calculée avec les règles de la box.
function checkinWindow(s) {
  const c = checkin();
  if (!c.enabled) return null;
  if (s.checkin?.opens_at) return { opens: new Date(s.checkin.opens_at).getTime(), closes: new Date(s.checkin.closes_at).getTime() };
  const start = new Date(s.start).getTime();
  return { opens: start - (c.opens_minutes ?? 30) * 60000, closes: start + (c.closes_minutes ?? 15) * 60000 };
}
function canConfirm(s, r) {
  if (!isBooked(r) || r.checkedIn || !checkin().geo) return false;
  const w = checkinWindow(s);
  return !!w && Date.now() >= w.opens && Date.now() <= w.closes;
}

// Heure limite d'annulation sans pénalité (fiche du cours, sinon cancellation_hours avant le début).
const noPenaltyMinutes = () => (rules().cancellation_hours != null ? rules().cancellation_hours * 60 : null);
function cancelDeadline(r) {
  if (!isBooked(r)) return null;
  const d = findSlot(r.slot.id)?.cancellationDeadline;
  if (d) return new Date(d).getTime();
  const limit = noPenaltyMinutes();
  return limit != null ? new Date(r.slot.start).getTime() - limit * 60000 : null;
}
const lateLabel = () => (rules().late_cancel_uses_session ? 'elle sera décomptée de ta formule' : 'elle sera comptée comme tardive');

const fmtCountdown = (ms) => {
  const t = Math.max(0, Math.floor(ms / 1000));
  const h = Math.floor(t / 3600);
  if (h >= 24) return `${Math.floor(h / 24)} j ${h % 24} h ${pad(Math.floor((t % 3600) / 60))}`;
  return `${h ? `${h}:` : ''}${h ? pad(Math.floor((t % 3600) / 60)) : Math.floor((t % 3600) / 60)}:${pad(t % 60)}`;
};
// Compte à rebours mis à jour chaque seconde (voir tickCountdowns) ; `over` remplace le contenu à l'échéance.
const countdown = (deadline, over) => `<span class="cd-v" data-deadline="${deadline}" data-over="${esc(over)}">${fmtCountdown(deadline - Date.now())}</span>`;

// Rappel discret sur les cartes : seulement le jour J (avant, c'est sans enjeu).
function cancelInfo(r) {
  if (!r || new Date(r.slot.start) < new Date()) return '';
  if (r.status === 'WAITING') return `<span class="hint">${r.waitlistPosition ? `#${r.waitlistPosition} sur la liste d'attente` : 'Sur liste d\'attente'}</span>`;
  const deadline = cancelDeadline(r);
  if (!deadline || deadline - Date.now() > 24 * 3600e3) return '';
  return deadline > Date.now()
    ? `<span class="hint">Annulable jusqu'à ${fmtTime(deadline)}</span>`
    : '<span class="hint warn">Annulation tardive</span>';
}

// Bloc détaillé de la fiche d'un cours réservé.
function cancelTimer(r) {
  const deadline = cancelDeadline(r);
  if (!deadline || new Date(r.slot.start) < new Date()) return '';
  if (deadline <= Date.now()) {
    return `<div class="cd-box over">${ICONS.hourglass}<div><b>Annulation tardive</b><small>Le délai était ${fmtTime(deadline)} : si tu annules, ${lateLabel()}.</small></div></div>`;
  }
  const soon = deadline - Date.now() < 24 * 3600e3;
  const limit = noPenaltyMinutes();
  return `<div class="cd-box">${ICONS.hourglass}<div>
      <small>Temps restant pour annuler</small>
      <b>${soon ? countdown(deadline, 'Fermé') : fmtDuration((deadline - Date.now()) / 60000)}</b>
      <small>Jusqu'à ${soon ? '' : `${fmtDay(deadline, { weekday: 'long', day: 'numeric', month: 'long' })} `}${fmtTime(deadline)}${limit != null ? `, soit ${fmtDuration(limit)} avant le cours` : ''}</small>
    </div></div>`;
}

// Ce qui empêcherait de réserver ce cours : quota de la formule, réservations à venir.
function limitNote(s) {
  const notes = [];
  const qt = quota();
  if (qt && (qt.period === 'week' || qt.period === 'month')) {
    const n = bookedInPeriod(s.start, qt.period);
    if (n >= qt.max) notes.push(`Quota ${PERIOD[qt.period]} atteint (${n}/${qt.max})`);
  }
  const max = maxFuture();
  if (max && futureCount() >= max) notes.push(`${futureCount()}/${max} résas à venir`);
  if (state.membership?.suspension) notes.push(state.membership.suspension);
  return notes.length ? `<span class="hint warn">${esc(notes.join(' · '))}</span>` : '';
}

const slotTitle = (s) => s.alternativeTitle || s.slotType?.name || 'Cours';

function statusTag(r, past = false) {
  switch (r?.status) {
    case 'VALIDATED': return r.checkedIn ? '<span class="tag ok">Présent ✓</span>' : past ? '' : '<span class="tag ok">Réservé</span>';
    case 'WAITING': return `<span class="tag warn">Attente${r.waitlistPosition ? ` #${r.waitlistPosition}` : ''}</span>`;
    case 'CANCELLED': return `<span class="tag neutral">${r.late ? 'Annulé tard' : 'Annulé'}</span>`;
    case 'ABSENT': return '<span class="tag danger">Absent</span>';
    default: return '';
  }
}

function gauge(s) {
  const n = s.numberOfReservation ?? 0;
  const max = s.listSize || 0;
  const full = n >= max;
  // Une graduation par place quand c'est lisible, sinon une jauge continue.
  return max && max <= 30
    ? `<div class="ticks ${full ? 'full' : n / max >= 0.8 ? 'almost' : ''}">${[...Array(max)].map((_, i) => `<i class="${i < n ? 'on' : ''}"></i>`).join('')}</div>`
    : `<div class="bar ${full ? 'full' : ''}"><span style="width:${max ? Math.min(100, (n / max) * 100) : 0}%"></span></div>`;
}

function fillBar(s) {
  const n = s.numberOfReservation ?? 0;
  const max = s.listSize || 0;
  const left = Math.max(0, max - n);
  // La box peut ajouter des personnes au-delà de la limite (surbooking).
  const over = n > max ? ` · ${n - max} en surnombre` : '';
  const label = n >= max ? `Complet${over}${s.numberOfWaiting ? ` · ${s.numberOfWaiting} en attente` : ''}` : `${left} place${left > 1 ? 's' : ''}`;
  return `<div class="fill">${gauge(s)}<span class="fill-lbl"><b>${n}/${max}</b> ${label}</span></div>`;
}

// Jauge de la liste : cases + libellé court à largeur fixe (les cases gardent la même taille).
function fillCompact(s) {
  const n = s.numberOfReservation ?? 0;
  const max = s.listSize || 0;
  const left = Math.max(0, max - n);
  const label = n >= max ? (s.numberOfWaiting ? `${s.numberOfWaiting} en att.` : 'Complet') : `${left} libre${left > 1 ? 's' : ''}`;
  return `<div class="fill-row" title="${n}/${max} inscrits">${gauge(s)}<span class="fill-short">${label}</span></div>`;
}

const muted = (text) => `<span class="muted" style="font-size:13px">${esc(text)}</span>`;

function slotAction(s, r, compact = false) {
  const busy = `${state.pending.has(s.id) ? ' busy' : ''}${compact ? ' sm' : ''}`;
  if (new Date(s.end) < new Date()) return '';
  if (s.cancelled) return compact ? '' : muted('Cours annulé par la box');
  if (canConfirm(s, r)) return `<button class="btn primary${busy}" data-action="confirm" data-slot="${s.id}">Je suis là</button>`;
  if (r) return `<button class="btn cancel${busy}" data-action="ask-cancel" data-res="${r.id}" data-slot="${s.id}">${r.status === 'WAITING' ? 'Quitter' : 'Annuler'}</button>`;
  const closes = s.bookingClosesAt ? new Date(s.bookingClosesAt) : new Date(new Date(s.start) - (rules().booking_closes_minutes || 0) * 60000);
  if (closes < new Date()) return muted('Fermé');
  if (s.bookingOpensAt && new Date(s.bookingOpensAt) > new Date()) {
    return muted(compact ? 'Bientôt' : `Ouverture ${fmtDay(s.bookingOpensAt, { weekday: 'long', day: 'numeric', month: 'long' })} à ${fmtTime(s.bookingOpensAt)}`);
  }
  const full = (s.numberOfReservation ?? 0) >= s.listSize;
  if (full && rules().waitlist_enabled === false) return muted('Complet');
  return full
    ? `<button class="btn join-wait${busy}" data-action="book" data-slot="${s.id}" title="M'inscrire sur la liste d'attente"><i>+</i> ${compact ? 'Attente' : 'Liste d\'attente'}</button>`
    : `<button class="btn primary${busy}" data-action="book" data-slot="${s.id}">Réserver</button>`;
}

// ---------------------------------------------------------------- views
function brandLogo(box) {
  const logo = box?.logo_url || box?.logo;
  const letters = (box?.name || '+').split(/\s+/).map((w) => w[0]).join('').slice(0, 2).toUpperCase();
  return `<span class="logo">${logo ? `<img src="${esc(logo)}" alt="" onerror="this.remove()">` : esc(letters)}</span>`;
}

// Connexion par mot de passe (par défaut) ou par code à usage unique reçu par e-mail ou SMS.
// login.mode : 'password' | 'code' ; login.sent : { channel, message } une fois le code demandé.
const login = { mode: 'password', email: '', sent: null };

function viewLogin() {
  const brand = store.get('box.brand') || {};
  const email = (autofocus = true) => `<label class="field">Email<input name="email" type="email" autocomplete="username" required ${autofocus ? 'autofocus' : ''} value="${esc(login.email)}"></label>`;
  let body;
  if (login.mode === 'password') {
    body = `<p>Connecte-toi avec ton compte adhérent.</p>
      ${email()}
      <label class="field">Mot de passe<input name="password" type="password" autocomplete="current-password" required></label>
      <div class="error" id="login-error"></div>
      <button class="btn primary block" type="submit">Se connecter</button>
      <button class="link-btn login-alt" type="button" data-action="login-mode" data-mode="code">Recevoir un code par e-mail ou SMS</button>`;
  } else if (!login.sent) {
    body = `<p>Reçois un code de connexion à usage unique.</p>
      ${email()}
      <div class="error" id="login-error"></div>
      <div class="login-channels">
        <button class="btn primary" type="submit" name="channel" value="email">${ICONS.mail}E-mail</button>
        <button class="btn primary" type="submit" name="channel" value="sms">${ICONS.phone}SMS</button>
      </div>
      <button class="link-btn login-alt" type="button" data-action="login-mode" data-mode="password">Utiliser mon mot de passe</button>`;
  } else {
    body = `<p class="login-sent">${esc(login.sent.message)}</p>
      <input type="hidden" name="email" value="${esc(login.email)}">
      <label class="field">Code reçu<input name="code" class="code-in" type="text" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]{6}" maxlength="6" placeholder="••••••" required autofocus></label>
      <div class="error" id="login-error"></div>
      <button class="btn primary block" type="submit">Se connecter</button>
      <div class="login-links">
        <button class="link-btn" type="button" data-action="resend-code">Renvoyer le code</button>
        <button class="link-btn" type="button" data-action="login-mode" data-mode="code">Changer d'e-mail</button>
        <button class="link-btn" type="button" data-action="login-mode" data-mode="password">Mot de passe</button>
      </div>`;
  }
  return `<main class="login">
    <form id="login-form" autocomplete="on" data-mode="${login.mode}${login.sent ? '-sent' : ''}">
      ${brandLogo(brand)}
      <h1>${esc(brand.name || 'Ma box')}</h1>
      ${body}
      <p class="muted" style="font-size:12px;margin-top:4px">Les mêmes identifiants que ton espace adhérent sur le site de la box.</p>
      <p class="version">Version ${VERSION}</p>
    </form>
  </main>`;
}

function renderLogin() {
  $('#app').innerHTML = viewLogin();
  $('#login-form [autofocus]')?.focus();
}

function setLoginMode(mode) {
  const typed = $('#login-form input[name=email]')?.value.trim();
  if (typed) login.email = typed;
  login.mode = mode;
  login.sent = null;
  renderLogin();
}

// Demande d'un code : même réponse que le compte existe ou non (message à afficher tel quel).
async function sendLoginCode(email, channel) {
  const res = await api('/login-codes', { method: 'POST', body: { email, channel } });
  login.email = email;
  login.sent = { channel, message: res?.message || (channel === 'sms' ? 'Si un compte existe, un code t\'a été envoyé par SMS.' : 'Si un compte existe, un code t\'a été envoyé par e-mail.') };
}

const loginDevice = () => `Peppy+ sur ${/iPhone|iPad/.test(navigator.userAgent) ? 'iPhone' : /Android/.test(navigator.userAgent) ? 'Android' : 'navigateur'}`;

async function signIn(credentials) {
  const res = await api('/tokens', { method: 'POST', body: { ...credentials, device: loginDevice() } });
  state.token = res.token;
  state.user = res.user;
  store.set('box.token', state.token);
  store.set('box.user', state.user);
  Object.assign(login, { mode: 'password', email: '', sent: null });
  $('#app').innerHTML = '';
  await boot();
}

function viewHeader() {
  const box = state.box || store.get('box.brand') || {};
  const upcoming = state.upcoming.filter((r) => new Date(r.slot.end) > new Date()).length;
  const unread = unreadMessages().length;
  return `<header class="top"><div class="top-inner">
    <button class="logo-btn" data-action="box-info" title="Ta box : actus et infos" aria-label="${esc(box.name || 'Ta box')} : actus et infos${unread ? ` (${unread} actu${unread > 1 ? 's' : ''} non lue${unread > 1 ? 's' : ''})` : ''}">${brandLogo(box)}${unread ? '<span class="dot"></span>' : ''}</button>
    <div class="top-title"><b>${esc(box.name || 'Ma box')}</b><small>Salut ${esc(cap(state.user?.first_name?.trim()))} 👋</small></div>
    <button class="icon-btn resa-btn" data-action="tab" data-tab="resas" title="Mes réservations" aria-label="Mes réservations${upcoming ? ` (${upcoming} à venir)` : ''}">${ICONS.ticket}${upcoming ? `<span class="badge">${upcoming}</span>` : ''}</button>
    <button class="icon-btn" data-action="refresh" title="Rafraîchir">${ICONS.refresh}</button>
    <button class="icon-btn" data-action="logout" title="Se déconnecter">${ICONS.logout}</button>
  </div></header>`;
}

function viewTabs() {
  // « Mes résas » s'ouvre depuis le planning, qui reste l'onglet actif.
  const current = state.tab === 'resas' ? 'planning' : state.tab;
  const tab = (id, icon, label) => `<button data-action="tab" data-tab="${id}" ${current === id ? 'aria-current="page"' : ''}>${icon}<span>${label}</span></button>`;
  return `<nav class="tabs">
    ${tab('planning', ICONS.calendar, 'Planning')}
    ${tab('perfs', ICONS.dumbbell, 'Perfs')}
    ${tab('stats', ICONS.chart, 'Stats')}
    ${tab('abo', ICONS.card, 'Formule')}
  </nav>`;
}

// Prochaine séance : une ligne compacte (date, heure, cours, délai, minuteur).
function viewHero() {
  const next = nextSession();
  if (!next) return '';
  const d = new Date(next.slot.start);
  // Bouton WOD seulement si on sait qu'il est révélé (semaine affichée, ou vérification à part).
  const wod = startOfWeek(d).getTime() === state.weekStart.getTime() ? hasWodOn(state.wods, d) : state.heroWod?.day === dayKey(d) && state.heroWod.has;
  const today = heroTimer(next);
  const small = today ? '' : heroCountdown(next);
  const confirm = canConfirm(next.slot, next);
  return `<section class="hero ${next.status === 'WAITING' ? 'is-wait' : ''}" data-action="goto-slot" data-slot="${next.slot.id}" data-start="${next.slot.start}">
    <div class="hero-date"><small>${fmtDay(d, { weekday: 'short' }).replace('.', '')}</small><b>${d.getDate()}</b></div>
    <div class="hero-main">
      <span class="hero-k">${next.status === 'WAITING' ? `Liste d'attente${next.waitlistPosition ? ` #${next.waitlistPosition}` : ''}` : 'Prochaine séance'} · ${esc(relative(d))}</span>
      <b class="hero-title">${fmtTime(d)} · ${esc(slotTitle(next.slot))}</b>
    </div>
    ${today}
    ${small || wod || confirm ? `<div class="hero-actions">
      ${confirm ? `<button class="btn primary sm" data-action="confirm" data-slot="${next.slot.id}">Je suis là</button>` : ''}
      ${wod ? `<button class="btn ghost sm" data-action="goto-wod" data-day="${dayKey(d)}">Voir le WOD ›</button>` : ''}
      ${small}
    </div>` : ''}
  </section>`;
}

// Avant le jour J : temps restant pour annuler, en petit sur la ligne des boutons.
function heroCountdown(r) {
  const deadline = cancelDeadline(r);
  if (!deadline || deadline <= Date.now()) return '';
  return `<span class="hero-cd-sm" title="Annulable jusqu'au ${esc(fmtDay(deadline))} à ${fmtTime(deadline)}">${ICONS.hourglass}Annulation ${countdown(deadline, 'fermée')}</span>`;
}

function heroTimer(r) {
  const deadline = cancelDeadline(r);
  if (!deadline || !sameDay(r.slot.start, new Date()) || new Date(r.slot.start) < new Date()) return '';
  return deadline > Date.now()
    ? `<div class="hero-cd" title="Temps restant pour annuler">${ICONS.hourglass}${countdown(deadline, 'fermée')}</div>`
    : `<div class="hero-cd over" title="Annulation tardive">${ICONS.hourglass}<span>tardive</span></div>`;
}

// ---------------------------------------------------------------- suggestions
// Une habitude = même jour, même type de cours, à ±1 h, sur au moins 2 des 8 dernières semaines.
const HABIT_WEEKS = 8;
const typeKey = (s) => (s.slotType?.name || slotTitle(s)).trim().toUpperCase();
const minOfDay = (d) => { d = new Date(d); return d.getHours() * 60 + d.getMinutes(); };

function suggestions() {
  if (!state.nextSlots || !state.history) return [];
  const now = new Date();
  const thisWeek = startOfWeek(now);
  const from = addDays(thisWeek, -7 * HABIT_WEEKS);
  const done = state.history.filter((r) => isBooked(r) && new Date(r.slot.start) >= from && new Date(r.slot.start) < thisWeek);
  const booked = state.upcoming.filter((r) => ACTIVE.includes(r.status));
  const closing = (rules().booking_closes_minutes || 0) * 60000;
  const freq = weeklyMax();

  const scored = state.nextSlots
    .filter((s) => new Date(s.start) - closing > now && !myReservationFor(s.id))
    .filter((s) => !booked.some((r) => sameDay(r.slot.start, s.start))) // déjà une séance ce jour-là
    .map((s) => {
      const wd = new Date(s.start).getDay();
      const matches = done.filter((r) => new Date(r.slot.start).getDay() === wd && typeKey(r.slot) === typeKey(s) && Math.abs(minOfDay(r.slot.start) - minOfDay(s.start)) <= 60);
      const weeks = new Set(matches.map((r) => dayKey(startOfWeek(r.slot.start)))).size;
      const gap = matches.length ? Math.min(...matches.map((r) => Math.abs(minOfDay(r.slot.start) - minOfDay(s.start)))) : 99;
      return { s, weeks, gap };
    })
    .filter((x) => x.weeks >= 2);

  // Un seul cours proposé par jour : le plus habituel, puis le plus proche de l'heure habituelle.
  const best = new Map();
  for (const x of scored) {
    const k = dayKey(x.s.start);
    const cur = best.get(k);
    if (!cur || x.weeks > cur.weeks || (x.weeks === cur.weeks && x.gap < cur.gap)) best.set(k, x);
  }

  // Semaine par semaine, dans la limite du quota : les cours libres d'abord, puis les plus habituels.
  // On n'en montre que 2 ; dès qu'on réserve ou qu'on passe, la suivante prend la place.
  const weeks = new Map();
  for (const x of best.values()) {
    if (state.skipped.has(x.s.id)) continue;
    const k = startOfWeek(x.s.start).getTime();
    (weeks.get(k) || weeks.set(k, []).get(k)).push(x);
  }
  const isFull = (s) => (s.numberOfReservation ?? 0) >= s.listSize;
  return [...weeks.entries()].sort(([a], [b]) => a - b).flatMap(([ws, items]) => {
    const left = freq ? Math.max(0, freq - bookedInPeriod(new Date(ws))) : items.length;
    return items.sort((a, b) => isFull(a.s) - isFull(b.s) || b.weeks - a.weeks || new Date(a.s.start) - new Date(b.s.start)).slice(0, left);
  }).slice(0, 2);
}

function viewSuggestions() {
  const list = suggestions();
  if (!list.length) return '';
  return `<section class="sugg-box" aria-label="Suggestions">
    <div class="sugg-top">${ICONS.spark}<div><b>Suggestions pour toi</b><small>D'après tes habitudes des ${HABIT_WEEKS} dernières semaines</small></div></div>
    ${list.map(({ s, weeks }) => {
      const n = s.numberOfReservation ?? 0;
      const full = n >= s.listSize;
      const busy = state.pending.has(s.id) ? ' busy' : '';
      return `<div class="sugg-row" data-action="open-slot" data-slot="${s.id}">
        <span class="sugg-when">${fmtDay(s.start, { weekday: 'short' }).replace('.', '')} ${new Date(s.start).getDate()}<b>${fmtTime(s.start)}</b></span>
        <span class="sugg-info"><b>${esc(slotTitle(s))}</b><small>${weeks >= HABIT_WEEKS ? 'chaque semaine' : `${weeks} sem. sur ${HABIT_WEEKS}`} · ${full ? 'complet' : `${s.listSize - n} place${s.listSize - n > 1 ? 's' : ''}`}</small></span>
        <button class="btn sm ${full ? 'join-wait' : 'primary'}${busy}" data-action="book" data-slot="${s.id}" ${full ? 'title="M\'inscrire sur la liste d\'attente"' : ''}>${full ? '+ Attente' : 'Réserver'}</button>
        <button class="sugg-skip" data-action="skip-sugg" data-slot="${s.id}" title="Passer cette suggestion" aria-label="Passer">×</button>
      </div>`;
    }).join('')}
  </section>`;
}

function emptyPlanning() {
  if (state.slots.length) return '<div class="empty"><b>Aucun cours</b>Rien ce jour-là.</div>';
  const next = rules().next_planning_publication;
  const until = state.visibleUntil || rules().planning_visible_until;
  const why = next
    ? `Le planning sera publié ${fmtDay(next, { weekday: 'long', day: 'numeric', month: 'long' })} à ${fmtTime(next)}.`
    : until && new Date(until) < state.weekStart
      ? `Le planning est publié jusqu'au ${fmtDay(until, { day: 'numeric', month: 'long' })}.`
      : 'Le planning n\'est pas encore publié.';
  return `<div class="empty"><b>Aucun cours</b>${esc(why)}</div>`;
}

function viewPlanning() {
  const today = startOfDay(new Date());
  const days = [...Array(7)].map((_, i) => addDays(state.weekStart, i));
  const resByDay = {};
  for (const r of state.upcoming) (resByDay[dayKey(r.slot.start)] ||= []).push(r);

  const daySlots = state.slots.filter((s) => sameDay(s.start, state.day));
  const dayWods = state.wods.filter((w) => w.wodDate && sameDay(parseDay(w.wodDate), state.day));

  let list;
  if (state.loading || !state.slotsWeek) list = '<div class="skeleton"></div><div class="skeleton"></div><div class="skeleton"></div>';
  else if (!daySlots.length) list = emptyPlanning();
  else list = daySlots.map(viewSlot).join('');

  return `${viewHero()}
    ${viewSuggestions()}
    <div class="week-nav">
      <div><h2>${cap(weekName(state.weekStart))}</h2>${weekSummary()}</div>
      <div class="nav">
        <button class="chip-btn" data-action="week" data-dir="-1" aria-label="Semaine précédente">←</button>
        <button class="chip-btn" data-action="today">Aujourd'hui</button>
        <button class="chip-btn" data-action="week" data-dir="1" aria-label="Semaine suivante">→</button>
      </div>
    </div>
    <div class="days">
      ${days.map((d) => {
        const res = resByDay[dayKey(d)] || [];
        return `<button class="day ${d < today ? 'past' : ''} ${sameDay(d, today) ? 'today' : ''}" data-action="day" data-day="${dayKey(d)}" aria-pressed="${sameDay(d, state.day)}">
          <small>${fmtDay(d, { weekday: 'short' }).replace('.', '')}</small><b>${d.getDate()}</b>
          <span class="dots">${res.slice(0, 3).map((r) => `<i class="${r.status === 'WAITING' ? 'wait' : ''}"></i>`).join('')}</span>
        </button>`;
      }).join('')}
    </div>
    <div class="section-title">${fmtDay(state.day)}</div>
    <div class="list">
      ${dayWods.map((w) => viewWod(w)).join('')}
      ${list}
    </div>`;
}

// WOD du jour, avec accès au classement et à la saisie du score.
function viewWod(w, { open } = {}) {
  const blocks = viewBlocks(w.blocks);
  const scoreBtn = w.score_type
    ? `<button class="btn ${w.can_score && !w.my_score ? 'primary' : 'ghost'} sm wod-cta" data-action="open-workout" data-id="${w.id}">${w.my_score ? 'Mon score · classement ›' : w.can_score ? 'Noter mon score ›' : 'Classement ›'}</button>`
    : '';
  return `<details class="card wod" ${open ?? (w.blocks || []).length <= 3 ? 'open' : ''}>
    <summary>🏋️ WOD · ${esc(w.name || w.title)} ${w.slotType || w.type ? `<span class="tag neutral">${esc((w.slotType || w.type).name)}</span>` : ''}<span class="chev">${ICONS.chev}</span></summary>
    <div class="body">${blocks || '<p class="muted" style="margin-top:12px">Pas de détail.</p>'}${scoreBtn}</div>
  </details>`;
}

function viewSlot(s) {
  const r = myReservationFor(s.id);
  const past = new Date(s.end) < new Date();
  // Carte compacte sur 2 lignes : coach, inscrits, délais et quotas sont dans la fiche du cours.
  return `<article class="card slot ${past || s.cancelled ? 'is-past' : ''} ${isBooked(r) ? 'mine' : ''} ${r?.status === 'WAITING' ? 'waiting' : ''}" data-action="open-slot" data-slot="${s.id}">
    <div class="time"><b>${fmtTime(s.start)}</b><small>${minutes(s.start, s.end)}′</small></div>
    <div class="info">
      <div class="name">${esc(slotTitle(s))} ${s.cancelled ? '<span class="tag danger">Annulé</span>' : statusTag(r)}</div>
      ${s.cancelled ? `<div class="meta">${esc(s.cancelReason || 'Cours annulé par la box')}</div>` : fillCompact(s)}
    </div>
    <div class="act">${slotAction(s, r, true)}</div>
  </article>`;
}

function viewResas() {
  const now = new Date();
  const upcoming = state.upcoming.filter((r) => new Date(r.slot.end) > now);
  const item = (r, actions = true) => `<article class="card resa">
    <div class="datebox"><small>${fmtDay(r.slot.start, { weekday: 'short' }).replace('.', '')}</small><b>${new Date(r.slot.start).getDate()}</b><small class="my">${fmtDay(r.slot.start, { month: 'short' }).replace('.', '')} ${new Date(r.slot.start).getFullYear()}</small></div>
    <div class="grow">
      <div class="row"><b>${esc(slotTitle(r.slot))}</b>${statusTag(r, !actions)}</div>
      <div class="meta">${fmtTime(r.slot.start)} – ${fmtTime(r.slot.end)}${r.slot.coaches?.length ? ` · ${esc(r.slot.coaches.map((c) => c.firstname).join(', '))}` : ''}</div>
      ${actions ? `<div class="meta">${esc(relative(r.slot.start))}</div>${cancelInfo(r)}` : ''}
    </div>
    ${actions ? slotAction(r.slot, r) : ''}
  </article>`;

  const hist = state.history;
  const done = hist?.filter(isBooked).length ?? 0;
  return `<button class="back" data-action="tab" data-tab="planning">‹ Planning</button>
    <h2 class="page-title">Mes réservations</h2>
    <div class="section-title">À venir</div>
    <div class="list">${upcoming.length ? upcoming.map((r) => item(r)).join('') : '<div class="empty"><b>Aucune réservation</b>Va dans le planning pour réserver un cours.</div>'}</div>
    <div class="section-title">Historique (90 jours)${hist ? ` · ${plural(done, 'séance')}` : ''}</div>
    <div class="list">${hist == null ? '<div class="skeleton"></div>' : hist.length ? hist.map((r, i) => {
      // Les dates seules (« mar 29 ») sont ambiguës sur 90 jours : un séparateur par mois.
      const m = fmtDay(r.slot.start, { month: 'long', year: 'numeric' });
      const sep = i && m !== fmtDay(hist[i - 1].slot.start, { month: 'long', year: 'numeric' }) ? `<div class="month-sep">${m}</div>` : '';
      return sep + item(r, false);
    }).join('') : '<div class="empty">Rien sur les 90 derniers jours.</div>'}</div>`;
}

// ---------------------------------------------------------------- formule, factures, règles
function viewRules() {
  const p = rules();
  const c = checkin();
  const m = state.membership || {};
  const qt = quota();
  const max = maxFuture();
  const rows = [
    qt && [`Séances par ${PERIOD[qt.period] || qt.period}`, `${qt.max} max`, `${m.used ?? 0} utilisée${(m.used ?? 0) > 1 ? 's' : ''} sur la période en cours`],
    max && ['Réservations à venir', `${max} max`, `${m.upcoming ?? futureCount()} en cours`],
    p.booking_window_days && ['Ouverture des réservations', `${p.booking_window_days} jours avant`],
    p.booking_closes_minutes != null && ['Fin des réservations', p.booking_closes_minutes ? `${fmtDuration(p.booking_closes_minutes)} avant le cours` : 'au début du cours'],
    p.cancellation_hours != null && ['Annulation', `jusqu'à ${fmtDuration(p.cancellation_hours * 60)} avant`, p.late_cancel_uses_session ? 'ensuite, la séance est décomptée' : 'ensuite, comptée comme tardive'],
    p.waitlist_enabled != null && ['Liste d\'attente', p.waitlist_enabled ? 'oui' : 'non'],
    m.no_show_ban_after && ['Absences', `${m.no_shows ?? 0}/${m.no_show_ban_after}`, `sur ${m.no_show_window_days} jours, avant blocage des réservations${p.no_show_fee_cents ? ` · ${money(p.no_show_fee_cents)} par absence` : ''}`],
    c.enabled && ['Pointage', [c.geo && 'position', c.qr && 'QR code'].filter(Boolean).join(' ou ') || 'oui', `de ${fmtDuration(c.opens_minutes ?? 0)} avant à ${fmtDuration(c.closes_minutes ?? 0)} après le début${c.required ? ' · obligatoire' : ''}`],
  ].filter(Boolean);
  if (!rows.length) return '';
  return `<div class="section-title">Règles de ta box</div>
    <section class="card rules">${rows.map(([k, v, sub]) => `<div class="rule"><span>${esc(k)}</span><b>${esc(v)}</b>${sub ? `<small>${esc(sub)}</small>` : ''}</div>`).join('')}</section>`;
}

const SUB_ST = { active: ['ok', 'Active'], pending: ['warn', 'En attente'], paused: ['neutral', 'En pause'], past_due: ['danger', 'Paiement refusé'], cancelled: ['neutral', 'Résiliée'], expired: ['neutral', 'Terminée'] };
const PAY_METHOD = { sepa: 'Prélèvement SEPA', card: 'Carte bancaire', cash: 'Espèces', cheque: 'Chèque', check: 'Chèque', transfer: 'Virement', online: 'Paiement en ligne' };
const payMethod = (m) => PAY_METHOD[m] || m || '';

function subscriptionCard(s) {
  const [cls, label] = SUB_ST[s.status] || ['neutral', s.status];
  const o = s.offer || {};
  const m = state.membership || {};
  const current = subscription()?.id === s.id;
  const rows = [];
  if (s.paused_from) rows.push(['Pause', s.paused_until ? `du ${fmtDate(s.paused_from)} au ${fmtDate(s.paused_until)}` : `depuis le ${fmtDate(s.paused_from)}`]);
  if (s.commitment_until && parseDay(s.commitment_until) > new Date()) rows.push(['Engagement', `jusqu'au ${fmtDate(s.commitment_until)}`]);
  if (s.end_date) rows.push(['Fin', `le ${fmtDate(s.end_date)}`]);
  if (s.payment_method) rows.push(['Paiement', payMethod(s.payment_method)]);
  const qt = o.max_sessions ? { max: o.max_sessions, period: o.quota_period } : null;
  const bars = [];
  if (current && qt) bars.push([`Séances · ${PERIOD[qt.period] || qt.period}`, m.used ?? 0, qt.max]);
  if (current && o.max_future_bookings) bars.push(['Réservations à venir', m.upcoming ?? futureCount(), o.max_future_bookings]);
  return `<article class="card enroll">
    <div class="row" style="justify-content:space-between"><h3>${esc(o.name || 'Formule')}</h3><span class="tag ${cls}">${label}</span></div>
    <div class="muted" style="font-size:13px">depuis le ${fmtDate(s.start_date)} · ${money(s.price_cents ?? o.price_cents ?? 0)}${o.kind === 'membership' ? '/mois' : ''}</div>
    ${s.status === 'past_due' ? '<div class="alert">Le dernier paiement a été refusé. Rapproche-toi de ta box pour régulariser.</div>' : ''}
    ${rows.length ? `<dl class="kv renewal">${rows.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('')}</dl>` : ''}
    <div class="stats">
      ${s.sessions_left != null ? `<div class="stat"><b>${s.sessions_left}${o.sessions_count ? `<span class="of">/${o.sessions_count}</span>` : ''}</b><small>séances restantes</small></div>` : ''}
      ${current ? `<div class="stat"><b>${bookedInPeriod(new Date())}${weeklyMax() ? `<span class="of">/${weeklyMax()}</span>` : ''}</b><small>réservées cette semaine</small></div>` : ''}
      ${o.validity_days ? `<div class="stat"><b>${o.validity_days} j</b><small>de validité</small></div>` : ''}
      ${current && m.no_shows ? `<div class="stat"><b>${m.no_shows}</b><small>absence${m.no_shows > 1 ? 's' : ''} sur ${m.no_show_window_days} j</small></div>` : ''}
    </div>
    ${bars.length ? `<div class="quota">${bars.map(([lbl, used, max]) => {
      const ratio = max ? Math.min(1, used / max) : 0;
      return `<div class="quota-row"><span class="lbl">${esc(lbl)}</span><div class="bar ${used >= max ? 'full' : ratio >= 0.8 ? 'almost' : ''}"><span style="width:${ratio * 100}%"></span></div><b>${used}/${max}</b></div>`;
    }).join('')}</div>` : ''}
  </article>`;
}

function invoiceList(list) {
  return `<ul class="invoices">${[...list].sort((a, b) => new Date(b.issued_at) - new Date(a.issued_at)).map((i) => {
    const what = (i.lines || []).map((l) => `${l.quantity > 1 ? `${l.quantity} × ` : ''}${l.label?.trim()}`).join(', ');
    const credit = i.kind === 'credit_note';
    return `<li><span class="grow">${fmtDate(i.issued_at)}<small>${esc(i.number)}${what ? ` · ${esc(what)}` : ''}</small></span><b>${credit ? '−' : ''}${money(Math.abs(i.total_incl_cents))}</b>${credit ? '<span class="tag neutral">Avoir</span>' : ''}<button class="btn ghost sm pdf-btn" data-action="pdf" data-id="${i.id}" data-number="${esc(i.number)}" title="Télécharger le PDF">PDF</button></li>`;
  }).join('')}</ul>`;
}

function viewAbo() {
  if (state.subscriptions == null) return '<div class="section-title">Ma formule</div><div class="skeleton" style="height:180px"></div>';
  const isOld = (s) => s.status === 'expired' || s.status === 'cancelled';
  const current = state.subscriptions.filter((s) => !isOld(s));
  const old = state.subscriptions.filter(isOld);
  const invoices = state.invoices || [];
  const suspension = state.membership?.suspension;
  const banned = state.membership?.banned_until && new Date(state.membership.banned_until) > new Date();
  return `<div class="section-title">Ma formule</div>
    ${suspension ? `<div class="alert" style="margin-bottom:8px">${esc(suspension)}</div>` : ''}
    ${banned ? `<div class="alert" style="margin-bottom:8px">Réservations bloquées jusqu'au ${esc(fmtDay(state.membership.banned_until, { day: 'numeric', month: 'long' }))} à ${fmtTime(state.membership.banned_until)}, après trop d'absences.</div>` : ''}
    <div class="list">${current.map(subscriptionCard).join('') || '<div class="empty"><b>Aucune formule en cours</b>Les formules s\'achètent dans ton espace adhérent sur le site de la box.</div>'}</div>
    ${viewRules()}
    ${invoices.length ? `<div class="section-title">Factures</div><details class="card pay solo" open><summary>${ICONS.doc}<span>${plural(invoices.length, 'facture')}</span><b>${money(invoicedTotal() * 100)}</b><span class="chev">${ICONS.chev}</span></summary>${invoiceList(invoices)}</details>` : ''}
    ${old.length ? `<details class="archive"><summary class="section-title">Anciennes formules · ${old.length}<span class="chev">${ICONS.chev}</span></summary><div class="list">${old.map((s) => `<article class="card enroll old">
      <div class="row" style="justify-content:space-between"><h4>${esc(s.offer?.name)}</h4><span class="tag neutral">${(SUB_ST[s.status] || [, s.status])[1]}</span></div>
      <div class="muted" style="font-size:13px">${fmtDate(s.start_date)}${s.end_date ? ` → ${fmtDate(s.end_date)}` : ''} · ${money(s.price_cents ?? 0)}${s.offer?.kind === 'membership' ? '/mois' : ''}</div>
    </article>`).join('')}</div></details>` : ''}`;
}

// PDF d'une facture : téléchargé avec le jeton, puis ouvert depuis une adresse blob.
async function downloadInvoice(id, number, btn) {
  btn?.classList.add('busy');
  try {
    const res = await api(`/invoices/${id}/pdf`, { raw: true });
    const url = URL.createObjectURL(await res.blob());
    const a = Object.assign(document.createElement('a'), { href: url, download: `${number || `facture-${id}`}.pdf` });
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
  } catch (e) {
    toast(e.message, true);
  } finally {
    btn?.classList.remove('busy');
  }
}

// ---------------------------------------------------------------- sheet (détail cours)
const sheet = $('#sheet');
function closeSheet() { if (sheet.open) sheet.close(); }
sheet.addEventListener('click', (e) => { if (e.target === sheet) closeSheet(); });
const showSheet = (html) => { sheet.innerHTML = html; if (!sheet.open) sheet.showModal(); };

// Clavier mobile : la fiche reste dans la zone visible (visualViewport) au lieu de passer dessous.
const vv = window.visualViewport;
function fitSheet() {
  const root = document.documentElement.style;
  root.setProperty('--vvh', `${vv.height}px`);
  root.setProperty('--vvt', `${vv.offsetTop}px`);
  root.setProperty('--vvb', `${Math.max(0, document.documentElement.clientHeight - vv.height - vv.offsetTop)}px`);
}
if (vv) { fitSheet(); vv.addEventListener('resize', fitSheet); vv.addEventListener('scroll', fitSheet); }

function slotSheet(s) {
  const r = myReservationFor(s.id);
  const coaches = s.coaches || [];
  const c = checkin();
  const qrHint = c.enabled && c.qr && isBooked(r) && !r.checkedIn && new Date(s.end) > new Date()
    ? `<p class="muted" style="font-size:13px;margin-top:12px">${c.geo ? 'Tu peux aussi pointer' : 'Pointe ta présence'} en scannant le QR code à l'entrée de la box avec l'appareil photo de ton téléphone.</p>` : '';
  return `<div class="sheet-body" data-sheet-slot="${s.id}">
    <div class="row" style="justify-content:space-between"><h3>${esc(slotTitle(s))}</h3>${s.cancelled ? '<span class="tag danger">Annulé</span>' : statusTag(r)}</div>
    <div class="muted cap">${fmtDay(s.start)} · ${fmtTime(s.start)} – ${fmtTime(s.end)}</div>
    ${s.cancelled ? `<div class="alert">${esc(s.cancelReason || 'Ce cours a été annulé par la box.')}</div>` : fillBar(s)}
    <dl class="kv">
      ${coaches.length ? `<dt>Coach</dt><dd>${esc(coaches.map((x) => `${x.firstname} ${x.lastname}`.trim()).join(', '))}</dd>` : ''}
      ${s.slotType && slotTitle(s) !== s.slotType.name ? `<dt>Type</dt><dd>${esc(s.slotType.name)}</dd>` : ''}
      ${r?.status === 'WAITING' && r.waitlistPosition ? `<dt>Attente</dt><dd>Position ${r.waitlistPosition}</dd>` : ''}
    </dl>
    ${r ? (r.status === 'WAITING' ? cancelInfo({ ...r, slot: s }) : cancelTimer({ ...r, slot: s })) : s.cancelled ? '' : limitNote(s)}
    ${qrHint}
    ${s.workout ? `<div style="margin-top:14px">${viewWod(toWod(s.workout), { open: true })}</div>` : ''}
    <div class="section-title" style="margin-top:18px">Inscrits · ${s.numberOfReservation ?? 0}/${s.listSize}</div>
    <div id="people">${viewPeople(s)}</div>
    <div class="sheet-actions" id="sheet-actions">${sheetActions(s, r)}</div>
  </div>`;
}

function viewPeople(s) {
  if (!s.detail) return '<span class="muted" style="font-size:14px">Chargement…</span>';
  if (s.attendees == null) return '<span class="muted" style="font-size:14px">Ta formule ne montre pas qui vient.</span>';
  const u = state.user;
  const me = u ? `${cap(u.first_name?.trim())} ${u.last_name?.[0]?.toUpperCase() || ''}.`.trim() : '';
  const mine = isBooked(myReservationFor(s.id));
  const people = s.attendees.map((name) => {
    const [first, ...rest] = name.split(' ');
    return `<span class="person ${mine && name === me ? 'me' : ''}">${avatar({ firstname: first, lastname: rest.join(' ') })}${esc(name)}</span>`;
  }).join('');
  const waiting = s.numberOfWaiting ? `<p class="muted" style="font-size:13px;margin:10px 0 0">${plural(s.numberOfWaiting, 'personne')} en liste d'attente.</p>` : '';
  return `${s.attendees.length ? `<div class="people">${people}</div>` : '<span class="muted" style="font-size:14px">Personne pour l\'instant.</span>'}${waiting}`;
}

async function openSlot(slotId) {
  const s = findSlot(slotId);
  if (!s) return;
  showSheet(slotSheet(s));
  try {
    const detail = toSlotDetail(await api(`/classes/${slotId}`));
    state.details.set(slotId, detail);
    if (sheet.open && sheet.querySelector(`[data-sheet-slot="${slotId}"]`)) {
      const scroll = sheet.scrollTop;
      sheet.innerHTML = slotSheet(detail);
      sheet.scrollTop = scroll;
    }
  } catch (e) {
    const el = $('#people');
    if (el?.isConnected) el.innerHTML = `<span class="muted" style="font-size:14px">${esc(e.message)}</span>`;
  }
}

function sheetActions(s, r) {
  const main = slotAction(s, r).replace('class="btn ', 'class="btn block ');
  return `${main}<button class="btn block ghost" data-action="close" autofocus>Fermer</button>`;
}

function lateCancelWarning(r) {
  if (!r || !isBooked(r)) return '';
  const detail = state.details.get(r.slot.id);
  const deadline = cancelDeadline(r);
  const late = detail ? detail.lateCancellation : deadline != null && deadline <= Date.now();
  if (!late) return deadline ? `<p class="muted" style="font-size:13px">Annulation sans pénalité possible jusqu'à ${fmtTime(deadline)}.</p>` : '';
  return `<p class="tag warn" style="display:inline-block;text-transform:none;font-size:13px;line-height:1.4">Délai d'annulation dépassé : ${lateLabel()}.</p>`;
}

function askCancel(resId, slotId) {
  const r = state.upcoming.find((x) => x.id === resId) || myReservationFor(slotId);
  const s = r?.slot;
  showSheet(`<div class="sheet-body">
    <h3>${r?.status === 'WAITING' ? 'Quitter la liste d\'attente ?' : 'Annuler la réservation ?'}</h3>
    ${s ? `<p class="muted cap">${esc(slotTitle(s))} · ${fmtDay(s.start)} à ${fmtTime(s.start)}</p>` : ''}
    ${lateCancelWarning(r)}
    <div class="sheet-actions">
      <button class="btn block danger ${state.pending.has(slotId) ? 'busy' : ''}" data-action="cancel" data-res="${resId}" data-slot="${slotId}">Oui, annuler</button>
      <button class="btn block ghost" data-action="close" autofocus>Non, garder</button>
    </div>
  </div>`);
}

// ---------------------------------------------------------------- actus et fiche de la box
// Actus en tête de la fiche : épinglées et non lues ouvertes, les autres repliées.
function viewMessages() {
  const list = state.messages;
  if (list == null) return '<div class="skeleton" style="height:80px;margin-bottom:18px"></div>';
  if (!list.length) return '';
  const unread = new Set(unreadMessages().map((m) => m.id));
  const item = (m) => `<li class="${unread.has(m.id) ? 'unread' : ''}">
      <div class="msg-head"><b>${m.pinned ? '📌 ' : ''}${esc(m.title.trim())}</b><small>${esc(fmtDay(m.created_at, { day: 'numeric', month: 'long', year: new Date(m.created_at).getFullYear() === new Date().getFullYear() ? undefined : 'numeric' }))}</small></div>
      <div class="rich">${esc(m.body?.trim())}</div>
      ${m.author || m.class ? `<div class="msg-foot">${m.author ? `<span>${esc(`${m.author.first_name} ${m.author.last_name}`.trim())}</span>` : ''}${m.class ? `<button class="link-btn" data-action="goto-slot" data-slot="${m.class.id}" data-start="${m.class.starts_at}">${esc(m.class.title)} · ${esc(fmtDay(m.class.starts_at, { weekday: 'short', day: 'numeric', month: 'short' }))} ${fmtTime(m.class.starts_at)} ›</button>` : ''}</div>` : ''}
    </li>`;
  const shown = list.filter((m, i) => i < 2 || m.pinned || unread.has(m.id));
  const older = list.filter((m) => !shown.includes(m));
  return `<div class="section-title" style="margin-top:0">Actus${unread.size ? ` <span class="tag danger">${unread.size} nouvelle${unread.size > 1 ? 's' : ''}</span>` : ''}</div>
    <ul class="messages">${shown.map(item).join('')}</ul>
    ${older.length ? `<details class="older-msgs"><summary>Actus plus anciennes · ${older.length}<span class="chev">${ICONS.chev}</span></summary><ul class="messages">${older.map(item).join('')}</ul></details>` : ''}`;
}

function viewBoxInfo(b, msgs) {
  const address = [b.address, [b.zip, b.city].filter(Boolean).join(' ')].filter(Boolean).join(', ');
  const maps = b.latitude != null ? `https://www.google.com/maps/search/?api=1&query=${b.latitude},${b.longitude}` : address ? `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(address)}` : '';
  const insta = b.instagram ? (/^https?:/.test(b.instagram) ? b.instagram : `https://instagram.com/${b.instagram.replace(/^@/, '')}`) : '';
  const site = b.website ? (/^https?:/.test(b.website) ? b.website : `https://${b.website}`) : '';
  const coaches = (b.coaches || []).map(toPerson);
  return `<div class="sheet-body box-info">
    ${msgs}
    <h3 style="margin-top:22px">${esc(b.name)}</h3>
    ${address ? `<div class="muted">${esc(address)}</div>` : ''}
    <div class="contact">
      ${maps ? `<a class="btn ghost sm" href="${esc(maps)}" target="_blank" rel="noopener">${ICONS.pin}Itinéraire</a>` : ''}
      ${b.phone ? `<a class="btn ghost sm" href="tel:${esc(b.phone.replace(/\s/g, ''))}">${ICONS.phone}Appeler</a>` : ''}
      ${b.email ? `<a class="btn ghost sm" href="mailto:${esc(b.email)}">${ICONS.mail}E-mail</a>` : ''}
      ${site ? `<a class="btn ghost sm" href="${esc(site)}" target="_blank" rel="noopener">${ICONS.globe}Site</a>` : ''}
      ${insta ? `<a class="btn ghost sm" href="${esc(insta)}" target="_blank" rel="noopener">Instagram</a>` : ''}
    </div>
    ${coaches.length ? `<div class="section-title" style="margin-top:18px">Coachs · ${coaches.length}</div>
      <div class="coaches">${coaches.map((c) => `<div class="coach">${avatar(c)}<span>${esc(`${c.firstname} ${c.lastname}`.trim())}</span></div>`).join('')}</div>` : ''}
    ${b.description ? `<div class="section-title" style="margin-top:18px">La box</div><div class="rich">${esc(b.description.trim())}</div>` : ''}
    <div class="sheet-actions"><button class="btn block ghost" data-action="close" autofocus>Fermer</button></div>
  </div>`;
}

function openBoxInfo() {
  // Les actus sont affichées avec leur état « non lu », puis marquées comme vues.
  const msgs = viewMessages();
  if (state.messages?.length) store.set('box.msgSeen', state.messages.reduce((a, m) => (m.created_at > a ? m.created_at : a), ''));
  render(); // retire le point rouge du logo
  showSheet(state.box ? viewBoxInfo(state.box, msgs) : `<div class="sheet-body box-info">${msgs}<div class="skeleton" style="height:220px;margin-top:16px"></div></div>`);
}

// ---------------------------------------------------------------- perfs : fiches, ajout, scores, calcul
const findExercise = (id) => state.exercises?.find((e) => e.id === id);

function openExercise(id) {
  const ex = findExercise(id);
  const list = exerciseMap(state.perfs).get(id);
  if (ex && list?.length) showSheet(viewExercise(ex, list, state.pctFav));
}

async function openWorkout(id, opts) {
  const cached = state.workouts.get(id);
  showSheet(cached ? viewWorkout(cached, opts) : '<div class="sheet-body"><div class="skeleton" style="height:60px"></div><div class="skeleton" style="height:200px;margin-top:12px"></div></div>');
  try {
    const w = await api(`/workouts/${id}`);
    state.workouts.set(id, w);
    if (sheet.open && (!cached || sheet.querySelector(`[data-workout="${id}"]`)) && !sheet.querySelector('#score-form:focus-within')) showSheet(viewWorkout(w, opts));
  } catch (e) {
    if (!cached) showSheet(`<div class="sheet-body"><p class="muted">${esc(e.message)}</p><div class="sheet-actions"><button class="btn block ghost" data-action="close">Fermer</button></div></div>`);
  }
}

async function submitScore(form) {
  const id = form.dataset.id;
  const w = state.workouts.get(id);
  if (!w) return;
  const score = readScore(form, w.score_type);
  if (!score) return toast('Indique ton score.', true);
  const f = new FormData(form);
  const body = { ...score, rx: f.get('rx') === '1', note: String(f.get('note') || '').trim() };
  const btn = form.querySelector('[type=submit]');
  btn.classList.add('busy');
  try {
    const perfId = form.dataset.perf;
    const res = perfId
      ? await api(`/performances/${perfId}`, { method: 'PUT', body: { ...body, date: w.my_score?.date || w.date } })
      : await api(`/workouts/${id}/scores`, { method: 'POST', body });
    toast(res?.message || 'Score enregistré ✓');
    state.workouts.delete(id);
    await openWorkout(id);
    reloadPerfs().then(render);
    loadWeek({ silent: true });
  } catch (e) {
    toast(e.message, true);
  } finally {
    btn.classList.remove('busy');
  }
}

// Formulaire d'ajout : recherche libre parmi les mouvements de la box.
let lastResults = new Map();
function openAdd(id) {
  const e = id && findExercise(id);
  state.addSel = e || null;
  renderAdd();
}

function renderAdd() {
  showSheet(viewAdd(state.addSel));
  const input = $('#perf-search');
  if (input) { input.focus(); updateResults(''); } else sheet.querySelector('[autofocus]')?.focus();
}

function updateResults(query) {
  const el = $('#perf-results');
  if (!el) return;
  const nq = norm(query);
  if (!nq) { el.innerHTML = viewResults([], ''); return; }
  const mine = exerciseMap(state.perfs);
  const items = (state.exercises || []).filter((e) => norm(e.name).includes(nq))
    .map((e) => ({ ...e, mine: !!mine.get(e.id)?.length }))
    // Déjà faits d'abord, puis ceux qui commencent par la recherche.
    .sort((a, b) => b.mine - a.mine || (norm(a.name).startsWith(nq) ? 0 : 1) - (norm(b.name).startsWith(nq) ? 0 : 1) || a.name.localeCompare(b.name))
    .slice(0, 10);
  lastResults = new Map(items.map((i) => [i.id, i]));
  el.innerHTML = viewResults(items, nq);
}

async function submitPerf(form) {
  const sel = state.addSel;
  // Entrée dans la recherche : on prend le premier résultat.
  if (!sel) { const first = lastResults.values().next().value; if (first) { state.addSel = first; renderAdd(); } return; }
  const score = readScore(form, sel.score_type);
  if (!score) return toast('Indique une valeur.', true);
  const f = new FormData(form);
  const btn = form.querySelector('[type=submit]');
  btn.classList.add('busy');
  try {
    const res = await api('/performances', { method: 'POST', body: { exercise_id: Number(sel.id), date: f.get('date'), ...score, rx: true, note: String(f.get('note') || '').trim() } });
    toast(res.message || (res.record ? 'Nouveau record ✓' : 'Perf enregistrée ✓'));
    await reloadPerfs();
    render();
    openExercise(sel.id);
  } catch (e) {
    toast(e.message, true);
  } finally {
    btn.classList.remove('busy');
  }
}

async function deletePerf(id) {
  const p = state.perfs?.find((x) => String(x.id) === id);
  if (!p || !confirm('Supprimer ce résultat ?')) return;
  try {
    await api(`/performances/${id}`, { method: 'DELETE' });
    toast('Résultat supprimé');
    await reloadPerfs();
    render();
    if (exerciseMap(state.perfs).get(String(p.exercise_id))?.length) openExercise(String(p.exercise_id)); else closeSheet();
  } catch (e) {
    toast(e.message, true);
  }
}

// Calcul des charges : base modifiable, préréglages, pourcentage libre, favoris retenus dans le navigateur.
function updateCalc() {
  const base = Number($('#calc-base')?.value) || 0;
  const out = $('#calc-out');
  if (out) out.innerHTML = calcGrid(base, state.pctFav);
  const pct = Number($('#calc-pct')?.value);
  const val = $('#calc-custom-val');
  if (val) val.textContent = base > 0 && pct > 0 ? `${roundKg((base * pct) / 100).toLocaleString('fr-FR')} kg` : '—';
}

function toggleFav(pct) {
  if (!(pct > 0)) return;
  state.pctFav.has(pct) ? state.pctFav.delete(pct) : state.pctFav.add(pct);
  store.set('box.pctFav', [...state.pctFav]);
  updateCalc();
}

// ---------------------------------------------------------------- render
function render() {
  const app = $('#app');
  if (!state.token) {
    if (!$('#login-form')) app.innerHTML = viewLogin();
    return;
  }
  const scroll = window.scrollY;
  const statsView = state.stats === undefined ? '<div class="skeleton" style="height:140px;margin-top:16px"></div><div class="skeleton" style="height:220px;margin-top:10px"></div>' : viewStats(state.stats);
  const body = { resas: viewResas, perfs: () => viewPerfs(state), abo: viewAbo, stats: () => statsView }[state.tab]?.() ?? viewPlanning();
  app.innerHTML = `${viewHeader()}<main class="wrap">${body}</main>${viewTabs()}`;
  window.scrollTo(0, scroll);
  // Garde les boutons de la fiche ouverte synchronisés (spinner).
  const acts = $('#sheet-actions');
  if (acts && sheet.open) {
    const s = findSlot(sheet.querySelector('[data-sheet-slot]')?.dataset.sheetSlot);
    if (s) acts.innerHTML = sheetActions(s, myReservationFor(s.id));
  }
}

function setTab(tab) {
  state.tab = tab;
  history.replaceState(null, '', `#${tab}`);
  window.scrollTo(0, 0);
  render();
  if (tab === 'resas' && state.history == null) loadHistory().catch((e) => toast(e.message, true));
  if (tab === 'perfs') loadPerfs();
  if (tab === 'abo' && state.subscriptions == null) loadBilling().catch((e) => toast(e.message, true));
  if (tab === 'stats' && state.stats === undefined) loadStats().catch((e) => { state.stats = null; toast(e.message, true); });
}

// Affiche le jour du cours dans le planning puis ouvre sa fiche.
async function gotoSlot(slotId, start) {
  closeSheet();
  if (state.tab !== 'planning') setTab('planning');
  state.day = startOfDay(start);
  if (startOfWeek(start).getTime() !== state.weekStart.getTime()) {
    state.weekStart = startOfWeek(start);
    await loadWeek();
  } else render();
  openSlot(slotId);
}

// Programme du jour de la prochaine séance : on affiche ce jour et on descend jusqu'au WOD.
async function gotoProgram(d) {
  if (state.tab !== 'planning') setTab('planning');
  state.day = startOfDay(d);
  if (startOfWeek(d).getTime() !== state.weekStart.getTime()) {
    state.weekStart = startOfWeek(d);
    await loadWeek();
  } else render();
  const target = $('.list .wod') || $('.list');
  target?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  if (target?.tagName === 'DETAILS') target.open = true;
}

function goToDay(d) {
  state.day = startOfDay(d);
  const ws = startOfWeek(d);
  if (ws.getTime() !== state.weekStart.getTime()) {
    state.weekStart = ws;
    loadWeek();
  } else render();
}

const changeWeek = (dir) => goToDay(addDays(state.weekStart, 7 * dir));

function refreshAll() {
  if (state.tab === 'perfs' && !perfsLoading) { state.perfs = null; state.workouts.clear(); }
  state.history = null;
  state.subscriptions = null;
  state.stats = undefined;
  state.details.clear();
  Promise.all([loadWeek({ silent: true }), loadNextSlots().catch(() => {}), loadMe().catch(() => {}), loadMessages().catch(() => {})]).then(() => toast('À jour'));
  if (state.tab !== 'planning') setTab(state.tab);
}

// ---------------------------------------------------------------- events
document.addEventListener('click', (e) => {
  const el = e.target.closest('[data-action]');
  if (!el) return;
  const { action, slot, res, id } = el.dataset;
  if (action !== 'open-slot' && action !== 'goto-slot') e.stopPropagation();
  switch (action) {
    case 'tab': return setTab(el.dataset.tab);
    case 'day': return goToDay(new Date(`${el.dataset.day}T00:00`));
    case 'week': return changeWeek(Number(el.dataset.dir));
    case 'today': return goToDay(new Date());
    case 'goto-wod': return gotoProgram(new Date(`${el.dataset.day}T00:00`));
    case 'open-ex': return openExercise(id);
    case 'open-workout': return openWorkout(id);
    case 'edit-score': { const w = state.workouts.get(id); if (w) showSheet(viewWorkout(w, { editing: true })); return; }
    case 'add-perf': return openAdd(id);
    case 'del-perf': return deletePerf(id);
    case 'pick': state.addSel = lastResults.get(id) || null; return renderAdd();
    case 'unpick': state.addSel = null; return renderAdd();
    case 'fav': return toggleFav(Number(el.dataset.pct));
    case 'fav-custom': return toggleFav(Number($('#calc-pct')?.value));
    case 'skip-sugg': {
      state.skipped.add(slot);
      // On ne garde que les cours encore à venir.
      store.set('box.skipped', [...state.skipped].filter((x) => state.nextSlots?.some((s) => s.id === x)));
      return render();
    }
    case 'book': return book(slot);
    case 'ask-cancel': return askCancel(res, slot);
    case 'cancel': return cancel(res, slot);
    case 'confirm': return confirmPresence(slot);
    case 'open-slot': return openSlot(slot);
    case 'goto-slot': return gotoSlot(slot, new Date(el.dataset.start));
    case 'pdf': return downloadInvoice(id, el.dataset.number, el);
    case 'close': return closeSheet();
    case 'box-info': return openBoxInfo();
    case 'refresh': return refreshAll();
    case 'logout': return logout();
    case 'login-mode': return setLoginMode(el.dataset.mode);
    case 'resend-code': return resendCode(el);
  }
});

document.addEventListener('input', (e) => {
  if (e.target.id === 'perf-search') updateResults(e.target.value);
  if (e.target.id === 'calc-base' || e.target.id === 'calc-pct') updateCalc();
});

document.addEventListener('submit', async (e) => {
  if (e.target.id === 'perf-form') { e.preventDefault(); return submitPerf(e.target); }
  if (e.target.id === 'score-form') { e.preventDefault(); return submitScore(e.target); }
  if (e.target.id !== 'login-form') return;
  e.preventDefault();
  const form = e.target;
  const btn = e.submitter || form.querySelector('button[type=submit]');
  const err = $('#login-error');
  const email = form.email.value.trim();
  btn.classList.add('busy'); btn.disabled = true; err.textContent = '';
  try {
    if (login.mode === 'password') await signIn({ email, password: form.password.value });
    else if (!login.sent) { await sendLoginCode(email, btn.value || 'email'); renderLogin(); }
    else await signIn({ email, code: form.code.value.replace(/\D/g, '') });
  } catch (ex) {
    if (err.isConnected) err.textContent = ex.errors?.code?.[0] || ex.errors?.email?.[0] || ex.message;
  } finally {
    btn.classList.remove('busy'); btn.disabled = false;
  }
});

async function resendCode(btn) {
  btn.classList.add('busy');
  try {
    await sendLoginCode(login.email, login.sent?.channel || 'email');
    renderLogin();
    toast('Nouveau code envoyé');
  } catch (ex) {
    const err = $('#login-error');
    if (err) err.textContent = ex.message;
  } finally {
    btn.classList.remove('busy');
  }
}

document.addEventListener('keydown', (e) => {
  if (!state.token || state.tab !== 'planning' || sheet.open || /INPUT|SELECT|TEXTAREA/.test(e.target.tagName)) return;
  if (e.key === 'ArrowRight') goToDay(addDays(state.day, 1));
  if (e.key === 'ArrowLeft') goToDay(addDays(state.day, -1));
});

// Glisser à gauche / à droite sur les jours : semaine suivante / précédente.
let swipe = null;
document.addEventListener('touchstart', (e) => {
  swipe = e.touches.length === 1 && e.target.closest('.days') ? { x: e.touches[0].clientX, y: e.touches[0].clientY } : null;
}, { passive: true });
document.addEventListener('touchend', (e) => {
  if (!swipe) return;
  const dx = e.changedTouches[0].clientX - swipe.x;
  const dy = e.changedTouches[0].clientY - swipe.y;
  swipe = null;
  if (Math.abs(dx) < 50 || Math.abs(dx) < 1.5 * Math.abs(dy)) return;
  const dir = dx < 0 ? 1 : -1;
  changeWeek(dir);
  $('.days')?.animate([{ transform: `translateX(${dir * 40}px)`, opacity: 0.3 }, { transform: 'none', opacity: 1 }], { duration: 200, easing: 'ease-out' });
}, { passive: true });

// Infobulles des graphiques (attribut data-tip).
const tip = document.createElement('div');
tip.id = 'tip';
document.body.append(tip);
document.addEventListener('pointermove', (e) => {
  if (e.pointerType === 'touch') return;
  const el = e.target.closest?.('[data-tip]');
  if (!el) { tip.classList.remove('show'); return; }
  tip.textContent = el.dataset.tip;
  // La fiche est une modale (couche supérieure) : l'infobulle doit y vivre pour rester visible.
  const host = sheet.open ? sheet : document.body;
  if (tip.parentElement !== host) host.append(tip);
  tip.classList.add('show');
  const x = Math.min(window.innerWidth - tip.offsetWidth - 8, Math.max(8, e.clientX - tip.offsetWidth / 2));
  tip.style.transform = `translate(${x}px, ${Math.max(8, e.clientY - tip.offsetHeight - 14)}px)`;
});

// Rafraîchit les places quand on revient sur l'onglet, et toutes les 60 s.
document.addEventListener('visibilitychange', () => { if (!document.hidden && state.token) { loadWeek({ silent: true }); loadNextSlots().catch(() => {}); } });

// Comptes à rebours d'annulation ; à l'échéance, on redessine pour basculer l'état.
setInterval(() => {
  let expired = false;
  document.querySelectorAll('[data-deadline]').forEach((el) => {
    const left = Number(el.dataset.deadline) - Date.now();
    if (left > 0) { el.textContent = fmtCountdown(left); return; }
    el.textContent = el.dataset.over;
    el.removeAttribute('data-deadline');
    expired = true;
  });
  if (expired) render();
}, 1000);
setInterval(() => { if (!document.hidden && state.token && state.tab === 'planning') loadWeek({ silent: true }); }, 60000);

// ---------------------------------------------------------------- boot
// Avant connexion, /box (public) donne le nom, le logo et les couleurs de l'écran de connexion.
async function brandLogin() {
  try {
    applyBrand(await api('/box'));
    const form = $('#login-form');
    if (!state.token && form && ![...form.elements].some((el) => el.value && el.type !== 'submit' && el.type !== 'button')) renderLogin();
  } catch (e) {
    console.warn('box', e);
  }
}

async function boot() {
  if (!state.token) { render(); return brandLogin(); }
  render();
  try {
    await Promise.all([loadBox(), loadMe()]);
    await loadWeek();
    loadNextSlots().catch((e) => console.warn('suggestions', e));
    if (state.tab !== 'planning') setTab(state.tab);
    loadMessages().catch((e) => console.warn('actus', e));
  } catch (e) {
    if (state.token) toast(e.message, true);
  }
}
boot();
