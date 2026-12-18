// «What's next» (owner, 2026-11-29): Profile as a timetable of what comes for you and for 42 Madrid (how long until ·
// what · for whom · state; the first row at poster size), your column, 42 Madrid's last week, then your milestones and
// the projects you validated. From the light summary (/api/me/now, ~10 requests): never a total over a history it did
// not read; estimates say so.
import { esc } from "../lib/h";
import { madridParts, type Fmt } from "../fmt";
import { MADRID, PATHS, myRank, type Page, type Section, type View } from "./page";

const DAY = 864e5, AHEAD = 14 * DAY;

/** The summary as a view, so the pages that need only your projects (holy graph, 42 Madrid) draw before the history. */
export function lightView(N: any): View {
  return {
    period: "all", periods: ["all"], default_period: "all", light: true, seat_days: null,
    report: { generated: N?.generated, profile: N?.profile || {}, projects: N?.projects || [], extras: N?.extras || {} } as any,
    derive: null, layout: {}, connections: [], network: null, promo: null, coalitions: [], all_projects: N?.projects || [],
  };
}

/** A day ("2026-12-03") as an instant, around noon in Madrid; a report time ("2026-11-27 10:00", Madrid) as one. */
const dayMs = (d: string) => Date.parse(`${d.slice(0, 10)}T11:00:00Z`);
const localMs = (s: string) => Date.parse(`${s.replace(" ", "T")}:00Z`) - 36e5; // within the hour: only days matter here

/** How long until, as the timetable says it: Now, Today 16:30, Tomorrow 10:00, In 3 days, ~7 weeks. */
export function until(f: Fmt, ms: number, now: number): string {
  if (ms <= now) return f.t("now.now");
  const a = madridParts(now), b = madridParts(ms), time = `${b.hh}:${b.mm}`;
  const days = Math.round((Date.UTC(b.y, b.m - 1, b.d) - Date.UTC(a.y, a.m - 1, a.d)) / DAY);
  if (days === 0) return f.t("now.today_at", { time });
  if (days === 1) return f.t("now.tomorrow_at", { time });
  return days < 14 ? f.plural(days, "now.in_days") : f.plural(Math.round(days / 7), "now.in_weeks");
}

export type Row = { at: number; when: string; what: string; sub: string; who: "you" | "madrid"; state?: string; live?: boolean; est?: boolean };

/** The next Monday's 04:00 in Madrid (the weekly count; 03:00 UTC in winter, close enough in summer). */
function nextMonday(now: number): number {
  const d = new Date(now), wd = (d.getUTCDay() + 6) % 7;
  let at = Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate() + ((7 - wd) % 7), 3);
  if (at <= now) at += 7 * DAY;
  return at;
}

/** The timetable: what is on now first, then by time. S is the weekly campus count (the pool inside it), may be null. */
export function rows(f: Fmt, N: any, S: any, now: number): Row[] {
  const out: Row[] = [], P = S?.pool;
  const sale = P?.sale, eta = sale?.eta_end;
  const counted = P?.state === "sale" && now <= dayMs(eta?.late || sale?.end || "1970-01-01") + 2 * DAY;
  const mine = (N?.points?.sale_at && now - localMs(N.points.sale_at) < 3 * DAY) || N?.points?.doubles_3d > 0;
  if (counted || mine) {
    const sub = counted && eta ? f.t(f.day(eta.early) === f.day(eta.late) ? "now.sale_end_one" : "now.sale_end", { end: f.day(eta.end), early: f.day(eta.early), late: f.day(eta.late), drain: f.num(sale.drain?.median) })
      : mine ? f.t("now.sale_seen") : f.t("now.sale_on");
    out.push({ at: now, when: f.t("now.now"), what: f.t("now.sale"), sub, who: "madrid", state: f.t("now.on"), live: true, est: !!(counted && eta) });
  }
  if (N?.bonus_paused) out.push({ at: now + 1, when: f.t("now.now"), what: f.t("now.bonus_paused"), sub: f.t("now.bonus_paused_sub"), who: "you" });
  else for (const b of N?.bonus || []) {
    if (b.hours > 50 && b.state === "short" && b.need_h > 30) continue; // the 80 h one once it is within reach
    const what = f.t("now.bonus", { points: f.num(b.points), hours: b.hours });
    if (b.state === "ready") out.push({ at: now + 1, when: f.t("now.at_logout"), what, sub: f.t("now.bonus_ready", { have: f.num(b.window_h, 1) }), who: "you" });
    else if (b.state === "cooldown" && b.from) {
      const at = Date.parse(b.from);
      out.push({ at, when: until(f, at, now), what, sub: f.t("now.bonus_cooldown", { last: f.stamp(Date.parse(b.last)), from: f.stamp(at) }), who: "you" });
    } else if (b.until) {
      const at = Date.parse(b.until);
      out.push({ at, when: until(f, at, now), what, sub: f.t("now.bonus_short", { need: f.num(b.need_h, 1), until: f.stamp(at) }), who: "you" });
    }
  }
  for (const a of N?.ahead || []) {
    if (a.at_ms <= now || a.at_ms - now > AHEAD) continue;
    const corrector = a.role === "corrector", project = a.project || f.t("now.an_evaluation");
    out.push({ at: a.at_ms, when: until(f, a.at_ms, now), what: f.t(corrector ? "now.you_correct" : "now.you_corrected", { project }),
      sub: f.t(corrector ? "now.as_corrector" : "now.as_corrected"), who: "you" });
  }
  if (S?.generated_at) {
    const at = nextMonday(now);
    out.push({ at, when: until(f, at, now), what: f.t("now.count"), sub: f.t("now.count_sub"), who: "madrid", state: f.t("now.auto") });
  }
  if (P?.state === "filling" && P.eta) {
    const at = dayMs(P.eta.full);
    out.push({ at, when: until(f, at, now), what: f.t("now.pool_full"), sub: f.t("now.pool_full_sub", { early: f.day(P.eta.early), late: f.day(P.eta.late) }), who: "madrid", est: true });
  }
  return out.sort((x, y) => Number(!!y.live) - Number(!!x.live) || x.at - y.at);
}

