/* Vadvirág Étterem – weboldal */
function vvBoot() {
'use strict';
document.documentElement.classList.add('js');
const $ = id => document.getElementById(id);
// Az esemény célpontja elemként (szöveg csomópontnál a szülője; ablak/dokumentum esetén null)
const tgt = e => { let t = e && e.target; if (t && t.nodeType === 3) t = t.parentNode; return t && t.nodeType === 1 ? t : null; };
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
// a /season.js a fejlécben már elindítja ezeket a kéréseket: az első betöltés azt használja
const early = u => { const p = window.vvPre && vvPre[u]; if (p) { delete vvPre[u]; return p; } return fetch(u, { cache: 'no-store' }); };
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const huf = n => String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ' ');
const norm = s => String(s || '').toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '');
const store = { get(k){ try { return localStorage.getItem(k) } catch(e){ return null } }, set(k,v){ try { localStorage.setItem(k,v) } catch(e){} } };
const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
const HOURS = { open: 11, close: 22 };                 // minden nap 11:00–22:00
const LANGS = ['hu', 'en', 'de'];

let lang = 'hu', M = null, TR = { sections:{}, items:{} }, DR = [], tab = 'food', kind = 'asztal';
/* látogatottság: sütik nélkül, csak névtelen jelzések a saját szerverünknek */
// az Irányítópult előnézete (?elonezet=…): nem számít látogatásnak, nem kér sütit, nem ment semmit
const PREVIEW = /[?&]elonezet=[A-Z0-9]{10,40}(&|$)/.test(location.search);
const track = (t, o = {}) => { if (PREVIEW) return; try {
  const body = JSON.stringify(Object.assign({ t, p: location.pathname, l: lang, s: window.vvSec || '', d: window.vvScroll || 0 }, o));
  if (navigator.sendBeacon) navigator.sendBeacon('/api/t', new Blob([body], { type: 'application/json' }));
  else fetch('/api/t', { method: 'POST', body, keepalive: true, headers: { 'Content-Type': 'application/json' } });
} catch (e) {} };
let errSent = 0;
// csak a saját fájljaink hibáit jelentjük: a Facebook/Instagram és más alkalmazások beépített böngészője saját kódot fűz az oldalba, annak a hibái nem a mieink
const ownErr = e => { try { const u = new URL(e.filename || '', location.href); return u.origin === location.origin && /\/(app|i18n)\.js$/.test(u.pathname); } catch (x) { return false; } };
addEventListener('error', e => { if (ownErr(e) && errSent++ < 5) track('err', { msg: String(e.message || 'hiba'), src: (e.filename || '') + ':' + (e.lineno || 0) }); });
addEventListener('unhandledrejection', e => { const st = String(e.reason && e.reason.stack || ''); if (/\/(app|i18n)\.js/.test(st) && errSent++ < 5) track('err', { msg: 'Promise: ' + String(e.reason && e.reason.message || e.reason || '') }); });
const T = (k, vars) => { let s = (I18N[lang] && I18N[lang][k]) ?? I18N.hu[k] ?? k; if (vars) for (const v in vars) s = s.replaceAll('{' + v + '}', vars[v]); return s; };

/* ---------------------------------------------------------------- nyelv */
function pickLang() {
  const p = location.pathname.replace(/\/+$/, '').slice(1).toLowerCase();
  if (LANGS.includes(p)) return p;
  const q = new URLSearchParams(location.search).get('lang');
  if (LANGS.includes(q)) return q;
  return 'hu'; // alapból mindig magyar; angol/német csak a /en, /de címen vagy a nyelvváltóval
}
// /karacsony és /disco: külön oldalak ugyanabból a lapból (a szerver a <html>-re teszi a pg-xm / pg-dc osztályt)
const XMPAGE = document.documentElement.classList.contains('pg-xm'), DCPAGE = document.documentElement.classList.contains('pg-dc');
const NYPAGE = document.documentElement.classList.contains('pg-ny'); // /szilveszter
const SUBPAGE = NYPAGE ? 'szilveszter' : XMPAGE ? 'karacsony' : DCPAGE ? 'disco' : '';
const subHref = p => '/' + p + (lang === 'hu' ? '' : '?lang=' + lang);
const xmHref = () => subHref(OFF?.holiday?.kind === 'newyear' ? 'szilveszter' : 'karacsony'), dcHref = () => subHref('disco');
const homeHref = () => lang === 'hu' ? '/' : '/' + lang;
function setLang(l, push) {
  lang = LANGS.includes(l) ? l : 'hu';
  document.documentElement.lang = lang;
  document.title = T(NYPAGE ? 'nyPageTitle' : XMPAGE ? 'xmPageTitle' : DCPAGE ? 'dcPageTitle' : 'title');
  // az aloldalon a menü a főoldal részeire visz
  if (SUBPAGE) $$('a[href^="#"], a[data-h]').forEach(a => { const h = a.dataset.h ?? a.getAttribute('href'); a.dataset.h = h; a.href = (lang === 'hu' ? '/' : '/' + lang) + (h === '#' ? '' : h); });
  document.querySelector('meta[name=description]').setAttribute('content', T('desc'));
  $$('[data-t]').forEach(e => { e.textContent = T(e.dataset.t); });
  $$('[data-tp]').forEach(e => { e.placeholder = T(e.dataset.tp); });
  $$('[data-ta]').forEach(e => { if (e.tagName === 'IMG') e.alt = T(e.dataset.ta); else e.setAttribute('aria-label', T(e.dataset.ta)); });
  $$('[data-lang]').forEach(b => b.setAttribute('aria-pressed', String(b.dataset.lang === lang)));
  if (push) { const path = SUBPAGE ? subHref(SUBPAGE) : homeHref(); history.replaceState(null, '', path + (SUBPAGE ? '' : location.hash)); }
  renderStatus(); renderHours(); renderFacts(); setKind(kind);
  if (M) { renderChips(); renderFood(); renderFees(); checkTown(); }
  renderDrinks(); renderAlg(); renderOffers(); renderPz(); renderPre(); renderGw(); renderSeason(); renderAdv();
}
$$('[data-lang]').forEach(b => b.addEventListener('click', () => { setLang(b.dataset.lang, true); closeDrawer(); track('ev', { n: 'lang', v: b.dataset.lang }); }));

/* ---------------------------------------------------------------- fejléc, menü */
const top = $('top');
const onScroll = () => top.classList.toggle('scrolled', scrollY > 40);
addEventListener('scroll', onScroll, { passive: true }); onScroll();

const burger = $('burger'), drawer = $('drawer');
function closeDrawer() { drawer.hidden = true; top.classList.remove('menu-open'); burger.setAttribute('aria-expanded', 'false'); document.body.style.overflow = ''; }
burger.addEventListener('click', () => {
  const open = drawer.hidden; drawer.hidden = !open; top.classList.toggle('menu-open', open); burger.setAttribute('aria-expanded', String(open));
  document.body.style.overflow = open ? 'hidden' : '';
});
$$('#drawer a').forEach(a => a.addEventListener('click', closeDrawer));
addEventListener('keydown', e => { if (e.key === 'Escape' && !drawer.hidden) closeDrawer(); });

// melyik szakasznál járunk – kiemelés a menüben
const navLinks = $$('.nav a');
const spy = new IntersectionObserver(es => es.forEach(en => {
  if (en.isIntersecting) navLinks.forEach(a => a.classList.toggle('on', a.getAttribute('href') === '#' + en.target.id));
}), { rootMargin: '-45% 0px -50% 0px' });
['ajanlat', 'etlap', 'rendezvenyek', 'kiszallitas', 'galeria', 'kapcsolat'].forEach(id => spy.observe($(id)));