// busy: the whole history is being read (its progress shows in the band: this page is not drawn again at every step);
// full: it is read (the page's head says when)
export type NowOpts = { now: number; full: boolean; busy: boolean; madrid?: boolean }; // madrid: default MADRID (tests set both)

const nb = (f: Fmt, v: any, d = 0) => (v === null || v === undefined ? f.t("holy.under5") : f.num(v, d));
const EXAM = /(^|-)exam(-|$)/;

/** Whether this tab already saw the hucha move: it plays once (a coin drops in, or on sale it bursts), then stays still. */
function firstPlay(): boolean {
  try {
    if (sessionStorage.getItem("hucha:played")) return false;
    sessionStorage.setItem("hucha:played", "1");
    return true;
  } catch { return false; }
}

/** 42 Madrid's points pool as a piggy bank (owner, 2026-12-01; rounder and drawn in detail 2026-12-02): its body filled to
 * the share the count infers, with when it should fill; on sale it cracks and bursts. Slate: it is everyone's, not yours. */
function huchaModule(f: Fmt, P: any, now: number): string {
  if (!P?.state) return "";
  const sale = P.state === "sale", C = P.capacity?.median, share = sale ? 1 : C && P.net != null ? Math.max(0, Math.min(1, P.net / C)) : null;
  const top = 32, bottom = 116, fillY = share === null ? bottom : bottom - (bottom - top) * share; // the body spans y 32…116
  const wave = `M20 ${fillY.toFixed(1)} q 10 -4 20 0 t 20 0 t 20 0 t 20 0 t 20 0 t 20 0 V140 H20 Z`;
  const pig = `<svg class="hucha-pig" viewBox="0 0 170 150" aria-hidden="true"><defs><clipPath id="hucha-body"><ellipse cx="80" cy="74" rx="52" ry="42"/></clipPath></defs>`
    + `<path class="hl tail" d="M29 70 c-11 -4 -12 -17 -2 -18 c8 -1 7 9 0 9"/>`
    + `<rect class="hb leg" x="50" y="104" width="13" height="16"/><rect class="hb leg" x="68" y="108" width="13" height="14"/><rect class="hb leg" x="88" y="108" width="13" height="14"/><rect class="hb leg" x="105" y="104" width="13" height="16"/>`
    + `<path class="hb ear" d="M98 40 L108 18 L122 44 Z"/>`
    + `<ellipse class="hb" cx="80" cy="74" rx="52" ry="42"/><path class="hf" clip-path="url(#hucha-body)" d="${wave}"/>`
    + `<ellipse class="hl" cx="80" cy="74" rx="52" ry="42"/><path class="hl" d="M98 40 L108 18 L122 44"/>`
    + `<ellipse class="hb snout" cx="134" cy="80" rx="11" ry="13"/><ellipse class="hl" cx="134" cy="80" rx="11" ry="13"/><ellipse class="he" cx="131" cy="76" rx="1.8" ry="3"/><ellipse class="he" cx="137" cy="76" rx="1.8" ry="3"/>`
    + `<circle class="he" cx="112" cy="62" r="3.6"/><path class="hl blush" d="M104 86 q6 4 12 0"/>`
    + `<rect class="he slot" x="66" y="35" width="28" height="5"/>`
    + (sale ? `<path class="crack" d="M76 34 l7 13 l-9 9 l11 11 l-7 16 l8 12"/><path class="crack" d="M52 52 l9 6 l-3 9"/>`
      + `<g class="coins"><circle class="coin c1" cx="80" cy="30" r="7"/><circle class="coin c2" cx="80" cy="30" r="7"/><circle class="coin c3" cx="80" cy="30" r="7"/><circle class="coin c4" cx="80" cy="30" r="7"/></g>`
      : `<circle class="coin drop" cx="80" cy="16" r="7"/>`)
    + "</svg>";
  const big = sale ? f.t("now.hucha_sale") : share === null ? "–" : f.pct(share, 1);
  const end = sale && P.sale?.eta_end ? f.t("now.hucha_dry", { end: f.day(P.sale.eta_end.end) }) : "";
  const eta = !sale && P.eta ? f.t("now.hucha_eta", { when: until(f, dayMs(P.eta.full), now), early: f.day(P.eta.early), late: f.day(P.eta.late) }) : "";
  return `<div class="hucha${firstPlay() ? " play" : ""}${sale ? " burst" : ""}" data-share="${share === null ? "" : +share.toFixed(2)}"><h2>${esc(f.t("now.hucha_title"))}</h2>`
    + `<div class="hucha-body">${pig}<div><p class="hucha-big">${esc(big)}</p>${sale ? "" : `<p class="nx-lbl">${esc(f.t("now.hucha_full"))}</p>`}`
    + (end || eta ? `<p class="note">${esc(end || eta)} <i class="nx-est">${esc(f.t("now.estimate"))}</i></p>` : "") + "</div></div></div>";
}