/* ---------------------------------------------------------------- nyitvatartás */
const BUD = new Intl.DateTimeFormat('en-GB', { timeZone: 'Europe/Budapest', weekday: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
function budapestNow() {
  const p = Object.fromEntries(BUD.formatToParts(new Date()).map(x => [x.type, x.value]));
  const wd = ['Mon','Tue','Wed','Thu','Fri','Sat','Sun'].indexOf(p.weekday);
  return { wd, min: (+p.hour) * 60 + (+p.minute) };
}
const hh = h => String(h).padStart(2, '0') + ':00';
// buli (Disco, bál): a szerver mondja meg, hány perc múlva kezdődik és meddig tart ('soon' = ma este lesz)
const partyState = () => { const p = OFF && OFF.party; if (!p) return ''; const m = (Date.now() - OFF._t) / 6e4; return m < p.starts_in ? 'soon' : m < p.ends_in ? 'on' : ''; };
function tillTxt(t) {
  const [h, m] = t.split(':').map(Number), mm = m ? ':' + String(m).padStart(2, '0') : '';
  if (lang === 'hu') return !h && !m ? 'éjfélig' : h > 0 && h < 6 ? `hajnali ${h}${mm}-ig` : t + '-ig';
  if (lang === 'de') return !h && !m ? 'Mitternacht' : `${h}${mm} Uhr${h < 6 ? ' früh' : ''}`;
  return !h && !m ? 'midnight' : `${h % 12 || 12}${mm} ${h < 12 ? 'am' : 'pm'}`;
}
// amíg tart a buli, a rendelésgombok helyén a buli infója van
function partyButtons(on) {
  $$('a.btn-red[href="/rendeles"],a.btn-red[data-buli]').forEach(a => {
    if (a.id === 'wheelOrder') return;
    if (a.classList.contains('btn-order')) { a.hidden = on; return; }
    if (on === !!a.dataset.buli) { if (on) a.href = OFF.party.kind === 'event' ? '#esemenyek' : dcHref(); return; }
    if (on) a.dataset.buli = '1'; else delete a.dataset.buli;
    a.dataset.t = on ? 'partyCta' : 'orderOnline'; a.textContent = T(a.dataset.t);
    a.href = !on ? '/rendeles' : OFF.party.kind === 'event' ? '#esemenyek' : dcHref();
  });
}
function renderStatus() {
  const el = $('status'), tx = $('statusText'); if (!el) return;
  const { min } = budapestNow(), o = HOURS.open * 60, c = HOURS.close * 60;
  const ps = partyState();
  el.classList.remove('open', 'closed'); el.classList.toggle('party', ps === 'on'); partyButtons(ps === 'on');
  if (ps === 'on') {
    tx.innerHTML = `<b>${esc(T('partyOn', { t: tillTxt(OFF.party.to) }))}</b><small>${esc(T('partyNote'))}</small>`;
    if ($('hoursToday')) $('hoursToday').textContent = T('partyOn', { t: tillTxt(OFF.party.to) }) + ' ' + T('partyNote');
    return;
  }
  if (M && M.closed_today) { el.classList.add('closed'); tx.textContent = T('closedEarly', { t: hh(HOURS.open) }); }
  else if (min >= o && min < c) { el.classList.add('open'); tx.textContent = c - min <= 45 ? T('closingSoon', { t: hh(HOURS.close) }) : T('openNow', { t: hh(HOURS.close) }); }
  else { el.classList.add('closed'); tx.textContent = min < o ? T('closedNow', { t: hh(HOURS.open) }) : T('closedTomorrow', { t: hh(HOURS.open) }); }
  if (ps === 'soon') tx.textContent = el.classList.contains('open') ? T('partySoon') : tx.textContent + ' · ' + T('partyTonight');
  if (M && M.open === false && el.classList.contains('open')) tx.textContent += ' · ' + T('orderPaused');
  if ($('hoursToday')) $('hoursToday').textContent = tx.textContent;
}
function renderHours() {
  const { wd } = budapestNow();
  $('hoursList').innerHTML = T('days').map((d, i) => `<li class="${i === wd ? 'today' : ''}"><span data-today="${esc(T('today'))}">${esc(d)}</span><span>${hh(HOURS.open)}–${hh(HOURS.close)}</span></li>`).join('');
}
setInterval(renderStatus, 60000);
// a nyitva/zárva állapotot (szünetel, korábban zártunk) 3 percenként frissítjük, ha az oldal nyitva marad
setInterval(async () => { if (document.hidden || !M) return; try { const m = await (await fetch('/api/menu', { cache: 'no-store' })).json(); if (m && m.sections) { const ch = m.closed_today !== M.closed_today || m.open !== M.open; M.open = m.open; M.closed_today = m.closed_today; if (ch) { renderStatus(); renderWeekly(); renderHeroNap(); renderFood(); } } } catch (e) {} }, 180000);

/* ---------------------------------------------------------------- étlap */
const trSec = s => (lang !== 'hu' && TR.sections[s.id] && TR.sections[s.id][lang]) || s.name;
const trSecShort = s => (lang !== 'hu' && TR.sections[s.id] && TR.sections[s.id][lang]) || s.short || s.name;
const trVar = l => (lang !== 'hu' && TR.variants && TR.variants[l] && TR.variants[l][lang]) || l;
const trItem = it => { const t = lang !== 'hu' && TR.items[it.id] && TR.items[it.id][lang]; return { name: (t && t[0]) || it.name, desc: (t && t[0]) ? (t[1] || '') : (it.desc || '') }; };
const variants = it => it.variants && it.variants.length ? it.variants : [{ label: '', price: it.price }];
const orderHref = (id, v) => '/rendeles?add=' + encodeURIComponent(id) + (v ? '&v=' + encodeURIComponent(v) : '');
const plus = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>';

/* ---------------------------------------------------------------- ajánlatok
   A szerver (/api/ajanlat) csak azt küldi, ami ma érvényes: a hétvégi ajánlat hétfőtől
   magától eltűnik, a heti menü a saját hetén (és az előtte lévő hétvégén) látszik. */
let offersSettled = false, OFF = null, wkDay = null, wkCourses = 2, wkSoup = 0, wkMain = 0, wkSwap = 0;
const L10 = o => (o && (o[lang] || o.hu)) || '';
const LOC = () => (lang === 'hu' ? 'hu-HU' : lang === 'de' ? 'de-DE' : 'en-GB');
const isoDay = iso => new Date(iso + 'T12:00:00');
const cap = s => s.charAt(0).toUpperCase() + s.slice(1);
const fmtDay = (iso, opts, loc) => cap(isoDay(iso).toLocaleDateString(loc || LOC(), opts));
const quickHref = text => '/rendeles?leiras=' + encodeURIComponent(text);
async function loadOffers() {
  try { const r = await early('/api/ajanlat'); if (!r.ok) throw 0; OFF = await r.json(); OFF._t = Date.now(); } catch (e) { OFF = {}; }
  renderOffers();
}
let wkeMain = 0; // hétvégi ajánlat: melyik főételt választotta (ha több van)
function renderOffers() {
  if (!OFF) return;
  renderStatus(); renderEvents(); renderHoliday(); renderDisco(); renderTease(); renderHeroNap();
  const w = OFF.weekend, el = $('offWeekend');
  if (w) {
    const tag = w.days_left <= 0 ? T('wkendToday') : w.days_left === 1 ? T('wkendTomorrow') : T('wkendSunday');
    const dz = w.dessert, mains = w.courses.filter(c => c.kind !== 'soup'), soups = w.courses.filter(c => c.kind === 'soup');
    if (wkeMain >= mains.length) wkeMain = 0;
    const pick = [...soups, mains[wkeMain]].filter(Boolean);
    const letter = i => String.fromCharCode(65 + i);
    const base = 'Hétvégi ajánlat: ' + pick.map(c => c.name.hu + (c.desc && c.desc.hu ? ', ' + c.desc.hu : '')).join(' + ') + ' (' + huf(w.price) + ' Ft)';
    const course = (k, c, extra) => `<div class="course${k === 'cDessert' ? ' dessert' : ''}"><span class="k">${esc(T(k))}</span><span class="n">${esc(L10(c.name))}</span>${L10(c.desc) ? `<span class="d">${esc(L10(c.desc))}</span>` : ''}${extra || ''}</div>`;
    const mainsHTML = mains.length > 1
      ? `<div class="course choose"><span class="k">${esc(T('cMain'))}<small>${esc(T('wkendPick'))}</small></span><div class="picks" role="radiogroup">${mains.map((c, i) => `<button type="button" role="radio" aria-checked="${i === wkeMain}" class="pick${i === wkeMain ? ' on' : ''}" data-wkemain="${i}"><i>${letter(i)}</i><span><span class="n">${esc(L10(c.name))}</span>${L10(c.desc) ? `<span class="d">${esc(L10(c.desc))}</span>` : ''}</span></button>`).join('')}</div></div>`
      : mains.map(c => course('cMain', c)).join('');
    const lbl = mains.length > 1 ? ' (' + letter(wkeMain) + ')' : '';
    el.innerHTML = `<span class="off-tag hot">${esc(tag)}</span><h3>${esc(L10(w.title))}</h3>` +
      soups.map(c => course('cSoup', c)).join('') + mainsHTML +
      `<div class="off-price"><span>${esc(T('wkendBoth'))}</span><b>${huf(w.price)} Ft</b></div>` +
      (dz ? course('cDessert', dz, `<span class="p">${huf(dz.price)} Ft</span>`) : '') +
      `<div class="off-btns"><a class="btn btn-red btn-lg" href="${esc(quickHref(base))}">${esc(T('wkendOrder', { p: huf(w.price) }) + lbl)}</a>` +
      (dz ? `<a class="btn btn-ghost btn-lg" href="${esc(quickHref(base + '\n+ desszert: ' + dz.name.hu + ' (' + huf(dz.price) + ' Ft)'))}">${esc(T('wkendOrderDessert', { p: huf(w.price + dz.price) }) + lbl)}</a>` : '') + '</div>';
  }
  el.hidden = !w;
  renderWeekly(); syncOffers();
}
$('offWeekend').addEventListener('click', e => { const b = e.target.closest('[data-wkemain]'); if (!b) return; wkeMain = +b.dataset.wkemain; renderOffers(); const n = $('offWeekend').querySelector(`[data-wkemain="${wkeMain}"]`); if (n) n.focus(); });

// ---- Nyereményjáték a weboldalas rendelők között (a rendeléskezelő nyeremenyjatek.json-ja alapján).
// A szabályt a rendeléskezelő ellenőrzi; itt csak bemutatjuk. A játék után a sorsolás napjáig a „lezárult” szöveg látszik.
let GW = null;
async function loadGw() {
  try { const r = await early('/api/public/giveaway'); if (!r.ok) throw 0; const d = await r.json(); GW = d.active ? d : null; } catch (e) { GW = null; }
  renderGw();
}
function renderGw() {
  const el = $('nyeremeny'), hc = $('heroGw');
  el.hidden = hc.hidden = !GW;
  if (!GW) return syncOffers();
  const end = isoDay(GW.until.slice(0, 10)), draw = isoDay(GW.draw.slice(0, 10));
  const dayFmt = d => lang === 'hu' ? d.toLocaleDateString('hu-HU', { weekday: 'long' }) + ' (' + d.toLocaleDateString('hu-HU', { month: 'long', day: 'numeric' }) + ')' : d.toLocaleDateString(LOC(), { weekday: 'long', day: 'numeric', month: 'long' });
  const p = { n: GW.winners, min: huf(GW.min), date: dayFmt(end), time: GW.until.slice(11, 16) || '23:59', draw: dayFmt(draw), dtime: GW.draw.slice(11, 16) || '21:00' };
  el.innerHTML = `<div class="gw-pic"><img src="/img/pizzakoszoru.webp" alt="${esc(T('gwAlt'))}" width="564" height="564" loading="lazy"></div>
    <div class="gw-body"><span class="off-tag">${esc(T('gwTag'))}</span><h3>${esc(T('gwTitle', p))}</h3>
    <p>${esc(T(GW.running ? 'gwText' : 'gwEnded', p))}</p>
    ${GW.running ? `<div class="gw-act"><a class="btn btn-red btn-lg" href="/rendeles">${esc(T('gwBtn'))}</a><small>${esc(T('gwNote', p))}</small></div>` : ''}</div>`;
  hc.hidden = !GW.running;
  hc.innerHTML = `<span class="gi"><img src="/img/pizzakoszoru-xs.webp" alt="" width="44" height="44"></span><span><b>${esc(T('gwTitle', p))}</b><small>${esc(T('gwHero', p))}</small></span><span class="go">›</span>`;
  syncOffers();
}

// ---- Közelgő rendezvények (pl. Erzsébet–Katalin napi bál). A szerver a "show_from" naptól a rendezvény
// napjáig küldi őket (/api/ajanlat → events), utána maguktól eltűnnek. A Rendezvények rész tetején
// látszanak, és a nyitóképen is van rájuk egy link (#esemenyek, Facebookra: vadviragetterem.com/#bal).
const EV_ICON = {
  dinner: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="5.2"/><path d="M3 3v6a2 2 0 0 0 2 2v10M5 3v5M7 3v6a2 2 0 0 1-2 2M21 21V3c-1.6.9-2.5 3-2.5 6.5H21"/></svg>',
  music: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 18V5l11-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="17" cy="16" r="3"/></svg>',
  place: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 21s-7-6.2-7-11.5A7 7 0 0 1 19 9.5C19 14.8 12 21 12 21Z"/><circle cx="12" cy="9.5" r="2.5"/></svg>',
  clock: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/></svg>',
  gift: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="9" width="17" height="11.5" rx="1.5"/><path d="M2.5 9h19M12 9v11.5M12 9C10 5 6.5 4.5 6.5 7c0 1.6 2.5 2 5.5 2M12 9c2-4 5.5-4.5 5.5-2 0 1.6-2.5 2-5.5 2"/></svg>',
  clown: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="6" cy="8" r="2.6"/><circle cx="12" cy="4.6" r="2.6"/><circle cx="18" cy="8" r="2.6"/><path d="M4 21c0-4.4 3.6-8 8-8s8 3.6 8 8"/><circle cx="12" cy="16.5" r="1.6"/></svg>',
  disco: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2v3"/><circle cx="12" cy="11.5" r="6.5"/><path d="M5.5 11.5h13M12 5c-2 2-2 11 0 13M12 5c2 2 2 11 0 13M6.6 8h10.8M6.6 15h10.8"/><path d="M3 21l2-2M21 21l-2-2"/></svg>'
};
// rendezvényenként felülírható szövegek („Jelentkezem”, a nyitókép alsó sora, az üzenet), {date}/{title} helyettesítéssel
const evTxt = (o, key, vars) => { const s = L10(o); return s ? s.replace(/\{(\w+)\}/g, (m, k) => vars[k] ?? m) : T(key, vars); };
const evDay = (iso, o) => isoDay(iso).toLocaleDateString(LOC(), o);
const evWhen = e => evDay(e.date, { month: 'long', day: 'numeric', weekday: 'long' });
// Katalin-kerék: népi rozetta a táncoló pár mögött (arany vonalrajz)
const EV_WHEEL = (() => { let p = ''; for (let i = 0; i < 16; i++) p += `<path transform="rotate(${i * 22.5})" d="M0 -40 C14 -52 14 -78 0 -92 C-14 -78 -14 -52 0 -40Z"/>`;
  for (let i = 0; i < 8; i++) p += `<path transform="rotate(${i * 45 + 11.25})" d="M0 -104 L0 -114"/>`;
  return `<svg class="ev-wheel" viewBox="-130 -130 260 260" aria-hidden="true"><circle r="124"/><circle r="118" stroke-dasharray="2 7"/><circle r="98"/>${p}<circle r="34"/><circle r="14"/></svg>`; })();
let evShown = false;
// Ünnepi (karácsonyi) ajánlat: csak tájékoztat, online nem rendelhető – telefonon vagy személyesen.
const XM_STAR = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 1.5l3.1 7 7.6.7-5.8 5 1.8 7.4L12 17.7l-6.7 3.9 1.8-7.4-5.8-5 7.6-.7z"/></svg>';
const XM_PHONE = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6.6 3h3l1.5 4.5-2 1.4a12 12 0 0 0 6 6l1.4-2 4.5 1.5v3a2 2 0 0 1-2.2 2A17 17 0 0 1 4.4 5.2 2 2 0 0 1 6.6 3Z"/></svg>';
// szilveszter: a tányér egy óra, a villa és a kés öt perccel éjfél előtt áll meg; koppintásra éjfélt üt
const NY_CLOCK = '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9.2"/><path d="M12 12V6.2M12 12 9.1 7"/></svg>';
const nyPlate = () => `<button type="button" class="ny-pl" aria-label="${esc(T('nyWish'))}"><img src="/img/szilveszter-tanyer.webp" alt="" width="640" height="640" decoding="async"><svg viewBox="-268 -268 536 536" aria-hidden="true"><defs><linearGradient id="nyG" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fbe7ae"/><stop offset=".45" stop-color="#d2a044"/><stop offset=".6" stop-color="#f7dd9c"/><stop offset="1" stop-color="#b98432"/></linearGradient></defs>
  <g class="ny-h"><path d="M-5 30C-7 8-4-40-4-78-4-92-18-98-18-118L-19-168C-19-172-14-172-14-168L-12.5-128C-12.5-124-8.6-124-8.6-128L-8-169C-8-173-3-173-3-169L-2.4-128C-2.4-124 2.4-124 2.4-128L3-169C3-173 8-173 8-169L8.6-128C8.6-124 12.5-124 12.5-128L14-168C14-172 19-172 19-168L18-118C18-98 4-92 4-78 4-40 7 8 5 30 4 38-4 38-5 30Z" transform="scale(.76)"/></g><g class="ny-m"><path d="M-6 34C-8 10-6-36-6-62L-7-70C-9-120-6-176 6-204 13-206 13-170 11-120L8-70 6-62C6-36 8 10 6 34 4 42-4 42-6 34Z" transform="scale(.74)"/></g><circle r="11"/></svg></button>`;
function xmPlatter(p, small) {
  const open = p.p1 || matchMedia('(min-width:760px)').matches ? ' open' : '';
  return `<details class="xm-pl${small ? ' sm' : ''}"${open}><summary><span class="xm-nm">${esc(L10(p.name))}</span>
    <span class="xm-pp">${p.p1 ? `<span><small>${esc(L10(p.serves))}</small><b>${huf(p.p1)} Ft</b></span>` : `<span><small>${esc(T('xmFor2'))}</small><b>${huf(p.p2)} Ft</b></span><span><small>${esc(T('xmFor4'))}</small><b>${huf(p.p4)} Ft</b></span>`}</span>
    <span class="xm-more">${esc(T('xmItems'))}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg></span></summary>
    <ul>${p.items.map(i => `<li>${esc(L10(i))}</li>`).join('')}</ul>${p.sides ? `<div class="xm-side"><b>${esc(L10(p.side_label))}</b><ul>${p.sides.map(i => `<li>${esc(L10(i))}</li>`).join('')}</ul>${p.extra ? `<p><b>${esc(T('nyExtra'))}:</b> ${esc(L10(p.extra))}</p>` : ''}</div>` : `<p class="xm-side"><b>${esc(L10(p.side_label))}:</b> ${esc(L10(p.side))}</p>`}</details>`;
}
function renderHoliday() {
  const h = OFF && OFF.holiday, el = $('karacsony'), hp = $('heroXm');
  // a főoldalon csak a gomb látszik, a tálak a /karacsony oldalon vannak
  el.hidden = !h || !XMPAGE; hp.hidden = !h || XMPAGE;
  if (!h) { if (XMPAGE && OFF) location.replace(homeHref()); return; }
  const ny = h.kind === 'newyear';
  if (XMPAGE && ny !== NYPAGE) return location.replace(xmHref());
  hp.href = xmHref(); hp.classList.toggle('ny', ny); el.classList.toggle('ny', ny);
  if (!XMPAGE && location.hash === '#karacsony') return location.replace(xmHref());
  // a karácsonyi tálakat időben kell megrendelni: a nyitó részen egy héttel a nap előtt számít
  if (h.until) { const d = isoDay(h.until); d.setDate(d.getDate() - 8); hp.dataset.when = d.toISOString().slice(0, 10); }
  hp.innerHTML = `<span class="gi">${ny ? NY_CLOCK : XM_STAR}</span><span><b>${esc(L10(h.title))}</b><small>${esc(ny ? L10(h.when) + ' · ' + T('nyPhone') : T('xmHeroSub'))}</small></span><span class="go">›</span>`;
  const call = `<div class="xm-cta"><a class="btn btn-gold btn-lg" href="tel:+36203395099" aria-label="${esc(T('xmCall'))}: 06 20 339 5099">${XM_PHONE}<span><span class="xm-cl">${esc(T('xmCall'))}: </span>06 20 339 5099</span></a><small>${esc(ny ? L10(h.order_note) : T('xmOnlyHere'))}</small></div>`;
  const sp = h.special;
  const from = Math.min(...h.platters.map(p => p.p1 || p.p2));
  el.innerHTML = `${ny ? nyPlate() : '<img class="xm-ag" src="/img/karacsony-ag.webp" alt="" width="360" height="552" loading="lazy" decoding="async">'}
    <div class="xm-head"><span class="off-tag">${esc(L10(h.tag) || T('xmTag'))}</span>
      <h3>${esc(L10(h.title))}</h3><p class="xm-when">${XM_STAR}<span>${esc(L10(h.when))}</span>${XM_STAR}</p>
      <p class="xm-sum">${esc(L10(h.sum) || T('xmSum', { n: h.platters.length, p: huf(from) }))}</p>
      ${call}
      <button type="button" class="xm-tog" aria-expanded="${xmOpen}" aria-controls="xmBody"><span>${esc(T(xmOpen ? 'xmLess' : 'xmMore'))}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg></button></div>
    <div class="xm-body${xmOpen ? ' open' : ''}" id="xmBody"><div class="xm-in"${xmOpen ? '' : ' inert'}>
    <div class="xm-grid">${h.platters.map(p => xmPlatter(p)).join('')}</div>
    ${sp ? `<div class="xm-sp"><div><span class="xm-k">${esc(L10(sp.tag))}</span><b>${esc(L10(sp.name))}</b><p>${esc(L10(sp.desc))}</p></div><strong>${huf(sp.price)} Ft<small>${esc(L10(sp.unit))}</small></strong></div>` : ''}
    ${(h.classics || []).length ? `<h4 class="xm-h4">${esc(L10(h.classics_title))}</h4><div class="xm-grid">${h.classics.map(p => xmPlatter(p, true)).join('')}</div>` : ''}
    ${(h.preorder || []).length ? `<div class="xm-pre"><h4>${esc(L10(h.preorder_title))}</h4><ul>${h.preorder.map(x => `<li><span>${esc(L10(x.name))}${L10(x.unit) ? ` <small>(${esc(L10(x.unit))})</small>` : ''}</span><i></i><b>${huf(x.price)} Ft</b></li>`).join('')}</ul></div>` : ''}
    ${ny ? '' : `<div class="xm-foot">${call}</div>`}</div></div>`;
  if (XMPAGE) xmToggle(true);
}
// „Bővebben”: a tálak és árak lenyitható részben vannak, hogy az ajánlat ne foglaljon sok helyet
let xmOpen = false;
function xmToggle(open) {
  xmOpen = open; const el = $('karacsony'), body = $('xmBody'), btn = el.querySelector('.xm-tog'); if (!body) return;
  body.classList.toggle('open', open); body.firstElementChild.inert = !open;
  btn.setAttribute('aria-expanded', String(open)); btn.firstElementChild.textContent = T(open ? 'xmLess' : 'xmMore');
}
$('heroXm').addEventListener('click', () => track('ev', { n: 'xmas_hero' }));
$('karacsony').addEventListener('click', e => {
  const t = tgt(e); if (!t) return;
  if (t.closest('a[href^="tel:"]')) track('ev', { n: 'xmas_call' });
  const pl = t.closest('.ny-pl');
  if (pl) { const r = pl.getBoundingClientRect(); pl.classList.add('mid'); if (!reduced) setTimeout(() => miniBurst(r.left + r.width / 2, r.top + r.height / 2, 46), 220); toast(T('nyWish')); clearTimeout(pl._h); pl._h = setTimeout(() => pl.classList.remove('mid'), 3200); }
  if (t.closest('.xm-tog')) { const o = !xmOpen; xmToggle(o); if (o) track('ev', { n: 'xmas_more' }); else $('karacsony').scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'nearest' }); }
});
addEventListener('hashchange', () => {
  if (!SUBPAGE && location.hash === '#karacsony' && OFF && OFF.holiday) location.assign(xmHref());
  if (!SUBPAGE && location.hash === '#disco' && OFF && OFF.disco) location.assign(dcHref());
});
// ---- Vadvirág Disco: a két decemberi buli plakáttal, a reklámvideóval és asztalfoglalással.
// A szerver a "show_from" naptól szilveszterig küldi, és minden bulit a napja után kivesz.
function renderDisco() {
  const d = OFF && OFF.disco, el = $('disco'), hp = $('heroDc');
  el.hidden = !d || !DCPAGE; hp.hidden = !d || DCPAGE;
  if (!d) { if (DCPAGE && OFF) location.replace(homeHref()); return; }
  hp.href = dcHref();
  if (!DCPAGE && location.hash === '#disco') return location.replace(dcHref());
  const ps = d.parties || [];
  hp.dataset.when = (ps[0] && ps[0].date) || '';
  hp.innerHTML = `<span class="gi"><img src="/img/disco/pipacs-xs.webp" alt="" width="44" height="44"></span><span><b>${esc(L10(d.title))}</b><small>${esc(ps.map(p => `${evDay(p.date, { month: 'short', day: 'numeric' })} ${p.star}`).join(' · '))}</small></span><span class="go">›</span>`;
  const leftOf = p => p.days_left <= 0 ? T('evToday') : p.days_left === 1 ? T('evTomorrow') : T('evDays', { n: p.days_left });
  const card = (p, i) => {
    const left = leftOf(p);
    return `<article class="dc-card" style="--i:${i}">
      <a class="dc-post" href="${esc(p.poster_full)}" target="_blank" rel="noopener" aria-label="${esc(T('dcPoster'))}: ${esc(p.star)}"><img src="${esc(p.poster)}" alt="${esc(p.star)} – ${esc(L10(p.title))}" width="720" height="900" loading="lazy" decoding="async"><span class="dc-zoom">${esc(T('dcPoster'))}</span></a>
      <div class="dc-meta"><p class="dc-k">${esc(T('dcStar', { n: p.n }))}<span>${esc(left)}</span></p>
        <h3>${esc(p.star)}</h3><p class="dc-t">${esc(L10(p.title))}</p><p class="dc-d">${esc(cap(evWhen(p)))}</p>
        <div class="dc-cta">${/^https:\/\/(www\.)?facebook\.com\//.test(p.event || '') ? `<a class="btn btn-light dc-fb" href="${esc(p.event)}" target="_blank" rel="noopener"><span>${esc(T('dcInfo'))}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/></svg></a>` : `<a class="btn btn-light" href="tel:+36203395099"><span>${esc(T('dcInfo'))}<span class="dc-num">: 06 20 339 5099</span></span></a>`}</div></div></article>`;
  };
  el.innerHTML = `<div class="dc">
    <div class="dc-head"><img class="dc-logo" src="/img/disco/logo.webp" alt="${esc(L10(d.title))}" width="760" height="345" loading="lazy" decoding="async"><p class="dc-tag">${esc(L10(d.tagline))}</p></div>
    <div class="dc-grid${ps.length === 1 ? ' one' : ''}">${ps.map((p, i) => card(p, i)).join('')}
      ${d.video ? `<figure class="dc-vid"><video controls playsinline preload="none" data-poster="${esc(d.video_poster || '')}" src="${esc(d.video)}"></video><figcaption>${esc(T('dcVideo'))}</figcaption></figure>` : ''}</div></div>`;
  requestAnimationFrame(() => { if (!el.classList.contains('in')) seenIO ? seenIO.observe(el) : el.classList.add('in'); });
  // a videó előnézeti képe csak akkor töltődik le, ha a látogató a közelébe görget
  const v = el.querySelector('video[data-poster]');
  if (v && 'IntersectionObserver' in window) { const io = new IntersectionObserver(([e]) => { if (e.isIntersecting) { v.poster = v.dataset.poster; io.disconnect(); } }, { rootMargin: '600px 0px' }); io.observe(v); }
  else if (v) v.poster = v.dataset.poster;
}
$('disco').addEventListener('click', ev => {
  if (tgt(ev)?.closest('video')) track('ev', { n: 'disco_video' });
  if (tgt(ev)?.closest('.dc-post')) track('ev', { n: 'disco_poster' });
  if (tgt(ev)?.closest('.dc-fb')) track('ev', { n: 'disco_fb' });
});
$('heroDc').addEventListener('click', () => track('ev', { n: 'disco_hero' }));
// ---- „Közelgő” ablak az Ajánlatok tetején: a bulik és a rendezvények dátum szerint, koppintásra a részletek.
function renderTease() {
  const tz = $('dcTease'), d = OFF && OFF.disco;
  const dc = ((d && d.parties) || []).map(p => ({ date: p.date, left: p.days_left, img: p.poster, name: p.star, sub: L10(p.title), href: dcHref() }));
  const ev = ((OFF && OFF.events) || []).map(e => ({ date: e.date, left: e.days_left, img: e.art || e.icon, name: L10(e.title), sub: e.time ? evWhen(e) : '', href: '#esemenyek', ev: 1 }));
  const list = [...dc, ...ev].sort((a, b) => a.date.localeCompare(b.date)).slice(0, 4);
  tz.hidden = !list.length || !!SUBPAGE; if (tz.hidden) return;
  const left = n => n <= 0 ? T('evToday') : n === 1 ? T('evTomorrow') : T('evDays', { n });
  tz.innerHTML = `<div class="dctz-head">${dc.length ? `<img class="dctz-logo" src="/img/disco/logo.webp" alt="${esc(L10(d.title))}" width="760" height="345" decoding="async">` : ''}<span class="dctz-k">${esc(T(ev.length ? 'dcTzAll' : 'dcTzTag'))}</span></div>
    <div class="dctz-list">${list.map((p, i) => `<a class="dctz-p${p.ev ? ' ev' : ''}" href="${esc(p.href)}" style="--i:${i}">${p.img ? `<img class="dctz-post" src="${esc(p.img)}" alt="" width="720" height="900" loading="lazy" decoding="async">` : ''}<span class="dctz-tx"><span class="dctz-d">${esc(cap(evDay(p.date, { month: 'short', day: 'numeric', weekday: 'long' })))}<em>${esc(left(p.left))}</em></span><b>${esc(p.name)}</b>${p.sub ? `<small>${esc(p.sub)}</small>` : ''}</span></a>`).join('')}</div>
    ${dc.length ? `<a class="dctz-go" href="${esc(dcHref())}">${esc(T('dcTzGo'))}<i aria-hidden="true">›</i></a>` : ''}`;
  requestAnimationFrame(() => { if (!tz.classList.contains('in')) seenIO ? seenIO.observe(tz) : tz.classList.add('in'); });
}
$('dcTease').addEventListener('click', e => { if (tgt(e)?.closest('a')) track('ev', { n: 'disco_tease' }); });
// ---- Adventi naptár: naponta egy ajtó. Az ajándék a telefonszámhoz tartozik: online rendelésnél
// magától bekerül, az étteremben a kódot (QR) kell megmutatni. A jövőbeli ajtók tartalmát a szerver se küldi el.
const ADV = { d: null, me: null, st: null, sel: '', form: false, busy: false, err: '', msg: '', anim: '', fx: '', fxDay: '', kod: '', pv: null };
if (PREVIEW) { const q = new URLSearchParams(location.search); ADV.pv = { t: q.get('elonezet'), nap: q.get('nap') || '' }; }
const advQ = () => ADV.pv ? `?elonezet=${encodeURIComponent(ADV.pv.t)}&nap=${encodeURIComponent(ADV.pv.nap)}` : '';
let advDevMem = '';
const advMe = () => { if (ADV.pv) return ADV.pvMe || null; try { const m = JSON.parse(store.get('vvAdvMe') || 'null'); return m && m.phone ? m : null; } catch (e) { return null; } };
const advDev = () => {
  let d = store.get('vvAdvDev') || advDevMem;
  if (!/^[a-z0-9]{16,40}$/.test(d)) { d = [...crypto.getRandomValues(new Uint8Array(12))].map(x => x.toString(36).padStart(2, '0')).join(''); if (!ADV.pv) store.set('vvAdvDev', d); }
  return (advDevMem = d);
};
const advPost = async (u, body) => {
  try { const r = await fetch(u + advQ(), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    let j = {}; try { j = await r.json(); } catch (e) {} return { ok: r.ok, status: r.status, j };
  } catch (e) { return { ok: false, status: 0, j: {} }; }
};
const advFmt = (iso, o) => isoDay(iso).toLocaleDateString(LOC(), o || { month: 'long', day: 'numeric', weekday: 'long' });
function advRange() {
  const ds = ADV.d.days, a = isoDay(ds[0].date), b = isoDay(ds[ds.length - 1].date);
  const m = a.toLocaleDateString(LOC(), { month: 'long' });
  return lang === 'hu' ? `${m} ${a.getDate()}–${b.getDate()}.` : lang === 'de' ? `${a.getDate()}.–${b.getDate()}. ${m}` : `${a.getDate()}–${b.getDate()} ${m}`;
}
async function loadAdv() {
  const k = new URLSearchParams(location.search).get('kod');
  if (k && /^[A-Za-z0-9-]{4,16}$/.test(k)) ADV.kod = k.toUpperCase();
  try { const r = await fetch('/api/public/advent' + advQ(), { cache: 'no-store' }); const d = r.ok ? await r.json() : null; ADV.d = d && d.active && (d.days || []).length ? d : null; } catch (e) { ADV.d = null; }
  if (ADV.pv && ADV.d && ADV.d.preview) { ADV.pv.nap = ADV.d.today; ADV.pv.from = ADV.d.preview.from; ADV.pv.to = ADV.d.preview.to; }
  else if (ADV.pv) ADV.pv = null; // lejárt kulcs: a rendes oldal látszik
  ADV.me = advMe();
  if (ADV.d && ADV.me) await advState();
  renderAdv();
  if (ADV.d && (location.hash === '#advent' || ADV.kod || ADV.pv)) setTimeout(() => $('advent').scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'start' }), 250);
}
async function advState() {
  const { ok, j } = await advPost('/api/public/advent/me', { phone: ADV.me.phone, device: advDev() });
  if (ok) ADV.st = j;
}
const advOpened = () => new Set((ADV.st && ADV.st.opened) || []);
const advCode = day => ((ADV.st && ADV.st.codes) || []).find(c => c.day === day && !c.prize);
const advPrize = () => ((ADV.st && ADV.st.codes) || []).find(c => c.prize);
const advDayOf = iso => ADV.d.days.find(x => x.date === iso);
// melyik nap kártyája látszik: amire koppintott, különben a mai, a naptár után az utolsó kinyitott
const advSel = () => ADV.sel || (advDayOf(ADV.d.today) ? ADV.d.today : [...advOpened()].sort().pop() || '');
const ADV_LOCK = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="5" y="10.5" width="14" height="10" rx="2"/><path d="M8.5 10.5V7.5a3.5 3.5 0 0 1 7 0v3"/></svg>';
const ADV_CART = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 4h2.5l2.2 11h10.6L20.5 7H7"/><circle cx="9.5" cy="19" r="1.5"/><circle cx="17" cy="19" r="1.5"/></svg>';
const ADV_OK = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg>';