/** My logtime bonus as a ring of its first tier (50 h): the hours in the window, then what comes next. Yours: the accent. */
function bonusModule(f: Fmt, N: any): string {
  if (!N) return "";
  if (N.bonus_paused) return `<div class="ring-mod"><h2>${esc(f.t("now.ring_title"))}</h2><p class="nx-lbl">${esc(f.t("now.bonus_paused"))}</p><p class="note">${esc(f.t("now.bonus_paused_sub"))}</p></div>`;
  const b = (N.bonus || [])[0];
  if (!b) return "";
  const r = b.state === "ready" ? 1 : b.hours > 0 ? Math.max(0, Math.min(1, (b.window_h || 0) / b.hours)) : 0, L = 2 * Math.PI * 44;
  const next = b.state === "ready" ? f.t("now.bonus_ready", { have: f.num(b.window_h, 1) })
    : b.state === "cooldown" && b.from ? f.t("now.bonus_cooldown", { last: f.stamp(Date.parse(b.last)), from: f.stamp(Date.parse(b.from)) })
    : b.until ? f.t("now.bonus_short", { need: f.num(b.need_h, 1), until: f.stamp(Date.parse(b.until)) }) : "";
  return `<div class="ring-mod" data-ring="${+r.toFixed(2)}"><h2>${esc(f.t("now.ring_title"))}</h2><div class="ring-body">`
    + `<svg class="ring" viewBox="0 0 100 100" role="img" aria-label="${esc(f.t("now.ring_aria", { have: f.num(b.window_h, 1), hours: b.hours }))}">`
    + `<circle class="rt" cx="50" cy="50" r="44"/><circle class="rv" cx="50" cy="50" r="44" stroke-dasharray="${(L * r).toFixed(1)} ${L.toFixed(1)}" transform="rotate(-90 50 50)"/>`
    + `<text x="50" y="50" text-anchor="middle">${esc(`${f.num(b.window_h, 1)}h`)}</text><text class="rs" x="50" y="66" text-anchor="middle">${esc(f.t("now.ring_of", { hours: b.hours }))}</text></svg>`
    + `<div><p class="nx-lbl">${esc(f.t("now.bonus", { points: f.num(b.points), hours: b.hours }))}</p><p class="note">${esc(next)}</p></div></div></div>`;
} // core's examSlug: the count's week keeps exams apart from projects

/** You and 42 Madrid (owner, 2026-12-01): each of your figures beside 42 Madrid's, so the campus reads as the measure of
 * yours: the weekly count's last week (Monday to Sunday) and the hourly figures; "·" where there is none to compare. */