// Az ajtók helye a táblaképen (img/advent/tabla.webp 16:9, tabla-m.webp 3:4): [x, y, szél, mag] a kép egységeiben,
// sorban 14-től; „h” a ház kétszárnyú ajtaja, a sorsolás napja. Az ajtó eleje a kép ugyanazon darabját mutatja.
const ADV_LAY = {
  w: { W: 1000, H: 562.5, s: [[44, 50, 150, 156], [256, 62, 153, 147], [472, 44, 147, 166], [59, 275, 150, 153], [269, 287, 153, 144], [481, 278, 147, 156]], h: [729, 348.6, 80.4, 106.4] },
  m: { W: 600, H: 800, s: [[10, 40, 168, 176], [232, 52, 136, 160], [422, 40, 168, 176], [10, 240, 168, 166], [232, 232, 136, 168], [422, 240, 168, 166]], h: [254.1, 592.5, 91.8, 125.7] }
};
const advVars = (r, L, p) => ['x', 'y', 'w', 'h'].map((k, i) => `--${p}${k}:${+(r[i] / (i % 2 ? L.H : L.W) * 100).toFixed(3)}`).join(';');
const advArt = new Set();
function advDoor(x, slot, today, opened) {
  const dt = isoDay(x.date), num = dt.getDate(), wl = dt.toLocaleDateString(LOC(), { weekday: 'long' }), ws = dt.toLocaleDateString(LOC(), { weekday: 'short' });
  // a hosszú napnév (pl. Donnerstag) telefonon nem fér ki: ott a rövidet mutatjuk
  const wd = wl.length > 9 ? `<i class="wl">${esc(wl)}</i><i class="ws">${esc(ws)}</i>` : esc(wl);
  const st = x.date > today ? 'locked' : opened.has(x.date) ? 'open' : x.date === today ? 'today' : 'missed';
  const lbl = { locked: T('advLockedLbl'), open: T('advOpenedLbl'), today: T('advToday'), missed: T('advMissedLbl') }[st];
  const house = slot === 'h', W = ADV_LAY.w, M = ADV_LAY.m, rw = slot === -1 ? null : house ? W.h : W.s[slot], rm = rw && (house ? M.h : M.s[slot]);
  const flap = (a, b, cls, inner) => `<span class="adv-flap${cls}"${a ? ` style="${advVars(a, W, 'f')};${advVars(b, M, 'mf')}"` : ''}><span class="adv-f">${inner}</span><span class="adv-b"></span></span>`;
  const nb = `<span class="adv-num">${num}</span>`, lb = `<span class="adv-lb">${st === 'locked' ? ADV_LOCK : ''}${st === 'today' || st === 'missed' ? esc(lbl) : wd}</span>`;
  let flaps;
  if (house && rw) {
    const hl = r => [r[0], r[1], r[2] / 2, r[3]], hr = r => [r[0] + r[2] / 2, r[1], r[2] / 2, r[3]];
    flaps = flap(hl(rw), hl(rm), ' l', '') + flap(hr(rw), hr(rm), ' r', '') + nb + (st === 'open' ? '' : lb);
  } else flaps = flap(rw, rm, '', nb + lb);
  const art = /^[a-z0-9-]{1,24}$/.test(x.art || '') ? x.art : x.draw ? 'tal' : 'ajandek';
  if (st === 'today' && !advArt.has(art)) { advArt.add(art); new Image().src = `/img/advent/${art}.webp`; }
  const inside = st === 'open' ? `<img src="/img/advent/${art}.webp" alt="" width="160" height="160" decoding="async">${house ? '' : `<i class="adv-pn">${num}</i>`}<span class="adv-ok">${ADV_OK}</span>` : '';
  const sp = ADV.anim === x.date ? Array.from({ length: 7 }, (_, k) => `<i class="adv-sp" style="--a:${k * 51 + 12}deg"></i>`).join('') : '';
  const cls = `adv-d ${st}${house ? ' house' : ''}${st === 'open' && x.date === advSel() ? ' sel' : ''}${ADV.anim === x.date ? ' opening' : ''}${ADV.fxDay === x.date ? ' ' + ADV.fx : ''}`
    + `${st === 'today' && ADV.form ? ' ajar' : ''}${st === 'today' && ADV.busy ? ' busy' : ''}`;
  const pos = rw ? ` style="${advVars(rw, W, '')};${advVars(rm, M, 'm')};--ar:${(rw[2] / 2 / rw[3] * 100).toFixed(2)}%;--mar:${(rm[2] / 2 / rm[3] * 100).toFixed(2)}%"` : '';
  const aria = `${advFmt(x.date)}: ${st === 'open' && x.gift ? `${lbl} – ${L10(x.gift)}` : lbl}`;
  return `<button type="button" class="${cls}" data-day="${x.date}"${pos} aria-label="${esc(aria)}"><span class="adv-in">${inside}</span>${flaps}${sp}</button>`;
}
function advBoard(today, opened) {
  const ds = ADV.d.days, reg = ds.filter(x => !x.draw).length, fit = reg <= 6 && ds.length - reg <= 1;
  let k = 0; // ha más a napok száma, a kép nélküli rácsra esünk vissza
  return `<div class="adv-frame"><div class="adv-board${fit ? '' : ' grid'}" role="group" aria-label="${esc(T('advTag'))}">${ds.map(x => advDoor(x, !fit ? -1 : x.draw ? 'h' : k++, today, opened)).join('')}</div></div>`;
}
function advMain(today) {
  const d = ADV.d, td = advDayOf(today), opened = advOpened(), first = d.days[0].date, last = d.days[d.days.length - 1].date;
  const err = ADV.err ? `<p class="adv-err" role="alert">${esc(ADV.err)}</p>` : '';
  if (ADV.form) {
    const m = ADV.me || {};
    return `<form class="adv-form" id="advForm" novalidate><p class="adv-lead">${esc(T('advFormTitle'))}</p>
      <label class="f"><span>${esc(T('advName'))}</span><input name="name" autocomplete="name" required maxlength="60" value="${esc(m.name || '')}"></label>
      <label class="f"><span>${esc(T('advPhone'))}</span><input name="phone" type="tel" inputmode="tel" autocomplete="tel" required maxlength="30" placeholder="06 30 123 4567" value="${esc(m.phone || '')}"><small>${esc(T('advPhoneHint'))}</small></label>
      <label class="f"><span>${esc(T('advEmail'))}</span><input name="email" type="email" inputmode="email" autocomplete="email" required maxlength="120" value="${esc(m.email || '')}"><small>${esc(T('advEmailHint'))}</small></label>
      <input class="hp" name="website" tabindex="-1" autocomplete="off" aria-hidden="true">
      ${err}<button class="btn btn-red btn-lg" type="submit"${ADV.busy ? ' disabled' : ''}>${esc(T(ADV.busy ? 'advBusy' : 'advFormBtn'))}</button>
      <p class="adv-priv">${esc(T('advPrivacy'))}</p></form>`;
  }
  if (today < first) { const n = Math.round((isoDay(first) - isoDay(today)) / 864e5); return `<p class="adv-lead">${esc(T('advNotYet', { date: advFmt(first) }))} <b class="adv-soon">${esc(n === 1 ? T('advSoon1') : T('advSoonN', { n }))}</b></p>`; }
  const sel = advDayOf(advSel());
  if (sel && sel.date === today && !opened.has(today) && !(sel.draw && d.draw_closed)) {
    return `<div class="adv-cta"><button class="btn btn-red btn-lg adv-go" type="button" data-adv="open"${ADV.busy ? ' disabled' : ''}>${EV_ICON.gift}<span>${esc(T(ADV.busy ? 'advBusy' : 'advOpenBtn'))}</span></button>${err}
      ${ADV.me ? `<p class="adv-who">${esc(T('advAs', { phone: ADV.me.phone }))} <button type="button" class="adv-link" data-adv="other">${esc(T('advOther'))}</button></p>` : ''}</div>`;
  }
  if (sel && opened.has(sel.date)) return sel.draw ? advDrawCard(sel) : advGiftCard(sel, today);
  return `<p class="adv-lead">${esc(T(today > last || (td && td.draw) ? 'advOver' : 'advPast'))}</p>`;
}
function advGiftCard(x, today) {
  const c = advCode(x.date), st = ADV.st || {}, me = ADV.me || {};
  const head = x.date === today ? T('advYourGift') : T('advDayGift', { day: advFmt(x.date, { month: 'short', day: 'numeric', weekday: 'long' }) });
  let state = '', how = '';
  if (!c || c.state === 'valid') {
    state = c ? `<p class="adv-valid">${esc(T('advValid', { date: advFmt(c.until) }))}</p>` : '';
    const code = c && c.mine && c.code;
    how = `<h4 class="adv-h4">${esc(T('advHow'))}</h4><ul class="adv-how">
      <li><b>${ADV_CART}${esc(T('advHowOnline'))}</b><p>${esc(T('advHowOnlineTx', { phone: me.phone || '' }))}</p><a class="btn btn-red" href="/rendeles" data-adv="order">${esc(T('orderOnline'))}</a></li>
      <li><b>${EV_ICON.dinner}${esc(T('advHowHere'))}</b>${code ? `<p>${esc(T('advHowHereTx'))}</p>${advCodeBox(code)}` : `<p>${esc(T('advHowHereMail', { email: st.email || '' }))}</p>`}</li></ul>
      ${st.email ? `<p class="adv-mail">${esc(T(ADV.msg === 'resent' ? 'advResent' : 'advMailed', { email: st.email }))} ${ADV.msg === 'resent' ? '' : `<button type="button" class="adv-link" data-adv="resend">${esc(T('advResend'))}</button>`}</p>` : `<p class="adv-mail"><button type="button" class="adv-link" data-adv="resend">${esc(T('advResend'))}</button></p>`}`;
  } else state = `<p class="adv-state ${c.state}">${esc(c.state === 'used' ? T('advUsed') : T('advExpired', { date: advFmt(c.until, { month: 'long', day: 'numeric' }) }))}</p>`;
  return `<div class="adv-card${ADV.anim === x.date ? ' pop' : ''}"><p class="adv-k">${esc(head)}</p><h4 class="adv-gift">${esc(L10(x.gift))}</h4><p class="adv-cond">${esc(L10(x.cond))}</p>${state}${how}
    ${ADV.err ? `<p class="adv-err" role="alert">${esc(ADV.err)}</p>` : ''}</div>`;
}
const advCodeBox = code => `<div class="adv-code"><img src="/api/public/advent/qr/${encodeURIComponent(code)}" alt="QR" width="132" height="132"><div><span>${esc(T('advCodeLbl'))}</span><b>${esc(code)}</b></div></div>`;
function advDrawCard(x) {
  const d = ADV.d, st = ADV.st || {}, pz = advPrize();
  const body = pz ? `<h4 class="adv-gift">${esc(T('advWon', { prize: L10(d.prize) }))}</h4><p class="adv-cond">${esc(T('advWonTx', { date: advFmt(pz.until, { month: 'long', day: 'numeric' }) }))}</p>`
    : `<h4 class="adv-gift">${esc(T('advSunday'))}</h4><p class="adv-cond">${esc(st.in_draw ? T(d.draw_closed ? 'advDrawDone' : 'advDrawIn', { when: advWhen() }) : T('advDrawNo', { n: d.draw_min }))}</p>`;
  return `<div class="adv-card${ADV.anim === x.date ? ' pop' : ''}"><p class="adv-k">${esc(T('advDrawDoor'))}</p>${body}</div>`;
}
const advWhen = () => { const c = ADV.d.draw_close || ''; return advFmt(c.slice(0, 10), { month: 'long', day: 'numeric', weekday: 'long' }) + ' ' + c.slice(11, 16); };
function advDrawBar(today) {
  const d = ADV.d, n = advOpened().size, need = d.draw_min, pz = advPrize();
  if (pz) return '';
  const dots = Array.from({ length: need }, (_, i) => `<i class="${i < n ? 'on' : ''}"></i>`).join('');
  const tx = d.draw_closed ? T('advDrawDone') : n >= need ? T('advDrawIn', { when: advWhen() }) : T('advDrawLeft', { n: need - n });
  return `<div class="adv-draw"><span class="adv-dots" aria-hidden="true">${dots}</span><div><b>${esc(T('advDrawTitle', { prize: L10(d.prize) }))}</b><p>${esc(tx)}</p></div></div>`;
}
function renderAdv() {
  const el = $('advent'), hp = $('heroAdv'), d = ADV.d;
  // a sorsolás lezárulta után eltűnik (a kódok e-mailben és az étteremben továbbra is működnek)
  const over = d && d.draw_closed && !ADV.kod && !ADV.pv;
  el.hidden = hp.hidden = !d || over;
  if (!d || over) return syncOffers();
  const today = d.today, opened = advOpened(), td = advDayOf(today), first = d.days[0].date;
  hp.dataset.when = today; hp.dataset.soon = today < first ? '1' : '';
  hp.innerHTML = `<span class="gi">${EV_ICON.gift}</span><span><b>${esc(T('advTag'))}</b><small>${esc(today < first ? T('advHeroSoon', { range: advRange() }) : !td ? T('advOver') : opened.has(today) ? T('advHeroDone') : td.draw ? T('advHeroDraw') : T('advHeroSub', { gift: L10(td.gift) }))}</small></span><span class="go">›</span>`;
  el.classList.toggle('teaser', today < first && !ADV.pv);
  if (today < first && !ADV.pv) { el.innerHTML = advTease(today, first); return syncOffers(); }
  const sd = advSel(), tapHint = [...opened].some(x => x !== sd) && !ADV.form, drawCard = opened.has(sd) && advDayOf(sd)?.draw;
  const pvBar = ADV.pv ? `<div class="adv-pv" role="group" aria-label="Előnézet"><button type="button" data-pv="-1"${ADV.pv.nap <= ADV.pv.from ? ' disabled' : ''} aria-label="Előző nap">‹</button>
    <div><b>Előnézet: ${esc(advFmt(ADV.pv.nap))}</b><small>${esc(today < first ? 'A naptár már látszik, de az első ajtó még zárva.' : today > d.days[d.days.length - 1].date ? 'A naptár utáni nap.' : 'Így látja a vendég ezen a napon.')} Csak te látod, semmi nem mentődik.</small></div>
    <button type="button" data-pv="1"${ADV.pv.nap >= ADV.pv.to ? ' disabled' : ''} aria-label="Következő nap">›</button></div>` : '';
  el.innerHTML = `${pvBar}<div class="adv-head"><span class="off-tag">${esc(T('advTag'))} · ${esc(advRange())}</span><h3>${esc(T('advTitle'))}</h3><p>${esc(T('advSub'))}</p></div>
    ${ADV.kod ? `<div class="adv-card adv-kod"><p class="adv-k">${esc(T('advKodTitle'))}</p>${advCodeBox(ADV.kod)}<p class="adv-cond">${esc(T('advKodTx'))}</p><p class="adv-staff">Dolgozóknak: Vadvirág Rendelések › Advent – írd be vagy olvasd be a kódot.</p></div>` : ''}
    ${advBoard(today, opened)}
    <p class="adv-msg" aria-live="polite">${esc(ADV.msg && ADV.msg !== 'resent' ? ADV.msg : tapHint ? T('advTapHint') : '')}</p>
    <div class="adv-main">${advMain(today)}</div>
    ${!ADV.form && (today < first || (td && !td.draw && !opened.has(today))) ? `<div class="adv-steps"><h4>${esc(T('advStepsT'))}</h4><ol>${['advStep1', 'advStep2', 'advStep3'].map(k => `<li>${esc(T(k, { n: d.valid_days }))}</li>`).join('')}</ol></div>` : ''}
    ${today >= first && !ADV.form && !drawCard ? advDrawBar(today) : ''}
    ${ADV.me && !ADV.form && today >= first && opened.size ? `<p class="adv-who">${esc(T('advAs', { phone: ADV.me.phone }))} <button type="button" class="adv-link" data-adv="other">${esc(T('advOther'))}</button></p>` : ''}
    <details class="adv-rules"><summary>${esc(T('advRules'))}</summary><ul>
      <li>${esc(T('advRule1'))}</li><li>${esc(T('advRule2'))}</li><li>${esc(T('advRule3', { n: d.valid_days }))}</li>
      <li>${esc(T('advRule4', { n: d.draw_min, prize: L10(d.prize), when: advWhen(), until: advFmt(d.prize_until, { year: 'numeric', month: 'long', day: 'numeric' }) }))}</li><li>${esc(T('advPrivacy'))}</li></ul></details>`;
  ADV.anim = ADV.fx = ADV.fxDay = '';
  syncOffers();
}
// az első ajtó előtt: kíváncsiságkeltő kártya visszaszámlálással, a tábla még homályosan látszik
function advTease(today, first) {
  const n = Math.round((isoDay(first) - isoDay(today)) / 864e5);
  const doors = ADV.d.days.map((x, i) => `<i class="${x.draw ? 'h' : ''}" style="--i:${i}">${isoDay(x.date).getDate()}</i>`).join('');
  return `<div class="adv-tease"><div class="adv-tease-art" aria-hidden="true"><span class="adv-ribbon">${ADV_LOCK}${esc(T('advTeaseTag'))}</span></div>
    <div class="adv-tease-tx"><span class="off-tag">${esc(T('advTag'))} · ${esc(advRange())}</span><h3>${esc(T('advTitle'))}</h3><p>${esc(T('advTeaseTx'))}</p>
      <p class="adv-count">${n === 1 ? `<b class="one">${esc(T('advTease1'))}</b>` : `<b>${n}</b><span>${esc(T('advTeaseN'))}</span>`}</p>
      <div class="adv-mini" aria-hidden="true">${doors}</div></div></div>`;
}
const advFx = (fx, day) => { if (!reduced) { ADV.fx = fx; ADV.fxDay = day; } };
async function advOpen() {
  if (ADV.busy) return;
  const today = ADV.d.today;
  if (!ADV.me) { if (!ADV.form) advFx('peek', today); ADV.form = true; ADV.err = ''; ADV.msg = ''; renderAdv(); advFocusForm(); return; }
  advFx('tug', today); ADV.busy = true; ADV.err = ''; ADV.msg = ''; renderAdv();
  const { ok, status, j } = await advPost('/api/public/advent/open', { name: ADV.me.name, phone: ADV.me.phone, email: ADV.me.email, device: advDev(), lang, website: ADV.hp || '' });
  ADV.busy = false;
  if (!ok) {
    ADV.err = lang === 'hu' && j.error ? j.error : T(status === 429 ? 'advErrBusy' : status === 400 ? 'advErrData' : 'advErrGen');
    if (status === 400 && /név|telefon|e-mail/i.test(j.error || '')) ADV.form = true;
    advFx('nope', ADV.d.today); renderAdv(); return;
  }
  if (ADV.pv) ADV.pvMe = ADV.me; else store.set('vvAdvMe', JSON.stringify(ADV.me));
  ADV.st = { opened: j.opened || [], codes: j.codes || [], email: j.email || '', in_draw: !!j.in_draw };
  ADV.form = false; ADV.sel = j.day; ADV.anim = reduced ? '' : j.day; ADV.msg = '';
  renderAdv(); track('ev', { n: 'adv_open' });
  // az ajtó kinyílása után a szem az ajándékkártyára megy: ha nem látszik, odagörgetünk
  setTimeout(() => { const c = $('advent').querySelector('.adv-card'); if (c && c.getBoundingClientRect().bottom > innerHeight) c.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'nearest' }); }, reduced ? 0 : 950);
}
$('advent').addEventListener('submit', e => {
  e.preventDefault();
  const f = e.target, v = k => (f.elements[k].value || '').trim();
  const name = v('name'), phone = v('phone'), email = v('email');
  ADV.hp = f.elements.website.value;
  ADV.err = name.length < 2 ? T('advErrName') : (phone.match(/\d/g) || []).length < 9 ? T('advErrPhone') : !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(email) ? T('advErrEmail') : '';
  ADV.me = { name, phone, email };
  if (ADV.err) { renderAdv(); const bad = name.length < 2 ? 'name' : ADV.err === T('advErrPhone') ? 'phone' : 'email'; $('advForm').elements[bad].focus(); return; }
  advOpen();
});
$('advent').addEventListener('click', async e => {
  const t = tgt(e); if (!t) return;
  const pvb = t.closest('[data-pv]');
  if (pvb && ADV.pv) {
    const dt = isoDay(ADV.pv.nap); dt.setDate(dt.getDate() + +pvb.dataset.pv);
    ADV.pv.nap = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`;
    ADV.st = null; ADV.sel = ''; ADV.msg = ''; ADV.err = ''; ADV.form = false;
    return loadAdv();
  }
  const door = t.closest('.adv-d'), act = t.closest('[data-adv]');
  if (door) {
    const day = door.dataset.day, today = ADV.d.today;
    ADV.err = '';
    if (door.classList.contains('today')) { ADV.sel = day; return advOpen(); }
    if (door.classList.contains('open')) { ADV.sel = day; ADV.msg = ''; ADV.form = false; advFx('pick', day); return renderAdv(); }
    ADV.msg = day > today ? T('advLocked', { date: advFmt(day) }) : T(advDayOf(today) && !advOpened().has(today) ? 'advMissed' : 'advPast');
    advFx('nope', day); renderAdv();
    return;
  }
  if (!act) return;
  const a = act.dataset.adv;
  if (a === 'open') advOpen();
  else if (a === 'other') { ADV.form = true; ADV.st = null; ADV.me = null; ADV.pvMe = null; ADV.sel = ''; ADV.msg = ''; ADV.err = ''; if (!ADV.pv) store.set('vvAdvMe', ''); renderAdv(); advFocusForm(); }
  else if (a === 'order') track('ev', { n: 'adv_order' });
  else if (a === 'resend') {
    act.disabled = true;
    const { ok, status, j } = await advPost('/api/public/advent/resend', { phone: ADV.me && ADV.me.phone });
    if (ok) { ADV.msg = 'resent'; if (j.email && ADV.st) ADV.st.email = j.email; ADV.err = ''; }
    else ADV.err = lang === 'hu' && j.error ? j.error : T(status === 429 ? 'advErrMailed' : 'advErrGen');
    renderAdv(); track('ev', { n: 'adv_resend' });
  }
});
function advFocusForm() {
  const f = $('advForm'); if (!f) return;
  f.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'nearest' });
  f.elements.name.focus({ preventScroll: true });
}
$('heroAdv').addEventListener('click', () => track('ev', { n: 'adv_hero' }));
// A nyitó részen legfeljebb két kiemelés látszik (a legközelebbi dátumúak) – a többi egy koppintásra előjön.
// Hick: kevesebb választás; a „hidden” jelzést a megjelenítők kezelik, mi csak a „cut” osztályt tesszük rá.
// a nyitó rész ajánlatai egy listában, mind látszik: előbb ami már él (időrendben), a „hamarosan” a végén
function tidyHero() {
  const list = $('heroList'), vis = $$('.hero-pre').filter(a => !a.hidden);
  vis.sort((a, b) => (a.dataset.soon ? 1 : 0) - (b.dataset.soon ? 1 : 0) || (a.dataset.when || '9999').localeCompare(b.dataset.when || '9999'));
  const dc = vis.indexOf($('heroDc'));                 // a Vadvirág Disco mindig a második
  if (dc >= 0 && dc !== 1 && vis.length > 1) vis.splice(1, 0, vis.splice(dc, 1)[0]);
  const nap = vis.indexOf($('heroNap'));               // a mai napi ajánlat mindig az első
  if (nap > 0) vis.unshift(vis.splice(nap, 1)[0]);
  vis.forEach(a => list.append(a));
  list.hidden = !vis.length;
}
const PHONE = matchMedia('(max-width:760px)');
let tidyQ = 0;
new MutationObserver(() => { if (!tidyQ) tidyQ = requestAnimationFrame(() => { tidyQ = 0; tidyHero(); }); })
  .observe($('hero'), { subtree: true, attributes: true, attributeFilter: ['hidden'] });
/* ---- telefonon: a „Rendelés online” sáv alul, amint a nyitó rész gombja kigördült (Fitts: hüvelykujjnyira) */
(() => {
  const bar = $('mbar'), cta = document.querySelector('.hero-cta'), foot = document.querySelector('footer'), contact = $('kapcsolat');
  if (!bar || !cta) return;
  let ctaOut = false, footIn = false, contactIn = false, typing = false;
  const phone = PHONE;
  const upd = () => {
    const show = ctaOut && !footIn && !contactIn && !typing && $('consent').hidden && $('drawer').hidden && phone.matches;
    if (show) bar.hidden = false;
    bar.classList.toggle('show', show);
  };
  new IntersectionObserver(([e]) => { ctaOut = !e.isIntersecting && e.boundingClientRect.top < 0; upd(); }).observe(cta);
  if (foot) new IntersectionObserver(([e]) => { footIn = e.isIntersecting; upd(); }).observe(foot);
  if (contact) new IntersectionObserver(([e]) => { contactIn = e.isIntersecting; upd(); }, { rootMargin: '0px 0px -35% 0px' }).observe(contact);
  [$('consent'), $('drawer')].forEach(el => el && new MutationObserver(upd).observe(el, { attributes: true, attributeFilter: ['hidden'] }));
  phone.addEventListener('change', upd);
  // gépelés közben (nyitott billentyűzetnél) ne takarja a mezőket
  document.addEventListener('focusin', e => { typing = !!tgt(e)?.matches('input,textarea,select'); upd(); });
  document.addEventListener('focusout', () => { typing = false; upd(); });
  bar.addEventListener('click', e => { const a = tgt(e)?.closest('a'); if (a && !a.dataset.buli) track('ev', { n: a.classList.contains('mbar-call') ? 'bar_call' : 'bar_order' }); });
})();
addEventListener('hashchange', () => { if (location.hash === '#disco' && !$('disco').hidden) $('disco').scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'start' }); });
function renderEvents() {
  const evs = (OFF && OFF.events) || [], box = $('esemenyek'), hp = $('heroEv');
  box.hidden = hp.hidden = !evs.length;
  $$('a[href="#rendezvenyek"]').forEach(a => a.classList.toggle('has-ev', !!evs.length));
  if (!evs.length) return;
  const e0 = evs[0];
  hp.dataset.when = e0.date || '';
  hp.innerHTML = `<span class="gi">${e0.icon ? `<img src="${esc(e0.icon)}" alt="" width="40" height="40">` : EV_ICON.music}</span><span><b>${esc(L10(e0.title))}</b><small>${esc(evTxt(e0.hero_sub, 'evHeroSub', { date: evWhen(e0) }))}</small></span><span class="go">›</span>`;
  evShown = evShown || !!box.querySelector('.ev-card.in');
  box.innerHTML = evs.map((e, i) => {
    const left = e.days_left <= 0 ? T('evToday') : e.days_left === 1 ? T('evTomorrow') : T('evDays', { n: e.days_left });
    return `<article class="ev-card${evShown ? ' in' : ''}">
      <div class="ev-art${e.art_h > e.art_w ? ' tall' : ''}" aria-hidden="true">${e.no_wheel ? '' : EV_WHEEL}${e.art ? `<img src="${esc(e.art)}" alt="" width="${e.art_w || 1000}" height="${e.art_h || 620}" loading="lazy" decoding="async">` : ''}
        <div class="ev-date"><b>${isoDay(e.date).getDate()}</b><span>${esc(evDay(e.date, { month: 'short' }))}</span><small>${esc(evDay(e.date, { weekday: 'long' }))}</small></div></div>
      <div class="ev-body">
        <p class="ev-tags"><span class="off-tag">${esc(T('evTag'))}</span><span class="ev-left">${esc(left)}</span></p>
        <h3>${esc(L10(e.title)).replace(/^(\S+) – (\S+)/, '<span class="nw">$1 – $2</span>')}</h3>
        <p class="ev-when">${esc(cap(evWhen(e)))}</p>
        ${L10(e.lead) ? `<p class="ev-lead">${esc(L10(e.lead))}</p>` : ''}
        ${(e.facts || []).length ? `<ul class="ev-facts">${e.facts.map(f => `<li><i>${EV_ICON[f.icon] || EV_ICON.music}</i><span>${esc(L10(f.text))}</span></li>`).join('')}</ul>` : ''}
        ${(e.entry || []).length ? `<div class="ev-entry"><h4>${esc(L10(e.entry_title) || T('evEntry'))}</h4>${e.entry.map((x, k) => `${L10(x.head) ? `<p class="ev-grp">${esc(L10(x.head))}</p>${L10(x.note) ? `<p class="ev-gnote">${esc(L10(x.note))}</p>` : ''}` : ''}<div class="ev-tix" style="--i:${k}"><b>${esc(L10(x.label))}</b><span>${esc(L10(x.desc))}</span><strong>${x.price ? `${huf(x.price)} Ft${L10(x.unit) ? ` <small>${esc(L10(x.unit))}</small>` : ''}` : esc(T('evFree'))}</strong></div>`).join('')}</div>` : ''}
        ${e.platter && (e.platter.groups || []).length ? `<details class="ev-platter"><summary><span>${esc(L10(e.platter.title))}${L10(e.platter.sub) ? `<small>${esc(L10(e.platter.sub))}</small>` : ''}</span><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg></summary><dl>${e.platter.groups.map(g => `<div><dt>${esc(L10(g.name))}</dt><dd><ul>${g.items.map(i => `<li>${esc(L10(i))}</li>`).join('')}</ul></dd></div>`).join('')}</dl></details>` : ''}
        <div class="ev-cta"><a class="btn btn-gold btn-lg" href="#kapcsolat" data-evbook="${i}">${esc(evTxt(e.book, 'evBook', {}))}</a><a class="btn btn-light btn-lg" href="tel:+36203395099"><span>${esc(T('call'))}: 06 20 339 5099</span></a></div>
        ${e.poster ? `<a class="ev-poster" href="${esc(e.poster)}" target="_blank" rel="noopener">${esc(T('evPoster'))} ›</a>` : ''}
      </div></article>`;
  }).join('');
  requestAnimationFrame(() => $$('.ev-card:not(.in)', box).forEach(c => seenIO ? seenIO.observe(c) : c.classList.add('in')));
  evFromHash();
}
// „Asztalt foglalok”: az üzenet űrlapja asztalfoglalásra vált, a rendezvény napjával és idejével kitöltve
$('esemenyek').addEventListener('click', ev => {
  const b = tgt(ev)?.closest('[data-evbook]'); if (!b) return;
  const e = OFF.events[+b.dataset.evbook]; if (!e) return;
  setKind('asztal');
  const f = form.elements; f.date.value = e.date; if (e.time) f.time.value = e.time;
  if (!f.text.value.trim()) f.text.value = evTxt(e.msg, 'evMsg', { title: L10(e.title), date: evWhen(e) });
  track('ev', { n: 'event_book', v: e.id });
  setTimeout(() => f.namedItem('name').focus({ preventScroll: true }), 450);
});
$('heroEv').addEventListener('click', () => track('ev', { n: 'event_hero' }));
function evFromHash() {
  if (/^#(esemenyek|bal|rendezveny|mikulas)$/.test(location.hash) && !$('esemenyek').hidden && !evFromHash.done) {
    evFromHash.done = true; $('esemenyek').scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'start' });
  }
}
addEventListener('hashchange', () => { evFromHash.done = false; evFromHash(); });

// ---- Heti akció (a rendeléskezelő akcio.json-ja alapján; most: családi pizza + ajándék üdítő).
// A kosárban a rendeléskezelő adja hozzá az ajándékot; itt csak bemutatjuk.
let PZ = null;
async function loadPz() {
  try { const r = await early('/api/public/promo'); if (!r.ok) throw 0; const d = await r.json(); PZ = d.active ? d : null; } catch (e) { PZ = null; }
  renderPz();
}
function pzRange(p) {
  const a = isoDay(p.from), b = isoDay(p.to), mo = d => d.toLocaleDateString(LOC(), { month: 'long' });
  if (lang === 'hu') return mo(a) + ' ' + a.getDate() + '\u2060–\u2060' + (mo(a) === mo(b) ? '' : mo(b) + ' ') + b.getDate() + '.';
  if (lang === 'de') return a.getDate() + '.' + (mo(a) === mo(b) ? '' : ' ' + mo(a)) + '–' + b.getDate() + '. ' + mo(b);
  return a.getDate() + (mo(a) === mo(b) ? '' : ' ' + mo(a)) + '–' + b.getDate() + ' ' + mo(b);
}
function renderPz() {
  const el = $('pizzaAkcio'), hp = $('heroPz');
  el.hidden = hp.hidden = !PZ; syncOffers();
  if (!PZ) return;
  const p = { days: L10(PZ.days), range: pzRange(PZ), v: PZ.variant, gift: PZ.gift, drinks: PZ.choices.join(T('pzOr')) };
  hp.innerHTML = `<span class="gi"><img src="/img/akcio/pizza.svg" alt="" width="44" height="44"></span><span><b>${esc(L10(PZ.title))}</b><small>${esc(T('pzHero', p))}</small></span><span class="go">›</span>`;
  el.innerHTML = `<div class="pz-art" aria-hidden="true"><img class="pz-pizza" src="/img/akcio/pizza.svg" alt="" width="440" height="440"><img class="pz-b pz-b1" src="/img/akcio/kola.svg" alt="" width="120" height="330"><img class="pz-b pz-b2" src="/img/akcio/narancs.svg" alt="" width="120" height="330"><span class="pz-cm">${esc(PZ.variant)}</span><span class="pz-burst"><b>+${esc(PZ.gift)}</b>${esc(T('pzBurst'))}</span></div>
    <div class="pz-body"><span class="off-tag">${esc(T('pzTag', p))}</span><h3>${esc(L10(PZ.title))}</h3><p>${esc(L10(PZ.text))}</p>
    <div class="pz-act"><a class="btn btn-lg pz-btn" href="/rendeles?sec=${encodeURIComponent(PZ.section)}">${esc(T('pzBtn'))}</a><a class="btn btn-lg pz-call" href="tel:+36203395099">06 20 339 5099</a></div>
    <small class="pz-note">${esc(T('pzNote', p))}</small></div>`;
  requestAnimationFrame(() => { if (!el.classList.contains('in')) seenIO ? seenIO.observe(el) : el.classList.add('in'); }); // a seenIO később jön létre
}

// ---- Előrendelhető alkalmi ajánlat (most: Márton-nap). Az ajánlat és az árak a rendeléskezelőből
// jönnek (/api/public/preorder); ha ott „Elfogyott”-ra kapcsolják, innen is eltűnik. A vendég választ
// ételeket, majd helyben (asztalfoglalás), elvitelre vagy kiszállítással kéri egy későbbi napra.
let PRE = null, preQty = {}, preMode = 'helyben', prePay = 'Készpénz', preBuilt = false;
async function loadPre() {
  try { const r = await early('/api/public/preorder'); if (!r.ok) throw 0; const d = await r.json(); PRE = d.open ? d : null; } catch (e) { PRE = null; }
  renderPre();
  preFromHash();
}
// „november 10-től” / „10 November” / „10. November”
function fromDate(iso) {
  const d = isoDay(iso), n = d.getDate();
  if (lang === 'hu') { const u = n % 10, tol = u ? [3, 6, 8].includes(u) : n !== 10; return d.toLocaleDateString('hu-HU', { month: 'long' }) + ' ' + n + '-' + (tol ? 'tól' : 'től'); }
  return d.toLocaleDateString(LOC(), { day: 'numeric', month: 'long' });
}
function preItems() { const o = PRE.offer; return [...o.mains.map((d, i) => ({ k: 'm' + i, d, p: o.main_price })), ...(o.platters || []).map((d, i) => ({ k: 't' + i, d, p: o.platter_price })), ...o.desserts.map((d, i) => ({ k: 'd' + i, d, p: o.dessert_price }))]; }
function preTotals() {
  let n = 0, mains = 0, food = 0;
  let pack = 0;
  for (const it of preItems()) { const q = preQty[it.k] || 0; n += q; food += q * it.p; if (it.k[0] === 'm') mains += q; if (it.k[0] === 't') mains += 2 * q; pack += q * (it.k[0] === 't' ? (PRE.pack_platter || PRE.pack) : PRE.pack); }
  if (preMode === 'helyben') pack = 0;
  let fee = 0; if (preMode === 'kiszallitas') { const f = PRE.fees.find(x => x.name === $('preCity')?.value); fee = f ? f.fee : null; }
  return { n, mains, food, pack, fee, total: food + pack + (fee || 0) };
}
// egyszerű, saját rajzolású liba (díszítés)
const GOOSE = '<svg viewBox="0 0 200 160" aria-hidden="true"><path d="M150 28c-11-1-19 7-19 17 0 9 6 15 6 25 0 9-8 15-19 15H78c-30 0-55 18-61 44 14 14 37 22 64 22h40c34 0 58-21 58-49 0-15-6-26-15-35-5-5-7-10-7-15 0-5 4-8 9-8h17c-4-10-15-16-27-16z"/><path d="M168 46h20M60 112c18 10 40 13 64 9M88 132c14 3 30 3 44-1"/><circle cx="152" cy="40" r="1.5"/></svg>';
function renderPre() {
  const el = $('offPre'), hp = $('heroPre');
  el.hidden = !PRE; hp.hidden = !PRE; syncOffers();
  if (!PRE) return;
  hp.innerHTML = `<span class="gi">${GOOSE}</span><span><b>${esc(L10(PRE.offer.title))}</b><small>${esc(T('preServed', { date: fromDate(PRE.offer.serve_from) }))} · ${esc(T('preHeroSub'))}</small></span><span class="go">›</span>`;
  const o = PRE.offer, t = preTotals();
  // Összecsukva csak a lényeg látszik (cím, dátum, árak, egy gomb); kinyitva az ételválasztó.
  // Ha már tett valamit a kosárba, nyitva marad.
  const open = preOpen || t.n > 0;
  el.classList.toggle('closed', !open);
  if (!open) {
    const names = [...new Set(preItems().map(i => L10(i.d.name)))];
    const chips = [[T('preMains'), T('prePer', { p: huf(o.main_price) })], ...((o.platters || []).length ? [[T('prePlatters'), T('prePerPlatter', { p: huf(o.platter_price) })]] : []), [T('preDesserts'), T('prePer', { p: huf(o.dessert_price) })]];
    el.innerHTML = GOOSE.replace('<svg ', '<svg class="mt-goose" ') + `<div class="mt-head"><div><span class="off-tag hot">${esc(T('preTag'))}</span><h3>${esc(L10(o.title))}</h3></div><div class="mt-dates">${esc(T('preServed', { date: fromDate(o.serve_from) }))}</div></div>
      <p class="mt-names">${names.map(esc).join(' · ')}</p>
      <div class="mt-chips">${chips.map(([a, b]) => `<span><small>${esc(a)}</small><b>${esc(b)}</b></span>`).join('')}</div>
      <div class="mt-open"><button type="button" class="btn btn-light btn-lg" data-preopen aria-expanded="false" aria-controls="offPre">${esc(T('preMore'))}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg></button><small>${esc(T('preModes'))}</small></div>`;
    return;
  }
  const dish = it => { const q = preQty[it.k] || 0; return `<div class="mt-dish${q ? ' on' : ''}"><div class="tx"><div class="n">${esc(L10(it.d.name))}</div>${L10(it.d.desc) ? `<div class="d">${esc(L10(it.d.desc))}</div>` : ''}</div>
    <div class="mt-step"><button type="button" data-pq="${it.k}" data-d="-1" aria-label="${esc(T('preMinus') + ': ' + L10(it.d.name))}"${q ? '' : ' disabled'}>−</button><b aria-live="polite">${q}</b><button type="button" class="plus" data-pq="${it.k}" data-d="1" aria-label="${esc(T('prePlus') + ': ' + L10(it.d.name))}">+</button></div></div>`; };
  const items = preItems();
  el.innerHTML = GOOSE.replace('<svg ', '<svg class="mt-goose" ') + `<div class="mt-head"><div><span class="off-tag hot">${esc(T('preTag'))}</span><h3>${esc(L10(o.title))}</h3></div><div class="mt-dates">${esc(T('preServed', { date: fromDate(o.serve_from) }))}</div></div>
    <p class="mt-lead">${esc(T('preLead'))}</p>
    <div class="mt-cols">
      <div class="mt-col"><h4><span>${esc(T('preMains'))}</span><b>${esc(T('prePer', { p: huf(o.main_price) }))}</b></h4>${items.filter(i => i.k[0] === 'm').map(dish).join('')}
        ${(o.platters || []).length ? `<h4 class="mt-h2"><span>${esc(T('prePlatters'))}</span><b>${esc(T('prePerPlatter', { p: huf(o.platter_price) }))}</b></h4>${items.filter(i => i.k[0] === 't').map(dish).join('')}` : ''}</div>
      <div class="mt-col"><h4><span>${esc(T('preDesserts'))}</span><b>${esc(T('prePer', { p: huf(o.dessert_price) }))}</b></h4>${items.filter(i => i.k[0] === 'd').map(dish).join('')}
        <div class="mt-sum"><div class="t"><span>${esc(T('preSum', { n: t.n }))}</span><b>${huf(t.food)} Ft</b></div>
          <button type="button" class="btn btn-red btn-lg" id="preNext"${t.n ? '' : ' disabled'}>${esc(T(t.n ? 'preNext' : 'prePick'))}</button>
          <small>${esc(T('preModes'))}</small></div></div>
    </div>${t.n ? '' : `<button type="button" class="mt-less" data-preclose aria-expanded="true" aria-controls="offPre">${esc(T('preLess'))}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 15 6-6 6 6"/></svg></button>`}`;
}
let preOpen = false;
function openPreCard(scroll) {
  preOpen = true; renderPre();
  const el = $('offPre'); el.classList.add('opening'); setTimeout(() => el.classList.remove('opening'), 700);
  if (scroll) el.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'start' });
  track('ev', { n: 'pre_card_open' });
}
$('heroPre').addEventListener('click', e => { e.preventDefault(); openPreCard(true); });
// közvetlen link a Facebookra: vadviragetterem.com/#elorendeles (vagy #marton)
function preFromHash() { if (/^#(elorendeles|marton)$/.test(location.hash) && PRE) openPreCard(true); }
addEventListener('hashchange', preFromHash);
$('offPre').addEventListener('click', e => {
  const t = tgt(e); if (!t) return;
  const s = t.closest('[data-pq]');
  if (s) {
    const k = s.dataset.pq; preQty[k] = Math.max(0, Math.min(50, (preQty[k] || 0) + +s.dataset.d)); renderPre();
    const btn = $('offPre').querySelector(`[data-pq="${k}"][data-d="${s.dataset.d}"]`); btn?.parentElement.querySelector('b')?.classList.add('bump');
    if (btn && !btn.disabled) btn.focus();
  }
  else if (t.closest('#preNext')) openPre();
  else if (t.closest('[data-preopen]')) { openPreCard(false); $('offPre').querySelector('.plus')?.focus({ preventScroll: true }); }
  else if (t.closest('[data-preclose]')) { preOpen = false; renderPre(); $('offPre').scrollIntoView({ block: 'nearest' }); $('offPre').querySelector('[data-preopen]')?.focus({ preventScroll: true }); }
});

// --- az előrendelés ablaka
const PRE_ICON = {
  helyben: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 3v8a3 3 0 0 0 3 3v7M8 3v6M11 3v8a3 3 0 0 1-3 3M17 21V3c-2 1-3 4-3 8h3"/></svg>',
  elvitel: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 8h14l-1 13H6L5 8zM9 8V6a3 3 0 0 1 6 0v2"/></svg>',
  kiszallitas: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h11v10H3zM14 9h4l3 3v4h-7"/><circle cx="7" cy="18" r="2"/><circle cx="17" cy="18" r="2"/></svg>'
};
function preMinDate() { const a = PRE.offer.serve_from, b = PRE.today || a; return a > b ? a : b; }
function buildPreDlg() {
  const modes = [['helyben', 'preDine', 'preDineSub'], ['elvitel', 'preTake', 'preTakeSub'], ['kiszallitas', 'preDel', 'preDelSub']];
  const towns = [...PRE.fees].sort((a, b) => a.name.localeCompare(b.name, 'hu')).map(f => `<option value="${esc(f.name)}">${esc(f.name)} · ${huf(f.fee)} Ft</option>`).join('');
  $('preBody').innerHTML = `<h3 id="preTitle">${esc(T('preDlgTitle'))}</h3><p class="pre-sub">${esc(L10(PRE.offer.title))} · ${esc(T('preServed', { date: fromDate(PRE.offer.serve_from) }))}</p>
    <div class="pre-lines" id="preLines"></div>
    <form id="preForm" novalidate>
      <div class="pre-lbl">${esc(T('preHow'))}</div>
      <div class="pre-modes" role="radiogroup" aria-label="${esc(T('preHow'))}">${modes.map(([v, l, sub]) => `<button type="button" role="radio" data-pm="${v}" aria-checked="${preMode === v}">${PRE_ICON[v]}<b>${esc(T(l))}</b><small>${esc(T(sub))}</small></button>`).join('')}</div>
      <div class="row2"><label class="f"><span>${esc(T('preDay'))}</span><input name="date" type="date" min="${preMinDate()}" required></label>
        <label class="f"><span>${esc(T('preTime'))}</span><input name="time" type="time" min="09:30" max="21:30" step="900" required></label></div>
      <div class="pre-g" data-for="helyben"><label class="f"><span>${esc(T('preGuests'))}</span><input name="guests" type="number" min="1" max="200" inputmode="numeric"></label></div>
      <div class="pre-g" data-for="kiszallitas"><label class="f"><span>${esc(T('preTown'))}</span><select name="city" id="preCity"><option value="">${esc(T('preTownPick'))}</option>${towns}</select></label>
        <label class="f"><span>${esc(T('preStreet'))}</span><input name="street" autocomplete="street-address"></label></div>
      <div class="pre-g" data-for="elvitel kiszallitas"><div class="pre-lbl">${esc(T('prePay'))}</div><div class="seg seg-pay" role="radiogroup">${['Készpénz', 'Kártya'].map(v => `<button type="button" role="radio" data-pp="${v}" aria-checked="${prePay === v}">${esc(T(v === 'Kártya' ? 'prePayCard' : 'prePayCash'))}</button>`).join('')}</div></div>
      <div class="row2"><label class="f"><span>${esc(T('preName'))}</span><input name="name" autocomplete="name" required></label>
        <label class="f"><span>${esc(T('prePhone'))}</span><input name="phone" type="tel" autocomplete="tel" inputmode="tel" required></label></div>
      <label class="f"><span>${esc(T('preEmail'))}</span><input name="email" type="email" autocomplete="email"></label>
      <label class="f"><span>${esc(T('preNote'))}</span><textarea name="note" rows="2"></textarea></label>
      <input class="hp" name="website" tabindex="-1" autocomplete="off" aria-hidden="true">
      <div class="pre-sum" id="preSum"></div>
      <p class="form-err" id="preErr" role="alert"></p>
      <button class="btn btn-red btn-lg btn-wide" type="submit" id="preSend"></button>
      <p class="pre-note" id="preNote"></p>
    </form>`;
  preBuilt = lang;
}
function syncPre() {
  const f = $('preForm'); if (!f) return;
  $$('[data-pm]', f).forEach(b => b.setAttribute('aria-checked', String(b.dataset.pm === preMode)));
  $$('[data-pp]', f).forEach(b => b.setAttribute('aria-checked', String(b.dataset.pp === prePay)));
  $$('.pre-g', f).forEach(g => { g.hidden = !g.dataset.for.split(' ').includes(preMode); });
  const t = preTotals();
  $('preLines').innerHTML = preItems().filter(it => preQty[it.k]).map(it => `<div><span>${preQty[it.k]}× ${esc(L10(it.d.name))}</span><b>${huf(preQty[it.k] * it.p)} Ft</b></div>`).join('') +
    `<button type="button" class="linkish" data-close>${esc(T('preEdit'))}</button>`;
  const row = (k, v) => `<div><span>${esc(k)}</span><span>${v}</span></div>`;
  $('preSum').innerHTML = row(T('preFood'), huf(t.food) + ' Ft') + (t.pack ? row(T('preBoxes', { n: t.n }), huf(t.pack) + ' Ft') : '') +
    (preMode === 'kiszallitas' ? row(T('preFee'), t.fee === null ? '–' : huf(t.fee) + ' Ft') : '') +
    `<div class="tot"><span>${esc(T('preTotal'))}</span><span>${huf(t.total)} Ft</span></div>`;
  $('preSend').textContent = T('preSend', { p: huf(t.total) });
  $('preNote').textContent = T(preMode === 'helyben' ? 'prePayDine' : preMode === 'elvitel' ? 'prePayTake' : 'prePayDel') + ' ' + T('preConfirm');
}
function openPre() {
  if (!PRE || !preTotals().n) return;
  if (preBuilt !== lang || !$('preForm')) buildPreDlg();
  const f = $('preForm'), t = preTotals();
  if (!f.elements.date.value) f.elements.date.value = preMinDate();
  if (!+f.elements.guests.value && t.mains) f.elements.guests.value = t.mains;
  syncPre(); $('preErr').textContent = '';
  openModal($('preDlg')); track('ev', { n: 'pre_open' });
}
$('preDlg').addEventListener('click', e => {
  const t = tgt(e); if (!t) return;
  const m = t.closest('[data-pm]'), pp = t.closest('[data-pp]');
  if (m) { preMode = m.dataset.pm; syncPre(); }
  else if (pp) { prePay = pp.dataset.pp; syncPre(); }
});
$('preDlg').addEventListener('change', e => { if (tgt(e)?.name === 'city') syncPre(); });
$('preDlg').addEventListener('input', e => tgt(e)?.closest('.f')?.classList.remove('bad'));
$('preDlg').addEventListener('submit', async e => {
  e.preventDefault();
  const f = $('preForm'), v = Object.fromEntries(new FormData(f)), err = $('preErr');
  const bad = (name, msg) => { const el = f.elements[name]; el.closest('.f')?.classList.add('bad'); el.focus(); err.textContent = msg; };
  err.textContent = '';
  const min = preMinDate();
  if (!v.date || v.date < min) return bad('date', T('preErrDate', { date: fromDate(min) }));
  if (!v.time || v.time < '09:30' || v.time > '21:30') return bad('time', T('preErrTime'));
  if (preMode === 'helyben' && !(+v.guests >= 1 && +v.guests <= 200)) return bad('guests', T('preErrGuests'));
  if (preMode === 'kiszallitas' && !v.city) return bad('city', T('preErrTown'));
  if (preMode === 'kiszallitas' && !v.street.trim()) return bad('street', T('preErrStreet'));
  if (!v.name.trim()) return bad('name', T('errName'));
  if (v.phone.replace(/\D/g, '').length < 6) return bad('phone', T('preErrPhone'));
  if (v.email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v.email.trim())) return bad('email', T('errEmail'));
  const btn = $('preSend'); btn.disabled = true; btn.textContent = T('preSending');
  const items = {}; for (const k in preQty) if (preQty[k]) items[k] = preQty[k];
  try {
    const r = await fetch('/api/public/preorder', { method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ items, mode: preMode, date: v.date, time: v.time, guests: +v.guests || 0, city: preMode === 'kiszallitas' ? v.city : '', street: preMode === 'kiszallitas' ? v.street : '',
        name: v.name, phone: v.phone, email: v.email, note: v.note, payment: prePay, lang, website: v.website }) });
    const d = await r.json().catch(() => ({}));
    if (!r.ok || !d.ok) { btn.disabled = false; syncPre(); err.textContent = (lang === 'hu' && d.error) || (r.status >= 500 ? T('preErrNet') : T('preErrCheck')); return; }
    track('ev', { n: 'pre_sent', v: preMode });
    const when = fmtDay(v.date, { month: 'long', day: 'numeric', weekday: 'long' }) + ', ' + v.time;
    $('preBody').innerHTML = `<div class="pre-done"><div class="ic">${SVG_CHECK}</div><h3>${esc(T('preDone'))}</h3><p>${esc(T(preMode === 'helyben' ? 'preDine' : preMode === 'elvitel' ? 'preTake' : 'preDel'))} · ${esc(when)}</p><p>${esc(T('preDoneText'))}</p><button type="button" class="btn btn-red btn-lg" data-close>${esc(T('preClose'))}</button></div>`;
    preQty = {}; preBuilt = false; renderPre();
  } catch (x) { btn.disabled = false; syncPre(); err.textContent = T('preErrNet'); }
});
const SVG_CHECK = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';
function weekRange(m) {
  try { return new Intl.DateTimeFormat(LOC(), { month: 'long', day: 'numeric' }).formatRange(isoDay(m.from), isoDay(m.to)); }
  catch (e) { return fmtDay(m.from, { month: 'long', day: 'numeric' }) + ' – ' + fmtDay(m.to, { month: 'long', day: 'numeric' }); }
}
function renderWeekly() {
  const m = OFF && OFF.weekly, el = $('offWeekly');
  el.hidden = !m;
  if (!m) return;
  if (!wkDay || !m.days.some(d => d.date === wkDay)) wkDay = (m.days.find(d => d.date === OFF.today) || m.days[0]).date;
  const d = m.days.find(x => x.date === wkDay);
  if (wkSoup >= d.soups.length) wkSoup = 0;
  if (wkMain >= d.mains.length) wkMain = 0;
  const letter = i => String.fromCharCode(65 + i);
  const price = (n, p, sub) => `<button class="wk-price" data-courses="${n}" aria-pressed="${wkCourses === n}"><small class="k">${esc(T(n === 2 ? 'weeklyTwo' : 'weeklyThree'))}</small><b>${huf(p)} Ft</b><small>${esc(T(sub))}</small></button>`;
  const opt = (name, i, mk, txt) => `<label class="wk-opt"><input type="radio" name="${name}" value="${i}"${(name === 'wkSoup' ? wkSoup : wkMain) === i ? ' checked' : ''}><span class="mk">${mk}</span><span>${esc(txt)}</span></label>`;
  const ttl = `<div><h3>${esc(T(m.upcoming ? 'weeklyNext' : 'weeklyTitle'))}</h3><div class="dates">${esc(weekRange(m))}</div></div>`;
  // ünnepi díszkép (ha a hétnek van): a cím a kép közepére kerül
  const art = m.img ? `<div class="wk-art"><picture><source media="(max-width:760px)" srcset="/img/${esc(m.img)}-m.webp"><img src="/img/${esc(m.img)}.webp" alt="" width="1600" height="300" decoding="async"></picture><div class="wk-art-t">${ttl}</div></div>` : '';
  el.classList.toggle('has-art', !!m.img);
  el.innerHTML = `${art}<div class="wk-head">${m.img ? '' : ttl}
    <div class="wk-prices" role="group">${price(2, m.two, 'weeklyTwoSub')}${price(3, m.three, 'weeklyThreeSub')}</div></div>${wkStar(d)}
    <div class="wk-days" role="tablist">${m.days.map(x => `<button class="wk-day" role="tab" data-day="${x.date}" aria-selected="${x.date === wkDay}">${esc(fmtDay(x.date, { weekday: 'long' }))}<small>${esc(isoDay(x.date).toLocaleDateString(LOC(), { month: 'short', day: 'numeric' }))}</small>${x.date === OFF.today ? `<small class="today">${esc(T('weeklyToday'))}</small>` : ''}</button>`).join('')}</div>
    <div class="wk-cols${wkSwap ? ' swap' : ''}" role="tabpanel" style="--dir:${wkSwap * 14}px">
      <fieldset class="wk-col" style="border:0;padding:0;margin:0"><legend><h4>${esc(T('weeklySoups'))}</h4></legend>${d.soups.map((s, i) => opt('wkSoup', i, '•', L10(s))).join('')}</fieldset>
      <fieldset class="wk-col" style="border:0;padding:0;margin:0"><legend><h4>${esc(T('weeklyMains'))}</h4></legend>${d.mains.map((s, i) => opt('wkMain', i, letter(i), L10(s))).join('')}</fieldset>
    </div>
    ${d.dessert ? `<p class="wk-dessert${wkCourses === 3 ? ' on' : ''}"><span class="k">${esc(T('weeklyDessert'))}</span><span>${esc(L10(d.dessert))}</span></p>` : ''}
    <div class="wk-foot">${wkFoot(m, d)}</div>`;
  if ($('wkOrder')) $('wkOrder').href = quickHref(weeklyText(m, d));
  // keskeny telefonon a kiválasztott nap ne lógjon ki a sorból
  const tabs = el.querySelector('.wk-days'), on = tabs && tabs.querySelector('[aria-selected="true"]');
  if (on) tabs.scrollLeft = on.offsetLeft - tabs.offsetLeft - (tabs.clientWidth - on.offsetWidth) / 2;
  wkSwap = 0;
}
// Napi ajánlat: hétköznap 9:00–14:00 rendelhető, mindig az aznapi. 9:00 és 11:00 között előrendelés,
// ilyenkor Zalaszentgrótra, Zalaudvarnokra és Zalaszentlászlóra nincs szállítási díj (a rendeléskezelő
// ellenőrzi és számolja; itt csak megmutatjuk). Az idő a szerver budapesti órájából jön.
const DAILY = { from: 9 * 60, free: 11 * 60, to: 14 * 60 };
const nowMin = () => (OFF && OFF.now_min != null) ? OFF.now_min + Math.floor((Date.now() - (OFF._t || Date.now())) / 60000) : 12 * 60;
function dailyState() { if (M && M.closed_today) return 'closed'; const n = nowMin(); return n < DAILY.from ? 'before' : n < DAILY.free ? 'pre' : n < DAILY.to ? 'open' : 'closed'; }
// az ingyenes kiszállítás sávja: ma 11 óráig, illetve a következő napoknál látszik
const wkStar = d => (d.date === OFF.today ? /before|pre/.test(dailyState()) : d.date > OFF.today) ? `<p class="wk-star"><b>9–11</b><span>${esc(T('wkFreeB'))}<small>Zalaszentgrót, Zalaudvarnok, Zalaszentlászló</small></span></p>` : '';
// a nyitó rész első sora hétköznap 14 óráig: a mai napi ajánlat
const NAP_ICON = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 11h18a9 9 0 0 1-6 8.5V21H9v-1.5A9 9 0 0 1 3 11Z"/><path d="M8 7.5c0-1.5 1.5-1.5 1.5-3M13 7.5c0-1.5 1.5-1.5 1.5-3"/></svg>';
function renderHeroNap() {
  const m = OFF && OFF.weekly, st = dailyState(), hp = $('heroNap');
  hp.hidden = !!SUBPAGE || !m || st === 'closed' || !m.days.some(d => d.date === OFF.today);
  if (hp.hidden) return;
  hp.dataset.when = OFF.today;
  hp.innerHTML = `<span class="gi">${NAP_ICON}</span><span><b>${esc(T('heroNap', { p: huf(m.two) }))}</b><small>${esc(T(st === 'open' ? 'heroNapOpen' : 'heroNapFree'))}</small></span><span class="go">›</span>`;
}
$('heroNap').addEventListener('click', e => { e.preventDefault(); track('ev', { n: 'weekly_hero' }); toNapi(true); });
// #napi (nyitó rész, /heti link, rendelőoldal): egyenesen a napi ajánlat kártyájára; ha épp nincs, az ajánlatokhoz
function toNapi(smooth) { const el = $('offWeekly'); (el.hidden ? $('ajanlat') : el).scrollIntoView({ behavior: smooth && !reduced ? 'smooth' : 'auto', block: 'start' }); }
addEventListener('hashchange', () => { if (location.hash === '#napi') toNapi(true); });
function wkFoot(m, d) {
  const price = huf(wkCourses === 3 ? m.three : m.two);
  if (d.date === OFF.today) {
    const st = dailyState();
    if (st === 'pre' || st === 'open') return `<p>${esc(T('weeklyHint'))}</p><a class="btn btn-red btn-lg" id="wkOrder" href="#">${esc(T(st === 'pre' ? 'weeklyPre' : 'weeklyOrder'))} · ${price} Ft</a>`;
    if (st === 'before') return `<p>${esc(T('weeklyRule'))}</p><span class="btn btn-lg wk-later" aria-disabled="true">${esc(T('weeklyLater'))}</span>`;
    return `<p>${esc(T('weeklyRule'))}</p><span class="btn btn-lg wk-later" aria-disabled="true">${esc(T('weeklyClosed'))}</span>`;
  }
  const day = isoDay(d.date).toLocaleDateString(LOC(), { weekday: 'long' });
  const past = d.date < OFF.today;
  return `<p>${esc(T('weeklyRule'))}</p><span class="btn btn-lg wk-later" aria-disabled="true">${esc(past ? T('weeklyPast') : T('weeklyOnDay', { day }))}</span>`;
}
// percenként: ha közben 9:00, 11:00 vagy 14:00 lett, frissítjük a gombot
let lastDaily = null;
setInterval(() => { if (!OFF || !OFF.weekly) return; const s = dailyState(); if (lastDaily !== null && s !== lastDaily) { renderWeekly(); renderHeroNap(); } lastDaily = s; }, 30000);
function weeklyText(m, d) {
  const three = wkCourses === 3;
  const dd = isoDay(d.date);
  return 'Napi ajánlat – ' + dd.toLocaleDateString('hu-HU', { weekday: 'long' }) + ' (' + dd.toLocaleDateString('hu-HU', { month: 'short', day: 'numeric' }) + '), ' +
    (three ? 'háromfogásos (' + huf(m.three) + ' Ft)' : 'kétfogásos (' + huf(m.two) + ' Ft)') +
    '\nLeves: ' + d.soups[wkSoup].hu + '\nFőétel: ' + String.fromCharCode(65 + wkMain) + ') ' + d.mains[wkMain].hu +
    (three ? '\nDesszert: ' + (d.dessert ? d.dessert.hu : 'a háromfogásos menü desszertje') : '');
}
$('offWeekly').addEventListener('click', e => {
  const t = tgt(e); if (!t) return;
  const dayB = t.closest('[data-day]'), pr = t.closest('[data-courses]');
  if (dayB) { wkSwap = dayB.dataset.day > wkDay ? 1 : dayB.dataset.day < wkDay ? -1 : 0; wkDay = dayB.dataset.day; wkSoup = 0; wkMain = 0; renderWeekly(); $('offWeekly').querySelector(`[data-day="${wkDay}"]`)?.focus(); }
  else if (pr) { wkCourses = +pr.dataset.courses; renderWeekly(); }
  else if (t.closest('#wkOrder')) track('ev', { n: 'weekly_order' });
});
$('offWeekly').addEventListener('change', e => {
  const t = tgt(e); if (!t || t.type !== 'radio') return;
  if (t.name === 'wkSoup') wkSoup = +t.value; else wkMain = +t.value;
  const m = OFF.weekly; if ($('wkOrder')) $('wkOrder').href = quickHref(weeklyText(m, m.days.find(x => x.date === wkDay)));
});
$('offWeekend').addEventListener('click', e => { if (tgt(e)?.closest('a')) track('ev', { n: 'weekend_order' }); });

async function loadMenu() {
  try {
    const [m, tr, dr] = await Promise.all([
      early('/api/menu').then(r => { if (!r.ok) throw 0; return r.json(); }),
      fetch('/data/menu-i18n.json').then(r => r.json()).catch(() => ({ sections:{}, items:{} })),
      fetch('/data/drinks.json').then(r => r.json()).catch(() => [])
    ]);
    if (!m.sections) throw 0;
    M = m; TR = tr; DR = dr;
    $('kocsonya').hidden = !M.sections.some(s => s.id === 'kocsonya'); // csak ha a rendeléskezelőben be van kapcsolva (nem fogyott el)
  } catch (e) { $('food').innerHTML = `<p class="empty">${esc(T('menuError'))}</p>`; return; }
  renderChips(); renderFood(); renderDrinks(); renderFees(); renderFacts(); renderStatus(); buildWheelFilters();
  if (location.hash === '#burgerek') setTimeout(openBurgers, 300);
  const opts = [...M.fees].sort((a, b) => a.name.localeCompare(b.name, 'hu')).map(f => `<option value="${esc(f.name)}">`).join(''); $('towns').innerHTML = opts;
}

function renderChips() {
  const chips = $('chips');
  if (tab === 'drinks') { chips.innerHTML = DR.map(s => `<button class="chip" data-go="d-${s.id}">${esc(s[lang] || s.hu)}</button>`).join(''); }
  else if (M) chips.innerHTML = M.sections.map(s => `<button class="chip${hasNew(s) ? ' chip-new' : ''}" data-go="s-${s.id}">${esc(trSecShort(s))}${hasNew(s) ? `<span class="cn">${esc(T('bNew'))}</span>` : ''}</button>`).join('');
}
function goSection(go) {
  if (go.startsWith('s-')) secFood = go.slice(2); else secDrink = go.slice(2);
  $('q').value = '';
  tab === 'food' ? renderFood() : renderDrinks();
  const t = $('etlap').querySelector('.chips-bar'), y = t.getBoundingClientRect().top + scrollY - top.offsetHeight;
  if (scrollY > y) scrollTo({ top: y, behavior: reduced ? 'auto' : 'smooth' });
}
$('chips').addEventListener('click', e => { const b = tgt(e)?.closest('[data-go]'); if (b) goSection(b.dataset.go); });
$('etlap').addEventListener('click', e => { const b = tgt(e)?.closest('.pager [data-go]'); if (b) goSection(b.dataset.go); });

function itemHTML(it, i = 0) {
  const st = ` style="--i:${Math.min(i, 14)}"`;
  const { name, desc } = trItem(it);
  const vs = variants(it), paused = M && M.open === false;
  const al = it.alg ? `<div class="al">${esc(T('allergens'))}: ${it.alg.split(/\s*,\s*/).map(n => `<button data-alg="${esc(n)}">${esc(n)}</button>`).join(', ')}</div>` : '';
  const ds = desc ? `<div class="ds">${esc(desc)}</div>` : '';
  const sup = it.alg ? `<span class="als">${it.alg.split(/\s*,\s*/).map(n => `<button data-alg="${esc(n)}" aria-label="${esc(T('allergens'))} ${esc(n)}">${esc(n)}</button>`).join('')}</span>` : '';
  const bdg = it.badge ? `<span class="new-b">${esc(T(it.badge === 'recipe' ? 'bRecipe' : 'bNew'))}</span>` : '';
  // ételfotó (illusztráció): kicsi a sorban, koppintásra nagyban
  const hp = it.img ? ' has-ph' : '', ph = it.img ? `<button class="ph" data-ph="${esc(it.img)}" data-nm="${esc(name)}" aria-label="${esc(T('photoOf', { n: name }))}"><img src="/img/etel/${esc(it.img)}-s.webp" alt="" width="132" height="132" loading="lazy" decoding="async"></button>` : '';
  if (vs.length > 1 && vs.every(v => v.label.includes(' · '))) {
    // burgerek: sorban a hús (sertés / marha / csirke / vega), oszlopban a box (hasábbal + szósszal) vagy csak a burger
    const part = { 'Sertés': 'mPork', 'Marha': 'mBeef', 'Csirke': 'mChicken', 'Vega': 'mVeg', 'Box': 'gBox', 'Csak burger': 'gOnly' };
    const tp = x => part[x] ? T(part[x]) : x;
    const rows = [...new Set(vs.map(v => v.label.split(' · ')[0]))], cols = [...new Set(vs.map(v => v.label.split(' · ')[1]))];
    const cell = (r, c) => {
      const v = vs.find(x => x.label === r + ' · ' + c); if (!v) return '<span></span>';
      return paused ? `<span class="var gp"><b>${huf(v.price)} Ft</b></span>`
        : `<a class="var gp add-v" href="${orderHref(it.id, v.label)}" aria-label="${esc(T('addToCart', { n: `${name} (${tp(r)}, ${tp(c)})` }))}"><b>${huf(v.price)} Ft</b>${plus}</a>`;
    };
    const sub = { 'Marha': 'mBeefSub', 'Sertés': 'mPorkSub' };
    const rowL = r => `${esc(tp(r))}${sub[r] ? `<small>${esc(T(sub[r]))}</small>` : ''}`;
    const head = c => c === 'Box' ? `${esc(T('gBox'))}<small>${esc(T('gBoxSub'))}</small>` : esc(tp(c));
    const grid = `<div class="pgrid" style="--c:${cols.length}"><span></span>${cols.map(c => `<span class="gh">${head(c)}</span>`).join('')}${rows.map(r => `<span class="gr">${rowL(r)}</span>${cols.map(c => cell(r, c)).join('')}`).join('')}</div>`;
    return `<div class="mi mv${it.badge ? ' is-new' : ''}${hp}" id="i-${esc(it.id)}"${st}>${ph}<div class="nm"><span>${esc(name)}${bdg}${sup}</span></div>${ds}${grid}${al}</div>`;
  }
  if (vs.length > 1) {
    const pills = vs.map(v => paused
      ? `<span class="var">${esc(trVar(v.label))} <b>${huf(v.price)} Ft</b></span>`
      : `<a class="var add-v" href="${orderHref(it.id, v.label)}" aria-label="${esc(T('addToCart', { n: name + ' ' + trVar(v.label) }))}">${esc(trVar(v.label))} <b>${huf(v.price)} Ft</b>${plus}</a>`).join('');
    return `<div class="mi mv${hp}" id="i-${esc(it.id)}"${st}>${ph}<div class="nm"><span>${esc(name)}${sup}</span></div>${ds}<div class="vars">${pills}</div>${al}</div>`;
  }
  const btn = paused ? '' : `<a class="add" href="${orderHref(it.id, vs[0].label)}" aria-label="${esc(T('addToCart', { n: name }))}">${plus}</a>`;
  return `<div class="mi${hp}" id="i-${esc(it.id)}"${st}>${ph}<div class="nm"><span>${esc(name)}${sup}</span></div><div class="pr">${huf(vs[0].price)} Ft ${btn}</div>${ds}${al}</div>`;
}
let secFood = null, secDrink = null;
function pager(list, cur, nameOf, prefix) {
  const i = list.findIndex(x => x.id === cur), nx = list[i + 1], pv = list[i - 1];
  return `<div class="pager">${pv ? `<button class="btn btn-ghost" data-go="${prefix}${pv.id}"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m15 18-6-6 6-6"/></svg>${esc(nameOf(pv))}</button>` : '<span></span>'}${nx ? `<button class="btn btn-ghost" data-go="${prefix}${nx.id}">${esc(nameOf(nx))}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 18 6-6-6-6"/></svg></button>` : ''}</div>`;
}
// Új burgerek kiemelése: amíg a burgerek között van „új” címkés étel,
// az étlapon a Burgerek fül „Új” jelet és egy fotós szalagot kap. A címkék levételével magától eltűnik.
const hasNew = s => s.items.some(it => it.badge);
const minPrice = s => Math.min(...s.items.flatMap(it => variants(it).map(v => v.price)));
function newBanner(s) {
  return `<div class="nb-ban"><img src="/img/burger-uj.webp" alt="" width="320" height="239" loading="lazy" decoding="async"><div class="tx"><span class="k">${esc(T('nbKick'))}</span><b>${esc(T('nbTitle'))}</b><ul><li>${esc(T('nbBeef'))}</li><li>${esc(T('nbPork'))}</li><li>${esc(T('nbOnly'))}</li></ul><span class="fr">${esc(T('nbFrom', { p: huf(minPrice(s)) }))}</span></div></div>`;
}
function openBurgers() {
  if (!M || !M.sections.some(x => x.id === 'burger-boxok')) return;
  if (tab !== 'food') { const b = document.querySelector('[data-tab="food"]'); if (b) b.click(); }
  secFood = 'burger-boxok'; $('q').value = ''; renderFood();
  const t = $('etlap').querySelector('.chips-bar') || $('etlap'), y = t.getBoundingClientRect().top + scrollY - top.offsetHeight;
  scrollTo({ top: y, behavior: reduced ? 'auto' : 'smooth' });
}
addEventListener('hashchange', () => { if (location.hash === '#burgerek') openBurgers(); });
function renderFood() {
  if (!M) return;
  const q = norm($('q').value.trim());
  if (!secFood || !M.sections.some(s => s.id === secFood)) secFood = M.sections[0].id;
  let html = '', n = 0;
  for (const s of M.sections) {
    if (!q && s.id !== secFood) continue;
    const items = s.items.filter(it => { if (!q) return true; const t = trItem(it); return norm(t.name + ' ' + t.desc + ' ' + it.name + ' ' + (it.desc || '')).includes(q); });
    if (!items.length) continue; n += items.length;
    const ban = !q && hasNew(s) ? newBanner(s) : '';
    html += `<div class="msec${q ? '' : ' one'}" id="s-${esc(s.id)}"><h3>${esc(trSec(s))}</h3>${ban}<div class="items">${items.map((it, i) => itemHTML(it, i)).join('')}</div></div>`;
  }
  if (!q) html += pager(M.sections, secFood, trSecShort, 's-');
  $('food').innerHTML = n ? html : `<p class="empty">${esc(T('noResults', { q: $('q').value.trim() }))}</p>`;
  markChips();
}
function renderDrinks() {
  if (!DR.length) return;
  const q = norm($('q').value.trim());
  if (!secDrink) secDrink = DR[0].id;
  const L = o => (o && (o[lang] || o.hu)) || '';
  let html = `<p class="drink-note">${esc(T('drinksNote'))}</p>`, n = 0;
  for (const s of DR) {
    if (!q && s.id !== secDrink) continue;
    const items = s.items.filter(it => !q || norm((it[lang] || it.hu) + ' ' + it.hu + ' ' + L(it.sub)).includes(q));
    if (!items.length) continue; n += items.length;
    html += `<div class="msec${q ? '' : ' one'}" id="d-${s.id}"><h3>${esc(s[lang] || s.hu)}</h3>${s.note ? `<p class="note">${esc(L(s.note))}</p>` : ''}<div class="items">` +
      items.map(it => { const pr = (lang === 'en' && it.priceEn) || (lang === 'de' && it.priceDe) || it.price; return `<div class="mi"><div class="nm">${esc(it[lang] || it.hu)}</div><div class="pr">${esc(pr.replace(/\d{4,}/g, m => huf(m)))} Ft</div>${it.sub ? `<div class="ds">${esc(L(it.sub))}</div>` : ''}</div>`; }).join('') + '</div></div>';
  }
  if (!q) html += pager(DR, secDrink, s => s[lang] || s.hu, 'd-');
  $('drinks').innerHTML = n ? html : `<p class="empty">${esc(T('noResults', { q: $('q').value.trim() }))}</p>`;
  markChips();
}
function markChips() {
  const q = $('q').value.trim(), cur = tab === 'food' ? 's-' + secFood : 'd-' + secDrink;
  $$('#chips .chip').forEach(c => { const on = !q && c.dataset.go === cur; c.classList.toggle('on', on); if (on) { const ch = $('chips'); ch.scrollTo({ left: c.offsetLeft - ch.clientWidth / 2 + c.offsetWidth / 2, behavior: reduced ? 'auto' : 'smooth' }); } });
}
let qT; $('q').addEventListener('input', () => { clearTimeout(qT); qT = setTimeout(() => tab === 'food' ? renderFood() : renderDrinks(), 120); });
$$('[data-tab]').forEach(b => b.addEventListener('click', () => {
  tab = b.dataset.tab;
  $$('[data-tab]').forEach(x => x.setAttribute('aria-selected', String(x === b)));
  $('food').hidden = tab !== 'food'; $('drinks').hidden = tab !== 'drinks';
  $('wheelBtn').hidden = tab !== 'food';
  renderChips(); tab === 'food' ? renderFood() : renderDrinks();
}));
// ragadós kategóriasáv árnyéka
const chipsBar = $('chipsBar');
new IntersectionObserver(([e]) => chipsBar.classList.toggle('stuck', e.intersectionRatio < 1), { rootMargin: `-${top.offsetHeight + 1}px 0px 0px 0px`, threshold: [1] }).observe(chipsBar);

// kosárba gomb: rövid visszajelzés, aztán megyünk a rendelési oldalra
document.addEventListener('click', e => {
  const a = tgt(e)?.closest('a.add, a.add-v'); if (!a) return;
  e.preventDefault(); toast(T('added'));
  try { track('ev', { n: 'add', v: new URL(a.href, location.href).searchParams.get('add') }); } catch (er) {}
  a.closest('.mi')?.classList.add('hit');
  setTimeout(() => { location.href = a.href; }, flyToCart(a));
});

/* ---------------------------------------------------------------- allergének */
function renderAlg(hl) { $('algList').innerHTML = T('alg').map((a, i) => `<li class="${hl && hl.includes(String(i + 1)) ? 'hl' : ''}">${esc(a)}</li>`).join(''); }
$('algBtn').addEventListener('click', () => { renderAlg(); openModal($('alg')); });
document.addEventListener('click', e => {
  const b = tgt(e)?.closest('[data-alg]'); if (!b) return;
  const all = [...b.parentElement.querySelectorAll('[data-alg]')].map(x => x.dataset.alg);
  e.preventDefault();
  renderAlg(all); openModal($('alg')); track('ev', { n: 'alg' });
});

/* ---------------------------------------------------------------- modális ablakok */
$$('dialog').forEach(d => {
  d.addEventListener('click', e => { if (e.target === d || tgt(e)?.closest('[data-close]')) d.close(); });
  d.addEventListener('close', () => { document.body.style.overflow = ''; });
});
const openModal = d => { d.showModal(); document.body.style.overflow = 'hidden'; };

/* ---------------------------------------------------------------- Mit egyek ma? */
const WHEEL_SKIP = ['koretek', 'savanyusagok', 'szoszok-es-martogatosok', 'burger-extrak-es-udito'];
let wheelSec = 'all', spinning = false, spins = 0;
function wheelPool() {
  if (!M) return [];
  return M.sections.filter(s => !WHEEL_SKIP.includes(s.id) && (wheelSec === 'all' || s.id === wheelSec)).flatMap(s => s.items);
}
function buildWheelFilters() {
  if (!M) return;
  const secs = M.sections.filter(s => !WHEEL_SKIP.includes(s.id));
  $('wheelFilters').innerHTML = `<button class="chip${wheelSec === 'all' ? ' on' : ''}" data-ws="all">${esc(T('all'))}</button>` + secs.map(s => `<button class="chip${wheelSec === s.id ? ' on' : ''}" data-ws="${s.id}">${esc(trSecShort(s))}</button>`).join('');
}
$('wheelFilters').addEventListener('click', e => { const b = tgt(e)?.closest('[data-ws]'); if (!b || spinning) return; wheelSec = b.dataset.ws; buildWheelFilters(); });
$('wheelBtn').addEventListener('click', () => {
  buildWheelFilters(); $('reelName').textContent = '?'; $('reelName').className = 'reel-name'; $('reelMeta').textContent = '';
  $('wheelOrder').hidden = true; $('spin').textContent = T('spin'); openModal($('wheel'));
});
$('spin').addEventListener('click', () => {
  const pool = wheelPool(); if (!pool.length || spinning) return;
  spinning = true; $('wheelOrder').hidden = true; $('reelMeta').textContent = '';
  const pick = pool[Math.floor(Math.random() * pool.length)];
  const name = $('reelName');
  // frequency decay: az első pörgetés a teljes műsor, a következők egyre rövidebbek
  let i = 0; const steps = reduced ? 1 : [26, 18, 12][Math.min(spins, 2)], slow = [320, 220, 150][Math.min(spins, 2)]; spins++;
  const step = () => {
    i++;
    const it = i >= steps ? pick : pool[Math.floor(Math.random() * pool.length)];
    name.textContent = trItem(it).name;
    name.className = 'reel-name'; void name.offsetWidth;
    if (i < steps) { name.classList.add('tick'); setTimeout(step, 45 + Math.pow(i / steps, 3) * slow); }
    else {
      name.classList.add('landed'); spinning = false;
      const vs = variants(pick), t = trItem(pick);
      $('reelMeta').textContent = [vs.map(v => (v.label ? v.label + ' ' : '') + huf(v.price) + ' Ft').join(' · '), t.desc].filter(Boolean).join(' — ');
      const o = $('wheelOrder'); o.href = orderHref(pick.id, vs[0].label); o.hidden = M.open === false; o.dataset.id = pick.id;
      $('spin').textContent = T('spinAgain');
      const r = $('reel').getBoundingClientRect(); burst(r.left + r.width / 2, r.top - 10, 8);
    }
  };
  step();
});

/* ---------------------------------------------------------------- kiszállítás */
function renderFacts() {
  if (!M || !M.fees || !M.fees.length) return;
  const n = M.fees.length;
  $('heroDelivery').textContent = T('heroDeliveryN', { n });
}
function renderFees() {
  if (!M) return;
  const fees = [...M.fees].sort((a, b) => a.name.localeCompare(b.name, 'hu'));
  $('feeTable').innerHTML = fees.map(f => `<div class="fee-row"><span>${esc(f.name)}</span><b>${huf(f.fee)} Ft</b></div>`).join('');
}
const van = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7h11v9H3zM14 10h4l3 3v3h-7"/><circle cx="7" cy="17.5" r="1.6"/><circle cx="17" cy="17.5" r="1.6"/></svg>';
let lastTown = '';
// Irányítószámok (Magyar Posta / GeoNames): egy számhoz több település is tartozhat. Csak azok számítanak,
// amelyek a kiszállítási listán is szerepelnek.
const SZG = ['Zalaszentgrót', 'Kisszentgrót', 'Tüskeszentpéter', 'Csáford', 'Zalakoppány', 'Zalaudvarnok', 'Aranyod'];
const POST = {
  '8341': ['Szalapa', 'Kisvásárhely', 'Mihályfa'], '8342': ['Óhíd'], '8353': ['Vindornyalak'], '8354': ['Karmacs', 'Vindornyafok', 'Zalaköveskút'],
  '8355': ['Vindornyaszőlős'], '8356': ['Kisgörbő', 'Nagygörbő'], '8357': ['Döbröce', 'Sümegcsehi'], '8371': ['Nemesbük'], '8393': ['Szentgyörgyvár'],
  '8395': ['Felsőpáhok'], '8741': ['Bókaháza'], '8782': ['Zalacsány', 'Tilaj', 'Ligetfalva'], '8784': ['Kehidakustány'], '8785': ['Zalakoppány', 'Kallósd'],
  '8788': ['Zalaszentlászló', 'Sénye'], '8789': ['Zalaudvarnok'], '8790': SZG, '8792': ['Zalavég'], '8793': ['Tekenye'], '8795': SZG, '8796': ['Türje'],
  '8797': ['Batyk'], '8798': ['Zalabér'], '8799': ['Dötk', 'Pakod'], '8932': ['Pókaszepetk'], '9831': ['Bérbaltavár']
};
// elgépelés: Damerau–Levenshtein távolság
function dist(a, b) {
  const m = a.length, n = b.length, d = Array.from({ length: m + 1 }, (_, i) => [i, ...Array(n).fill(0)]);
  for (let j = 1; j <= n; j++) d[0][j] = j;
  for (let i = 1; i <= m; i++) for (let j = 1; j <= n; j++) {
    const c = a[i - 1] === b[j - 1] ? 0 : 1;
    d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + c);
    if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) d[i][j] = Math.min(d[i][j], d[i - 2][j - 2] + 1);
  }
  return d[m][n];
}
// a beírt szövegből a lehetséges települések (pontos → eleje → benne van → elgépelt)
function townMatches(raw) {
  const code = (raw.match(/\b(\d{4})\b/) || [])[1];
  const q = norm(raw.replace(/\d+/g, ' ').replace(/[.,;:/()-]+/g, ' ')).replace(/\s+/g, ' ').trim();
  // „szentgrót”, „udvarnok”, „koppány”: a „Zala-” előtag nélkül is megtaláljuk
  const fees = M.fees, nm = f => norm(f.name), sh = f => { const n = nm(f); return n.startsWith('zala') && n.length >= 8 ? n.slice(4) : n; };
  const byCode = code ? (POST[code] || []).map(n => fees.find(f => f.name === n)).filter(Boolean) : [];
  if (q.length >= 2) {
    const exact = fees.filter(f => nm(f) === q || sh(f) === q); if (exact.length) return { list: exact, sure: exact.length === 1 };
    const starts = fees.filter(f => nm(f).startsWith(q) || (q.length >= 3 && sh(f).startsWith(q)));
    if (starts.length) { const inCode = byCode.length ? starts.filter(f => byCode.includes(f)) : []; return { list: inCode.length ? inCode : starts, sure: starts.length === 1, partial: starts.length > 1 }; }
    const inside = fees.filter(f => (nm(f).length >= 4 && q.includes(nm(f))) || (sh(f) !== nm(f) && sh(f).length >= 5 && (' ' + q + ' ').includes(' ' + sh(f) + ' '))); if (inside.length) return { list: inside, sure: inside.length === 1 };
    if (q.length >= 4) {
      const tol = q.length >= 8 ? 2 : 1;
      const sc = fees.map(f => { let d = 99; for (const n of new Set([nm(f), sh(f)])) d = Math.min(d, dist(q, n), q.length < n.length ? dist(q, n.slice(0, q.length)) : 99); return { f, d }; }).filter(x => x.d <= tol).sort((a, b) => a.d - b.d);
      if (sc.length) { const best = sc.filter(x => x.d === sc[0].d).map(x => x.f); return { list: best, sure: best.length === 1, guess: true }; }
    }
  }
  if (byCode.length) return { list: byCode, sure: byCode.length === 1 };
  return { list: [], sure: false, known: !!code || q.length >= 3 };
}
function townYes(f) {
  if (lastTown === f.name + lang) return; lastTown = f.name + lang;
  track('ev', { n: 'town', v: f.name, ok: true });
  $('delResult').innerHTML = `<div class="del-card yes"><span class="van">${van}</span><div class="tx"><b>${esc(T('delYes'))}</b><div class="fee">${esc(f.name)}: ${esc(T('delFee', { fee: huf(f.fee) }))}</div></div>${M.open === false ? '' : `<a class="btn btn-red" href="/rendeles?city=${encodeURIComponent(f.name)}">${esc(T('delOrder'))}</a>`}</div>`;
}
function checkTown() {
  if (!M) return;
  const raw = $('town').value.trim(), out = $('delResult');
  if (norm(raw).replace(/\s/g, '').length < 2) { out.innerHTML = ''; lastTown = ''; return; }
  const r = townMatches(raw);
  if (r.sure) return townYes(r.list[0]);
  if (r.list.length > 1 && !r.partial) {
    const k = '?' + r.list.map(f => f.name).join() + lang; if (lastTown === k) return; lastTown = k;
    out.innerHTML = `<div class="del-card pick"><div class="tx"><b>${esc(T('delPick'))}</b><div class="town-pick">${r.list.map(f => `<button type="button" class="chip" data-town="${esc(f.name)}">${esc(f.name)}</button>`).join('')}</div></div></div>`;
    return;
  }
  if (!r.list.length && r.known) {
    const q = norm(raw); if (lastTown === '!' + q + lang) return; lastTown = '!' + q + lang;
    clearTimeout(checkTown.t); checkTown.t = setTimeout(() => { if ($('town').value.trim() === raw) track('ev', { n: 'town', v: raw, ok: false }); }, 1500);
    out.innerHTML = `<div class="del-card no"><div class="tx"><b>${esc(T('delNo'))}</b><div class="fee">${esc(T('delNoSub'))}</div></div><a class="btn btn-ghost" href="tel:+36203395099">${esc(T('call'))}</a></div>`;
    return;
  }
  out.innerHTML = ''; lastTown = '';
}
$('delResult').addEventListener('click', e => { const b = e.target.closest('[data-town]'); if (!b) return; $('town').value = b.dataset.town; checkTown(); });
$('town').addEventListener('input', checkTown);
$('town').addEventListener('change', checkTown);

/* ---------------------------------------------------------------- galéria */
// Képnézegető: a galéria képei, vagy az étlapon látható ételfotók (lapozható, a kicsi kép azonnal látszik, a nagy utána tölt be)
const gal = $$('#gal .g'); let gi = 0, lbItems = [];
const galList = () => gal.map(b => ({ full: b.dataset.full, alt: b.querySelector('img').alt }));
function showImg(i) {
  gi = (i + lbItems.length) % lbItems.length; const p = lbItems[gi], img = $('lbImg');
  img.style.animation = 'none'; void img.offsetWidth; img.style.animation = '';
  img.classList.toggle('dish', !!p.small); img.src = p.small || p.full; img.alt = p.alt;
  if (p.small) { const big = new Image(); big.onload = () => { if (lbItems[gi] === p) img.src = p.full; }; big.src = p.full; }
  $('lbCap').innerHTML = esc(p.alt) + (p.small ? `<small>${esc(T('photoNote'))}</small>` : '');
}
function openLb(list, i) { lbItems = list; showImg(i); openModal($('lb')); }
gal.forEach((b, i) => b.addEventListener('click', () => { openLb(galList(), i); track('ev', { n: 'gallery' }); }));
$('food').addEventListener('click', e => {
  const b = tgt(e)?.closest('.ph'); if (!b) return;
  const all = $$('#food .ph');
  openLb(all.map(x => ({ full: `/img/etel/${x.dataset.ph}.webp`, small: `/img/etel/${x.dataset.ph}-s.webp`, alt: x.dataset.nm })), all.indexOf(b));
});
$('lbPrev').addEventListener('click', () => showImg(gi - 1));
$('lbNext').addEventListener('click', () => showImg(gi + 1));
$('lb').addEventListener('keydown', e => { if (e.key === 'ArrowLeft') showImg(gi - 1); if (e.key === 'ArrowRight') showImg(gi + 1); });
let tx0 = null;
$('lbImg').addEventListener('touchstart', e => { tx0 = e.touches[0].clientX; }, { passive: true });
$('lbImg').addEventListener('touchend', e => { if (tx0 === null) return; const d = e.changedTouches[0].clientX - tx0; if (Math.abs(d) > 50) showImg(gi + (d < 0 ? 1 : -1)); tx0 = null; });
// rendezvényes képsor: kattintásra is nagyítható
$$('#strip img').forEach(im => im.addEventListener('click', () => {
  const name = im.getAttribute('src').replace('-s.webp', '.webp'); const i = gal.findIndex(g => g.dataset.full === name);
  if (i >= 0) openLb(galList(), i);
}));

/* ---------------------------------------------------------------- üzenet / foglalás */
const form = $('form');
function setKind(k) {
  kind = k;
  if (!$('whenRow')) return;          // az űrlap már el lett küldve
  $$('[data-kind]', form).forEach(b => b.setAttribute('aria-checked', String(b.dataset.kind === k)));
  $('whenRow').hidden = k === 'egyeb';
  $('msgLabel').textContent = T(k === 'asztal' ? 'fMsgTable' : k === 'rendezveny' ? 'fMsgEvent' : 'fMsgOther');
}
$$('[data-kind]', form).forEach(b => b.addEventListener('click', () => setKind(b.dataset.kind)));
$$('a[data-kind]').forEach(a => a.addEventListener('click', () => setKind(a.dataset.kind)));
// ma előtti napot ne lehessen választani
(() => { const d = new Date(); const iso = new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10); form.elements.date.min = iso; })();
form.addEventListener('input', e => tgt(e)?.closest('.f')?.classList.remove('bad'));
// Postel: bármilyen megszokott alakban beírt magyar számból „06 30 123 4567” lesz (Miller: tagolva);
// a külföldi szám úgy marad, ahogy beírták. Az e-mail kisbetűs, a név felesleges szóközök nélkül.
function tidyPhone(v) {
  const t = v.trim(); let d = t.replace(/\D/g, ''), n = null;
  if (!t) return t;
  if (/^00/.test(d)) d = d.slice(2);
  if (/^(36|06)/.test(d) && (d.length === 10 || d.length === 11)) n = d.slice(2);
  else if ((d.length === 8 || d.length === 9) && t[0] !== '+') n = d;
  if (!n) return t.replace(/\s+/g, ' ');
  if (n[0] === '1' && n.length === 8) return '06 1 ' + n.slice(1, 4) + ' ' + n.slice(4);
  return '06 ' + n.slice(0, 2) + ' ' + n.slice(2, 5) + ' ' + n.slice(5);
}
const TIDY = { phone: tidyPhone, email: v => v.replace(/\s+/g, '').toLowerCase(), name: v => v.replace(/\s+/g, ' ').trim() };
const tidyField = n => { const el = form.elements[n]; if (!el) return; const t = TIDY[n](el.value); if (t !== el.value) el.value = t; };
Object.keys(TIDY).forEach(n => form.elements[n]?.addEventListener('blur', () => tidyField(n)));
form.addEventListener('submit', async e => {
  e.preventDefault();
  Object.keys(TIDY).forEach(tidyField);
  const v = Object.fromEntries(new FormData(form));
  const bad = (name, msg) => { const el = form.elements[name]; el.closest('.f').classList.add('bad'); el.focus(); $('formErr').textContent = T(msg); };
  $('formErr').textContent = '';
  if (!v.name.trim()) return bad('name', 'errName');
  if (v.phone.replace(/\D/g, '').length < 6 && !/@/.test(v.email)) return bad('phone', 'errContact');
  if (v.email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v.email.trim())) return bad('email', 'errEmail');
  if (kind !== 'egyeb' && !v.date) return bad('date', 'errDate');
  if (kind !== 'egyeb' && v.date < form.elements.date.min) return bad('date', 'errPast');
  if (kind !== 'egyeb' && v.time && (v.time < '11:00' || v.time > '21:30')) return bad('time', 'errTime');
  if (kind !== 'egyeb' && v.guests && !(+v.guests >= 1 && +v.guests <= 500)) return bad('guests', 'errGuests');
  if (kind === 'egyeb' && !v.text.trim()) return bad('text', 'errText');
  const btn = $('sendBtn'); btn.disabled = true; btn.textContent = T('sending');
  try {
    const body = { kind, name: v.name, phone: v.phone, email: v.email, text: v.text, lang, website: v.website };
    if (kind !== 'egyeb') Object.assign(body, { date: v.date, time: v.time, guests: parseInt(v.guests, 10) || 0 });
    const r = await fetch('/api/public/message', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    const d = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error((lang === 'hu' && d.error) || T('errNet'));
    form.classList.add('sent'); track('ev', { n: 'form', v: kind });
    form.dataset.html = form.innerHTML;
    form.innerHTML = `<div class="sent-ic"><svg viewBox="0 0 24 24"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg></div><h3>${esc(T('sentTitle'))}</h3><p class="form-note">${esc(T('sentText'))}</p><button type="button" class="btn btn-ghost" id="again">${esc(T('sentAgain'))}</button>`;
    const r2 = form.getBoundingClientRect(); burst(r2.left + r2.width / 2, r2.top + 60, 10);
    $('again').addEventListener('click', () => location.reload());
  } catch (err) {
    $('formErr').textContent = err.message && err.message !== 'Failed to fetch' ? err.message : T('errNet');
    btn.disabled = false; btn.textContent = T('send');
  }
});

/* ---------------------------------------------------------------- toast */
function toast(t) { const e = $('toast'); e.textContent = t; e.classList.add('show'); clearTimeout(e._h); e._h = setTimeout(() => e.classList.remove('show'), 1800); }

/* ---------------------------------------------------------------- évszakok: hulló díszek, füzér, tűzijáték
   A téma a <html data-season> értéke: a /season.js állítja be a szerver órája szerint (az irányítópultról
   felülbírálható). base = pipacsok (tavasz, nyár), autumn = ősz, winter = tél, christmas = karácsony,
   christmas2 = dec. 23–25., newyear = szilveszter és újév. Előnézet: ?tema=tel, ?tema=karacsony2 stb. */
const SEASON = document.documentElement.dataset.season || 'base';
const SEASONS = {
  base:       { n: [6, 3],   mix: { petal: 1 },                          burst: { petal: 1 } },
  autumn:     { n: [16, 9],  mix: { leaf: .7, petal: .3 },             burst: { leaf: .5, petal: .5 } },
  winter:     { n: [46, 14], mix: { snow: .88, petal: .12 }, mixP: { snow: 1 }, burst: { snow: .7, petal: .3 } },
  christmas:  { n: [44, 14], mix: { snow: .84, star: .06, petal: .1 }, mixP: { snow: 1 }, burst: { star: .45, snow: .4, petal: .15 } },
  christmas2: { n: [84, 20], mix: { snow: .88, star: .1, petal: .02 }, mixP: { snow: 1 }, burst: { star: .6, snow: .4 } },
  newyear:    { n: [26, 14], mix: { conf: .75, star: .25 },              burst: { conf: .6, star: .4 } },
};
const SZ = SEASONS[SEASON] || SEASONS.base;
const PAL = {
  petal: ['#c4140a', '#d9261b', '#a5100a', '#e0412f', '#b81d12'],
  leaf: ['#c8641e', '#d98a2b', '#a8501a', '#b8862f', '#8f3f12', '#c9a03a'],
  conf: ['#d4a52a', '#e8c25a', '#c4140a', '#2a8c8c', '#b9b9c9', '#f0d68a'],
  star: ['#e7b53c', '#f2cb5d', '#d9a12a'],
  snow: ['#fff'],
};
const LEAF_P = {}, LEAF_VP = {};
const pickOf = mix => { let r = Math.random(); for (const k in mix) if ((r -= mix[k]) <= 0) return k; return Object.keys(mix)[0]; };
function particle(kind, x, y, burstV) {
  const R = Math.random, pal = PAL[kind];
  const s = kind === 'snow' ? 1.3 + R() * (SEASON === 'christmas2' ? 3.2 : 2.6) : kind === 'star' ? 4 + R() * 4 : kind === 'conf' ? 5 + R() * 4 : kind === 'leaf' ? 9 + R() * 9 : 7 + R() * 9;
  const fall = kind === 'snow' ? .4 + R() * .7 + s * .08 : kind === 'conf' ? .6 + R() * .7 : .35 + R() * .6;
  return { kind, shape: kind === 'leaf' ? ['maple', 'oak', 'long', 'long'][(R() * 4) | 0] : '', c: pal[(R() * pal.length) | 0], x, y, s, r: R() * 6.28, vr: (R() - .5) * (kind === 'conf' ? .14 : .05),
    vx: burstV ? (R() - .5) * burstV : (R() - .3) * .5, vy: burstV ? -R() * burstV * .8 : fall, sw: R() * 6.28, life: burstV ? 1 : -1, flip: R() * 6.28 };
}
function star5(g, r) { g.beginPath(); for (let i = 0; i < 10; i++) { const a = -Math.PI / 2 + i * Math.PI / 5, q = i % 2 ? r * .45 : r; g.lineTo(Math.cos(a) * q, Math.sin(a) * q); } g.closePath(); }
function drawP(g, p) {
  g.save(); g.translate(p.x, p.y);
  g.globalAlpha = p.life > 0 ? Math.min(1, p.life * 1.5) : .92;
  if (p.kind === 'snow') {
    g.beginPath(); g.arc(0, 0, p.s, 0, 6.29); g.fillStyle = '#fff'; g.fill();
    g.lineWidth = .8; g.strokeStyle = 'rgba(150,125,105,.4)'; g.stroke(); g.restore(); return;
  }
  g.rotate(p.r);
  if (p.kind === 'star') {
    g.globalAlpha *= .6 + .4 * Math.sin(p.sw * 3); star5(g, p.s); g.fillStyle = p.c; g.fill();
    g.lineWidth = .8; g.strokeStyle = '#a87d16'; g.stroke(); g.restore(); return;
  }
  g.scale(1, Math.abs(Math.cos(p.flip)) * .7 + .3);
  g.fillStyle = p.c; g.beginPath();
  if (p.kind === 'conf') { g.fillRect(-p.s / 2, -p.s * .22, p.s, p.s * .44); g.restore(); return; }
  if (p.kind === 'leaf') {
    const k = p.shape || 'long', sc = p.s / 50; g.scale(sc, sc); g.translate(-50, -50);
    g.fill(LEAF_P[k]); g.globalAlpha *= .5; g.strokeStyle = '#fff3dc'; g.lineWidth = 2; g.stroke(LEAF_VP[k]); g.restore(); return;
  }
  g.moveTo(0, -p.s); g.bezierCurveTo(p.s * .9, -p.s * .8, p.s * .9, p.s * .6, 0, p.s * .55); g.bezierCurveTo(-p.s * .9, p.s * .6, -p.s * .9, -p.s * .8, 0, -p.s);
  g.fill(); g.globalAlpha *= .25; g.fillStyle = '#3a0904'; g.beginPath(); g.ellipse(0, p.s * .3, p.s * .18, p.s * .12, 0, 0, 6.28); g.fill();
  g.restore();
}
// egy részecske mozgatása; false, ha eltűnt
function stepP(p, dt, sway) {
  p.sw += .02 * dt; p.flip += .03 * dt; p.r += p.vr * dt;
  if (p.life > 0) { p.vy += (p.kind === 'snow' ? .03 : .06) * dt; p.vx *= .985; p.life -= .009 * dt; }
  p.x += (p.vx + Math.sin(p.sw) * sway) * dt; p.y += p.vy * dt;
}
const cv = $('petals'), ctx = cv.getContext('2d'), hero = $('hero'), heroArt = hero.querySelector('.hero-art'), heroIn = hero.querySelector('.hero-in');
let W = 0, H = 0, FH = 0, CLIP = null, ART = { x: 0, y: 0, w: 0, h: 0 }, parts = [], sparks = [], nextFw = performance.now() + 700, running = false, visible = true, last = 0;
// FH: meddig hullanak a díszek. Telefonon a kép van felül, a szöveg alatta – ott csak a képen hullanak, hogy ne takarják a szöveget.
function resize() {
  const dpr = Math.min(devicePixelRatio || 1, 2); W = hero.clientWidth; H = hero.clientHeight; cv.width = W * dpr; cv.height = H * dpr; ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ART = { x: heroArt.offsetLeft + heroIn.offsetLeft, y: heroArt.offsetTop + heroIn.offsetTop, w: heroArt.offsetWidth, h: heroArt.offsetHeight };
  // a díszek csak a kép íves keretén belül hullanak, a szövegre soha
  FH = ART.y + ART.h;
  const cs = getComputedStyle(heroArt), rad = k => cs[k].split(' ').map((v, i) => v.endsWith('%') ? parseFloat(v) / 100 * (i ? ART.h : ART.w) : parseFloat(v) || 0);
  CLIP = ['borderTopLeftRadius', 'borderTopRightRadius', 'borderBottomRightRadius', 'borderBottomLeftRadius'].map(k => { const [x, y = x] = rad(k); return { x, y }; });
}
// tűzijáték (szilveszter): rakéta a kép egén, majd szikraeső
const FW = ['#ffd25a', '#ff5a4e', '#ffffff', '#5ad1c8', '#ff9f43', '#c38bff'];
function explode(x, y, n = 70) {
  const c = FW[(Math.random() * FW.length) | 0];
  for (let i = 0; i < n; i++) { const a = Math.random() * 6.28, v = 1.6 + Math.random() * 3.4; sparks.push({ x, y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, life: 1, c: Math.random() < .2 ? '#fff' : c }); }
}
function rocket() { sparks.push({ rk: 1, x: ART.x + ART.w * (.2 + Math.random() * .6), y: ART.y + ART.h * .8, vx: (Math.random() - .5) * .5, vy: -(5.2 + Math.random() * 1.8), ty: ART.y + ART.h * (.1 + Math.random() * .28), life: 1, c: '#ffe7a8' }); }
function drawSparks(dt) {
  for (let i = sparks.length - 1; i >= 0; i--) {
    const k = sparks[i];
    if (k.rk) { k.vy += .05 * dt; k.x += k.vx * dt; k.y += k.vy * dt; if (k.y <= k.ty || k.vy > -1) { sparks.splice(i, 1); explode(k.x, k.y); continue; } }
    else { k.vx *= .975; k.vy = k.vy * .975 + .04 * dt; k.x += k.vx * dt; k.y += k.vy * dt; k.life -= .0105 * dt; if (k.life <= 0) { sparks.splice(i, 1); continue; } }
    const a = k.rk ? 1 : Math.max(0, k.life), r = k.rk ? 2.2 : 1 + 1.8 * k.life;
    ctx.strokeStyle = ctx.fillStyle = k.c; ctx.lineWidth = k.rk ? 2 : 1.8;
    ctx.globalAlpha = a * .22; ctx.beginPath(); ctx.arc(k.x, k.y, r * 3.2, 0, 6.29); ctx.fill();
    ctx.globalAlpha = a; ctx.beginPath(); ctx.moveTo(k.x - k.vx * 4.5, k.y - k.vy * 4.5); ctx.lineTo(k.x, k.y); ctx.stroke();
    ctx.beginPath(); ctx.arc(k.x, k.y, r, 0, 6.29); ctx.fill();
  }
  ctx.globalAlpha = 1;
}
function frame(t) {
  if (!running) return;
  const dt = Math.min(3, (t - last) / 16.7 || 1); last = t;
  ctx.clearRect(0, 0, W, H);
  ctx.save(); if (CLIP && ctx.roundRect) { ctx.beginPath(); ctx.roundRect(ART.x, ART.y, ART.w, ART.h, CLIP); ctx.clip(); }
  if (SEASON === 'newyear') { if (t > nextFw) { rocket(); if (Math.random() < .35) setTimeout(rocket, 260); nextFw = t + 1200 + Math.random() * 2000; } drawSparks(dt); }
  for (let i = parts.length - 1; i >= 0; i--) {
    const p = parts[i];
    stepP(p, dt, p.kind === 'snow' ? .3 : .45);
    if (p.life > 0 ? p.life <= 0 || p.y > H + 20 : p.y > (FH < H ? FH - 10 : H + 20)) {
      if (p.life > 0) { parts.splice(i, 1); continue; }
      Object.assign(p, CLIP ? particle(pickOf(SZ.mixP || SZ.mix), ART.x + Math.random() * ART.w, ART.y - 10) : particle(pickOf(SZ.mix), Math.random() * W, -20));
    }
    if (p.life < 0) drawP(ctx, p);
  }
  ctx.restore();
  // a koppintásra kirobbanó díszek nincsenek a képhez kötve
  for (const p of parts) if (p.life > 0) drawP(ctx, p);
  requestAnimationFrame(frame);
}
function start() { if (running || reduced || !visible || document.hidden) return; running = true; last = performance.now(); requestAnimationFrame(frame); }
function stop() { running = false; }
function burst(x, y, n) {
  if (reduced) return;
  const r = hero.getBoundingClientRect();
  if (y < r.top || y > r.bottom) { miniBurst(x, y, n); return; }
  for (let i = 0; i < n; i++) parts.push(particle(pickOf(SZ.burst), x - r.left, y - r.top, 7));
  if (SEASON === 'newyear') explode(x - r.left, y - r.top, 36);
  start();
}
// a díszek a hősön kívül is kirobbanhatnak (pl. sorsolás, elküldött üzenet) – ehhez egy ideiglenes vászon kell
function miniBurst(x, y, n) {
  const c = document.createElement('canvas'); c.style.cssText = 'position:fixed;inset:0;width:100%;height:100%;pointer-events:none;z-index:70';
  (document.querySelector('dialog[open]') || document.body).appendChild(c);
  const dpr = Math.min(devicePixelRatio || 1, 2), w = innerWidth, h = innerHeight; c.width = w * dpr; c.height = h * dpr;
  const g = c.getContext('2d'); g.setTransform(dpr, 0, 0, dpr, 0, 0);
  const ps = Array.from({ length: n }, () => particle(pickOf(SZ.burst), x, y, 8)); let lt = performance.now();
  (function loop(t) {
    const dt = Math.min(3, (t - lt) / 16.7 || 1); lt = t; g.clearRect(0, 0, w, h); let alive = 0;
    for (const p of ps) { if (p.life <= 0) continue; alive++; stepP(p, dt, 0); p.life -= .003 * dt; drawP(g, p); }
    if (alive) requestAnimationFrame(loop); else c.remove();
  })(lt);
}
// karácsonyi fényfüzér a fejléc alján (pointer-events nélkül, semmit nem takar le)
const BULBS = ['#e0312b', '#f4c542', '#2f9e58', '#3d8bd9', '#f08a24'];
const bulb = (x, y, rot, k, big) => `<g class="bulb" transform="translate(${x.toFixed(1)} ${y.toFixed(1)}) rotate(${rot.toFixed(1)})" style="color:${BULBS[k % BULBS.length]};--d:${(1.6 + Math.random() * 1.8).toFixed(2)}s;--dl:-${(Math.random() * 3).toFixed(2)}s"><rect x="-1.7" y="-.6" width="3.4" height="3" rx=".8" fill="#34463a"/><ellipse cy="${big ? 6.2 : 5.4}" rx="${big ? 3.3 : 2.8}" ry="${big ? 4.5 : 3.9}" fill="currentColor"/></g>`;
function garland() {
  const g = document.createElement('div'); g.className = 'garland'; g.setAttribute('aria-hidden', 'true'); top.appendChild(g);
  const big = SEASON === 'christmas2';
  const draw = () => {
    const w = top.clientWidth, sag = big ? 12 : 9, n = Math.max(3, Math.round(w / (big ? 66 : 96))), sw = w / n, hh = sag * 2 + 16;
    let d = 'M0 1', b = '', k = 0;
    for (let i = 0; i < n; i++) {
      const x0 = i * sw, cx = x0 + sw / 2, x1 = x0 + sw, cy = 1 + sag * 2; d += ` Q${cx.toFixed(1)} ${cy} ${x1.toFixed(1)} 1`;
      for (const t of big ? [.22, .5, .78] : [.3, .7]) {
        const x = (1 - t) * (1 - t) * x0 + 2 * (1 - t) * t * cx + t * t * x1, y = (1 - t) * (1 - t) + 2 * (1 - t) * t * cy + t * t;
        const ang = Math.atan2(2 * (1 - t) * (cy - 1) + 2 * t * (1 - cy), sw) * 180 / Math.PI;
        b += bulb(x, y, ang * .5, k++, big);
      }
    }
    g.innerHTML = `<svg width="${w}" height="${hh}" viewBox="0 0 ${w} ${hh}"><path d="${d}"/>${b}</svg>`;
  };
  draw(); addEventListener('resize', draw);
}
// dec. 23–25.: fényfüzér a pipacsos kép íve körül is
function archLights() {
  const box = document.createElement('div'); box.className = 'arch-lights'; box.setAttribute('aria-hidden', 'true'); hero.appendChild(box);
  const draw = () => {
    const w = heroArt.offsetWidth, h = heroArt.offsetHeight; if (!w) return;
    const cs = getComputedStyle(heroArt), parts2 = cs.borderTopLeftRadius.split(' ');
    const val = (v, ref) => v && v.endsWith('%') ? parseFloat(v) / 100 * ref : parseFloat(v);
    const rx = val(parts2[0], w) || w / 2, ry = val(parts2[1] || parts2[0], h) || h * .3, pad = 8, bottom = h - 26;
    const pts = [];
    for (let y = bottom; y > ry; y -= 3) pts.push([-pad, y]);
    for (let a = Math.PI; a <= 2 * Math.PI + .001; a += .008) pts.push([w / 2 + (rx + pad) * Math.cos(a), ry + (ry + pad) * Math.sin(a)]);
    for (let y = ry; y < bottom; y += 3) pts.push([w + pad, y]);
    let path = '', b = '', acc = 0, k = 0, step = innerWidth < 760 ? 26 : 30;
    pts.forEach(([x, y], i) => {
      path += (i ? 'L' : 'M') + (x + 20).toFixed(1) + ' ' + (y + 20).toFixed(1);
      if (i) acc += Math.hypot(x - pts[i - 1][0], y - pts[i - 1][1]);
      if (i === 0 || acc >= step) { acc = 0; b += bulb(x + 20, y + 20, 0, k++, false); }
    });
    box.style.cssText = `left:${ART.x - 20}px;top:${ART.y - 20}px;width:${w + 40}px;height:${h + 40}px`;
    box.innerHTML = `<svg width="${w + 40}" height="${h + 40}"><path d="${path}"/>${b}</svg>`;
  };
  draw(); addEventListener('resize', draw); addEventListener('load', draw);
}
// ősz: néhány igazi falevél a pipacsos kép két alsó sarkában, lassan ringatózva
const LEAF = {
  maple: 'M50 6C52 14 55 20 58 24L66 16C66 24 65 30 63 36C70 32 78 30 86 30C82 37 78 43 74 47C80 48 86 50 92 54C84 58 76 61 68 62C70 67 72 72 72 77C64 74 57 71 52 68V86H48V68C43 71 36 74 28 77C28 72 30 67 32 62C24 61 16 58 8 54C14 50 20 48 26 47C22 43 18 37 14 30C22 30 30 32 37 36C35 30 34 24 34 16L42 24C45 20 48 14 50 6Z',
  oak: 'M50 8C58 12 60 18 58 22C66 20 70 26 66 31C74 31 76 38 70 42C78 44 78 52 71 55C77 59 75 67 67 67C70 74 64 80 57 77C56 83 53 87 50 88C47 87 44 83 43 77C36 80 30 74 33 67C25 67 23 59 29 55C22 52 22 44 30 42C24 38 26 31 34 31C30 26 34 20 42 22C40 18 42 12 50 8Z',
  long: 'M50 8C61 28 64 56 50 88C36 56 39 28 50 8Z',
};
const LEAF_V = { maple: 'M50 98V12M50 60 78 36M50 60 22 36M50 66 86 54M50 66 14 54', oak: 'M50 98V14M50 34 64 27M50 34 36 27M50 50 70 44M50 50 30 44M50 64 66 62M50 64 34 62', long: 'M50 98V14M50 40 58 32M50 40 42 32M50 58 58 50M50 58 42 50' };
const LEAF_G = [['#ec6a22', '#b3230e'], ['#f2b53c', '#d8701b'], ['#c98a2c', '#8a4515'], ['#e9c64c', '#c4861d'], ['#d9481a', '#8f1f0c']];
function leafDeco() {
  const box = document.createElement('div'); box.className = 'leaf-deco'; box.setAttribute('aria-hidden', 'true'); hero.appendChild(box);
  // [alak, szín, x (a kép szélességének aránya), y (a kép aljától, arány), méret, elforgatás, ringatózás]
  const L = [['maple', 0, -.07, .02, .27, -24, 3], ['oak', 2, .12, -.03, .2, 28, 4], ['long', 3, -.04, .17, .13, -62, 5], ['maple', 1, .79, -.02, .23, 20, 3.5], ['long', 4, .93, .13, .12, 64, 5], ['oak', 1, .66, -.05, .14, -12, 4]];
  const draw = () => {
    const w = ART.w, h = ART.h; if (!w) return;
    box.style.cssText = `left:${ART.x}px;top:${ART.y}px;width:${w}px;height:${h}px`;
    box.innerHTML = L.map(([k, gi, x, y, sz, rot, sw], i) => {
      const s = Math.round(w * sz), [c1, c2] = LEAF_G[gi], id = 'lg' + i;
      return `<svg viewBox="0 0 100 100" width="${s}" height="${s}" style="left:${Math.round(w * x)}px;top:${Math.round(h * (1 - y) - s * .82)}px;transform:rotate(${rot}deg)"><defs><linearGradient id="${id}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="${c1}"/><stop offset="1" stop-color="${c2}"/></linearGradient></defs>` +
        `<g class="lf" style="--ld:${(.5 + i * .14).toFixed(2)}s;--sd:${(3.6 + (i % 3) * .9).toFixed(1)}s;--sw:${sw}deg;--fx:${x < .5 ? -30 : 30}px;--fr:${x < .5 ? -60 : 60}deg"><path d="${LEAF[k]}" fill="url(#${id})" stroke="${c2}" stroke-width="1.2" stroke-linejoin="round"/><path d="${LEAF_V[k]}" fill="none" stroke="#fff3dc" stroke-opacity=".55" stroke-width="1.6" stroke-linecap="round"/></g></svg>`;
    }).join('');
  };
  draw(); addEventListener('resize', draw); addEventListener('load', draw);
}
resize();
for (const k in LEAF) { LEAF_P[k] = new Path2D(LEAF[k]); LEAF_VP[k] = new Path2D(LEAF_V[k]); }
if (SEASON === 'autumn') leafDeco();
if (SEASON === 'christmas' || SEASON === 'christmas2') garland();
if (SEASON === 'christmas2') archLights();
addEventListener('resize', resize); addEventListener('load', resize);
if (!reduced) {
  const n = innerWidth < 760 ? SZ.n[1] : Math.round((SZ.n[0] + SZ.n[1]) / 2);
  for (let i = 0; i < n; i++) parts.push(CLIP ? particle(pickOf(SZ.mixP || SZ.mix), ART.x + Math.random() * ART.w, ART.y + Math.random() * ART.h) : particle(pickOf(SZ.mix), Math.random() * W, Math.random() * FH));
  new IntersectionObserver(([e]) => { visible = e.isIntersecting; visible ? start() : stop(); }).observe(hero);
  document.addEventListener('visibilitychange', () => document.hidden ? stop() : start());
  hero.addEventListener('pointerdown', e => { if (tgt(e)?.closest('a,button')) return; burst(e.clientX, e.clientY, 8); $('heroHint').classList.remove('show'); });
  setTimeout(() => $('heroHint').classList.add('show'), 3500);
  setTimeout(() => $('heroHint').classList.remove('show'), 11000);
  start();
}
// a téma köszöntője a hős részben, és a koppintásra hívó felirat
function renderSeason() {
  const k = { christmas: 'seasonXmas', christmas2: 'seasonXmas2', newyear: 'seasonNY' }[SEASON], el = $('seasonNote');
  const d = new Date(); el.hidden = !k; if (k) el.textContent = T(k, { y: d.getFullYear() + (d.getMonth() >= 6 ? 1 : 0) });
  const hk = { autumn: 'hintAutumn', winter: 'hintSnow', christmas: 'hintXmas', christmas2: 'hintXmas', newyear: 'hintNY' }[SEASON];
  if (hk) $('heroHint').textContent = T(hk);
}
{ const m = document.querySelector('meta[name=theme-color]'), c = getComputedStyle(document.documentElement).getPropertyValue('--paper').trim(); if (m && c) m.content = c; }