function youMadrid(f: Fmt, N: any, M: any, S: any, rank: string | null, o: NowOpts): Section {
  const p = N?.profile || {}, W = S?.week, P = S?.pool, pts = N?.points;
  const DOT = "·", known = !!N, inWeek = (x: any) => !!W && x.validated === true && String(x.marked || "").slice(0, 10) >= W.from && String(x.marked || "").slice(0, 10) <= W.to;
  const mine: any[] = (N?.projects || []).filter(inWeek);
  const cell = (v: string, sub = "") => v === DOT ? `<td class="ym-none">${DOT}</td>` : `<td><b>${esc(v)}</b>${sub ? `<small>${esc(sub)}</small>` : ""}</td>`;
  const sameWeek = !!W && pts?.week_from === W.from;
  const given = !pts ? [DOT] : sameWeek ? [f.num(pts.given_week)] : [f.num(pts.given_7d), f.t("now.ym_7d")];
  const pool = P?.state === "sale" ? [f.t("now.ym_sale")] : P?.state === "filling" && P.capacity?.median && P.net != null ? [f.pct(Math.max(0, P.net), P.capacity.median), f.t("now.ym_pool")] : [DOT];
  const coal = N?.coalition;
  const rows: [string, string[], string[]][] = [
    [f.t("now.ym_level"), [p.level != null ? f.level(p.level) : DOT, f.t("now.ym_level_sub", { milestone: rank ? f.t(`groups.${rank}`) : "–", grade: p.grade || "–" })],
      M?.level_median != null ? [f.level(M.level_median), f.t("now.ym_median", { n: f.num(M.students) })] : [DOT]],
    [f.t("now.ym_given"), given, W ? [nb(f, W.per_student, 1), f.t("now.ym_per_student")] : [DOT]],
    [f.t("now.ym_passed"), [W && known ? f.num(mine.filter((x) => !EXAM.test(x.slug || "")).length) : DOT], W ? [nb(f, W.passed), f.t("now.ym_in_all")] : [DOT]],
    [f.t("now.m_exams"), [W && known ? f.num(mine.filter((x) => EXAM.test(x.slug || "")).length) : DOT], W ? [nb(f, W.exams_passed), f.t("now.ym_in_all")] : [DOT]],
    [f.t("now.m_out"), [DOT], W ? [nb(f, W.outstanding), f.t("now.ym_in_all")] : [DOT]],
    [f.t("now.on_campus"), [known ? f.t(p.on_campus ? "now.yes" : "now.no") : DOT], M?.on_campus != null ? [f.num(M.on_campus), f.t("now.ym_people")] : [DOT]],
    [f.t("now.points"), [p.correction_point != null ? f.num(p.correction_point) : DOT], pool],
    ...(coal?.name ? [[coal.name, [coal.place ? f.t("now.place", { place: coal.place, of: coal.of }) : f.num(coal.score)], [DOT]] as [string, string[], string[]]] : []),
    [f.t("now.wallet"), [p.wallet != null ? `${f.num(p.wallet)} ₳` : DOT], [DOT]],
  ];
  const head = `<thead><tr><td></td><th scope="col">${esc(f.t("now.you"))}</th><th scope="col">${esc(f.t("now.ym_madrid"))}</th></tr></thead>`;
  const body = rows.map(([k, you, madrid]) => `<tr><th scope="row">${esc(k)}</th>${cell(you[0], you[1])}${cell(madrid[0], madrid[1])}</tr>`).join("");
  const action = o.busy
    ? `<p class="note nx-reading" role="status">${esc(f.t("now.full_reading"))}</p>`
    : o.full ? ""
    : `<button class="btn primary nx-full" type="button" data-full>${esc(f.t("now.full"))}</button><p class="note">${esc(f.t("now.full_note"))}</p>`;
  const week = W ? `<span class="count"><span class="sep"> · </span>${esc(f.t("now.ym_week", { from: f.day(W.from), to: f.day(W.to) }))}</span>` : "";
  const note = W ? `<p class="note">${esc(f.t("now.m_note", { from: f.day(W.from), to: f.day(W.to) }))}</p>` : "";
  return { id: "you-madrid", nav: f.t("now.ym_title"), html: `<section id="you-madrid" class="ym-wrap"><h2>${esc(f.t("now.ym_title"))}${week}</h2>`
    + `<table class="ym">${head}<tbody>${body}</tbody></table>${note}<div class="ym-action">${action}</div></section>` };
}