/* ---------------------------------------------------------------- finom megjelenések
   A képek csak akkor „érkeznek meg”, amikor a képernyőre görgetsz. */
const seenIO = 'IntersectionObserver' in window ? new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { e.target.classList.add('in'); seenIO.unobserve(e.target); } }), { rootMargin: '0px 0px -10% 0px' }) : null;
$$('.unveil').forEach(el => seenIO ? seenIO.observe(el) : el.classList.add('in'));
// Egységes megjelenés görgetéskor: a fő blokkok ugyanúgy úsznak be (egymás mellett kis késéssel).
$$('main .sec-head, #offPre, #nyeremeny, .off-grid > article, #offWeekly, .menu-tools, .events-text, .events-in > :not(.events-text), .del-box, .contact-info, .contact .form').forEach(el => {
  if (el.closest('.hero')) return;
  el.classList.add('rv');
  const sib = [...el.parentElement.children].filter(x => x.classList.contains('rv'));
  el.style.setProperty('--i', Math.max(0, sib.indexOf(el)));
  seenIO ? seenIO.observe(el) : el.classList.add('in');
});
$$('.unveil').forEach((el, i) => el.style.setProperty('--i', i % 6));
// kosárba: a gomb „átrepül” a rendelés gombhoz, aztán megyünk a rendelési oldalra
function flyToCart(from) {
  if (reduced || !from.animate) return 0;
  const target = [document.querySelector('.mbar.show .btn-red'), document.querySelector('.btn-order')].find(e => e && e.getBoundingClientRect().width);
  const a = from.getBoundingClientRect(), b = target ? target.getBoundingClientRect() : { left: innerWidth / 2 - 15, top: innerHeight - 46, width: 30, height: 30 };
  const sx = a.left + a.width / 2 - 15, sy = a.top + a.height / 2 - 15, ex = b.left + b.width / 2 - 15, ey = b.top + b.height / 2 - 15, peak = Math.min(sy, ey) - 90, D = 420;
  // ív: az x egyenletesen halad, az y előbb emelkedik, aztán esik – így valódi görbe, nem két egyenes.
  // Az elején egy kis lendületvétel (lefelé moccan), a végén kicsire húzódik, ahogy a kosárba ér.
  const wrap = document.createElement('div'); wrap.className = 'fly-x';
  wrap.innerHTML = `<div class="fly">${plus}</div>`; document.body.appendChild(wrap);
  wrap.animate([{ transform: `translateX(${sx}px)` }, { transform: `translateX(${sx}px)`, offset: .12 }, { transform: `translateX(${ex}px)` }], { duration: D, easing: 'linear', fill: 'forwards' });
  wrap.firstChild.animate([
    { transform: `translateY(${sy}px) scale(.8)` },
    { transform: `translateY(${sy + 6}px) scale(.95)`, offset: .12, easing: 'cubic-bezier(.2,.7,.4,1)' },
    { transform: `translateY(${peak}px) scale(1.05)`, offset: .5, easing: 'cubic-bezier(.6,0,.9,.5)' },
    { transform: `translateY(${ey}px) scale(.5)`, opacity: .8 }
  ], { duration: D, fill: 'forwards' }).onfinish = () => { wrap.remove(); target?.animate([{ transform: 'scale(1)' }, { transform: 'scale(1.08)' }, { transform: 'scale(1)' }], { duration: 220 }); };
  return D - 20;
}

/* ---------------------------------------------------------------- süti hozzájárulás */
// vv_consent: a döntés (1/0) – ez maga szükséges süti, enélkül minden alkalommal kérdeznénk.
// vv_id: véletlen kód, csak elfogadás után; a rendelési oldal is ezt használja.
const getCookie = n => (document.cookie.split('; ').find(c => c.startsWith(n + '=')) || '').split('=')[1] || '';
const secureAttr = location.protocol === 'https:' ? '; Secure' : '';
const setCookie = (n, v, days) => { document.cookie = `${n}=${v}; Max-Age=${days * 86400}; Path=/; SameSite=Lax${secureAttr}`; };
function setConsent(yes) {
  setCookie('vv_consent', yes ? '1' : '0', 390);
  if (yes) { if (!/^[0-9a-f]{32}$/.test(getCookie('vv_id'))) { const b = crypto.getRandomValues(new Uint8Array(16)); setCookie('vv_id', [...b].map(x => x.toString(16).padStart(2, '0')).join(''), 390); } }
  else { setCookie('vv_id', '', 0); try { localStorage.removeItem('vv_me'); } catch (e) {} }   // a rendelésnél megjegyzett adatokat is töröljük
  $('consent').hidden = true; document.body.classList.remove('ck-open');
  if ($('ckInfo').open) $('ckInfo').close();
  track('ev', { n: yes ? 'consent_yes' : 'consent_no' });
  toast(T(yes ? 'ckSavedYes' : 'ckSavedNo'));
}
function showConsent() { $('consent').hidden = false; document.body.classList.add('ck-open'); }
$('ckYes').addEventListener('click', () => setConsent(true));
$('ckNo').addEventListener('click', () => setConsent(false));
$$('#ckInfo [data-ck]').forEach(b => b.addEventListener('click', () => setConsent(b.dataset.ck === '1')));
$('ckMore').addEventListener('click', () => openModal($('ckInfo')));
$('cookieSettings').addEventListener('click', () => openModal($('ckInfo')));
if (!getCookie('vv_consent') && !PREVIEW) setTimeout(showConsent, 1200);   // a nyitó animáció után