export function nowPage(pg: Page, N: any, M: any, S: any, o: NowOpts): Section[] {
  const madrid = o.madrid ?? MADRID;
  const f = pg.f, rank = myRank(N?.extras);
  const projects: any[] = N?.projects || [];
  const valid = projects.filter((x) => x.validated === true);

  const fresh = [N?.generated ? f.t("now.fresh", { you: f.stamp(Date.parse(N.generated)), next: f.clock(Date.parse(N.generated) + 36e5) }) : f.t("now.fresh_reading")];
  if (S?.generated_at) fresh.push(f.t("now.fresh_madrid", { when: f.stamp(Date.parse(S.generated_at)) }));

  const list = N ? rows(f, N, S, o.now) : [];
  const who = (w: Row["who"]) => f.t(w === "you" ? "now.who_you" : "now.who_madrid");
  const state = (r: Row) => r.live ? `<span class="nx-live"><i aria-hidden="true"></i>${esc(r.state || "")}</span>`
    : r.est ? `<i class="nx-est">${esc(f.t("now.estimate"))}</i>` : esc(r.state || "");
  const table = list.length
    ? `<table class="nx-table"><thead class="visually-hidden"><tr><th scope="col">${esc(f.t("now.c_when"))}</th><th scope="col">${esc(f.t("now.c_what"))}</th>`
      + `<th scope="col">${esc(f.t("now.c_who"))}</th><th scope="col">${esc(f.t("now.c_state"))}</th></tr></thead><tbody>`
      + list.map((r, i) => `<tr${i === 0 ? ' class="nx-first"' : ""}><th scope="row" class="nx-when">${esc(r.when)}</th>`
        + `<td class="nx-what"><b>${esc(r.what)}</b><span>${esc(r.sub)}</span></td><td class="nx-who nx-${r.who}">${esc(who(r.who))}</td><td class="nx-state">${state(r)}</td></tr>`).join("")
      + "</tbody></table>"
    : `<p class="note">${esc(N ? f.t("now.nothing") : f.t("now.fresh_reading"))}</p>`;

  const top = [huchaModule(f, S?.pool, o.now), bonusModule(f, N)].filter(Boolean);
  const out: Section[] = [{ id: "next", nav: f.t(madrid ? "now.next" : "now.next_you"), html: `<section id="next" class="nx"><p class="nx-fresh">${fresh.map(esc).join("<br>")}</p>`
    + (top.length ? `<div class="nx-top">${top.join("")}</div>` : "") + `<h2>${esc(f.t(madrid ? "now.next" : "now.next_you"))}</h2>${table}</section>` }, ...(madrid ? [youMadrid(f, N, M, S, rank, o)] : [])];

  const reached = rank === "outer-core" || rank === "alumni" ? 7 : rank ? +rank.slice(5) : -1;
  const dots = Array.from({ length: 7 }, (_, i) => `<i class="${i < reached ? "on" : i === reached ? "now" : ""}" title="${esc(f.t(`groups.rank-0${i}`))}"></i>`).join("");
  const doing = projects.filter((x) => x.status !== "finished" && x.validated !== true).length;
  const recent = [...valid].sort((a, b) => String(b.marked || "").localeCompare(String(a.marked || "")));
  const chip = (x: any) => `<li>${esc(x.name)}${x.mark != null ? ` <b>${esc(String(x.mark))}</b>` : ""}</li>`;
  const done = recent.length
    ? `<ul class="nx-chips">${recent.slice(0, 12).map(chip).join("")}${recent.length > 12
      ? `<li class="nx-more"><details class="pop" data-float><summary>${esc(f.t("common.plus_more", { n: recent.length - 12 }))}</summary><div class="pop-panel"><ul>${recent.slice(12).map(chip).join("")}</ul></div></details></li>` : ""}</ul>`
    : `<p class="note">${esc(f.t("now.done_none"))}</p>`;
  out.push({ id: "holy-done", nav: f.t("now.done"), html: `<section id="holy-done" class="nx-foot">`
    + (!madrid ? "" : `<div><h2>${esc(f.t("now.holy"))}</h2><div class="nx-holy-row"><p class="nx-dots" aria-hidden="true">${dots}</p>`
    + `<a class="btn primary nx-holy-btn" href="${PATHS.holygraph}">${esc(f.t("now.holy_open"))}</a></div>`
    + `<p class="nx-lbl">${esc(f.t("now.holy_line", { done: f.num(valid.length), doing: f.num(doing) }))}</p></div>`)
    + `<div><h2>${esc(f.t("now.done"))}<span class="count"><span class="sep"> · </span>${esc(f.num(valid.length))}</span></h2>${done}</div></section>` });
  return out;
}