/* ---------------------------------------------------------------- indulás */
$('year').textContent = new Date().getFullYear();
setLang(pickLang(), false);
// oldal megnyitása, életjel (élő látogatók), megnézett szakaszok, kattintások
// minden jelzés magával viszi, melyik részt nézi éppen, és meddig görgetett le
window.vvSec = 'hero'; window.vvScroll = 0;
const scrollPct = () => { const h = document.documentElement.scrollHeight - innerHeight; return h > 0 ? Math.min(100, Math.round(scrollY / h * 100)) : 100; };
addEventListener('scroll', () => { const p = scrollPct(); if (p > window.vvScroll) window.vvScroll = p; }, { passive: true });
const pingNow = () => track('ping');
track('view', { r: document.referrer, q: location.search, w: screen.width, h: screen.height, dk: matchMedia('(prefers-color-scheme: dark)').matches,
  c: (navigator.connection && navigator.connection.effectiveType) || '', bl: navigator.language || '' });
setInterval(() => { if (!document.hidden) pingNow(); }, 20000);
document.addEventListener('visibilitychange', pingNow);   // eltűnéskor is: így pontos, meddig volt az oldalon
addEventListener('pagehide', pingNow);
const seenSec = new Set();
// a képernyő közepén áthaladó szakasz számít (a hosszú étlap is); ez az "éppen nézett" rész is
const secObs = new IntersectionObserver(es => es.forEach(en => { if (!en.isIntersecting) return; const id = en.target.id; window.vvSec = id; window.vvScroll = Math.max(window.vvScroll, scrollPct()); if (!seenSec.has(id)) { seenSec.add(id); if (id !== 'hero') track('sec', { n: id }); } }), { rootMargin: '-45% 0px -45% 0px' });
['hero', 'ajanlat', 'etlap', 'rendezvenyek', 'kiszallitas', 'galeria', 'kapcsolat'].forEach(id => $(id) && secObs.observe($(id)));
document.addEventListener('click', e => {
  const a = tgt(e)?.closest('a,button'); if (!a) return;
  const h = a.getAttribute('href') || '';
  if (a.id === 'wheelOrder') track('ev', { n: 'wheel_order', v: a.dataset.id || '' });
  else if (a.id === 'spin') track('ev', { n: 'wheel' });
  else if (h.startsWith('tel:')) track('ev', { n: 'call' });
  else if (h.includes('google.com/maps')) track('ev', { n: 'route' });
  else if (h.includes('facebook.com')) track('ev', { n: 'fb' });
  else if (h.startsWith('/rendeles') && !a.matches('.add,.add-v') && !h.includes('city=')) track('ev', { n: 'order_btn' });
  else if (a.dataset.tab === 'drinks') track('ev', { n: 'drinks' });
  if (a.closest('.quick')) track('ev', { n: 'quick', v: h });
}, true);
// ha egy ajánlat sincs (se napi, se hétvégi, se alkalmi), az Ajánlataink rész és a menüpontja eltűnik
function syncOffers() {
  const any = ['advent', 'dcTease', 'karacsony', 'pizzaAkcio', 'offPre', 'nyeremeny', 'offWeekend', 'kocsonya', 'offWeekly'].some(id => !$(id).hidden);
  if (!any && !offersSettled) return;
  $('ajanlat').hidden = !any; $$('a[href="#ajanlat"]:not(.hero-pre)').forEach(a => { a.hidden = !any; });
}
Promise.allSettled([loadMenu(), loadOffers(), loadPz(), loadPre(), loadGw(), loadAdv()]).then(() => { offersSettled = true; syncOffers(); if (location.hash === '#napi' && !SUBPAGE) requestAnimationFrame(() => toNapi()); });
requestAnimationFrame(() => requestAnimationFrame(() => document.documentElement.classList.add('ready')));
}

// Indulás: a feliratok (i18n.js) nélkül nem tudunk elindulni. Ha gyenge a térerő és az a fájl nem
// érkezett meg, újra letöltjük (legfeljebb háromszor), és csak utána indul a weboldal. Ha végképp nem
// sikerül, az oldal a beépített magyar szövegével, animációk nélkül marad használható.
(() => {
  let tries = 0;
  const report = msg => { try { navigator.sendBeacon && navigator.sendBeacon('/api/t', new Blob([JSON.stringify({ t: 'err', p: location.pathname, msg, src: 'i18n.js:betöltés' })], { type: 'application/json' })); } catch (e) {} };
  const go = () => {
    if (window.I18N) { vvBoot(); return; }
    if (tries >= 3) { report('A feliratfájl (i18n.js) háromszori próbálkozásra sem töltődött be – az oldal egyszerű módban maradt'); return; }
    tries++;
    const s = document.createElement('script');
    s.src = '/i18n.js?ujra=' + Date.now();
    s.onload = go;
    s.onerror = () => setTimeout(go, 1200 * tries);
    document.head.appendChild(s);
  };
  go();
})();
