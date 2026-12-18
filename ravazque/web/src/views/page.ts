// One page's view of the report: the period, the formatter, the query and the shared parts of the stored report.
import type { Fmt } from "../fmt";
import { esc, badge } from "../lib/h";

export type Section = { id: string; nav: string; html: string };
export type Rep = any; // one period's report, as the server stores it (core.Analyze's shape)

export type View = {
  period: string; periods: string[]; default_period: string; light: boolean; seat_days: number | null;
  report: Rep; derive: any; layout: Record<string, { rows: number; seats: number }>; connections: any[]; network: any;
  promo: any; coalitions: any[]; all_projects: any[]; all_cursus?: any[];
  piscine_as_student?: { received: any[]; given: any[] } | null; // the student view only: the Piscine's evaluations from the kickoff on
  madrid?: { size: number; rank: number; top: number } | null; // your place by level in Madrid, live (the server's, hourly)
};

// the band: your pages, then 42 Madrid as the weekly campus count sees it, one page with its tabs (owner, 2026-11-26)
/** 42 Madrid (the weekly counts, the hucha, You and 42 Madrid) and the holy graph: off on main until they ship (owner,
 * 2026-12-03); their code stays, nothing links, asks for or counts them. */
export const MADRID = false;
/** The holy graph page (your graph, its editor and Server stats' import) on its own: on main too (owner, 2026-12-10). */
export const HOLY = true;
const ALL = ["home", "projects", "evaluations", "coalition", "people", "campus", "holygraph", "madrid"] as const; // the Holy graph: the whole window
// main (owner, 2026-12-03): of 42 Madrid, the Cursus' projects alone, "cc" in the band; the holy graph is never in the
// band, Profile's globe opens it (owner, 2026-12-10)
export const pagesFor = (madrid: boolean): readonly PageKey[] => {
  const band = ALL.filter((k) => k !== "holygraph");
  return madrid ? band : [...band.filter((k) => k !== "madrid"), "cc"];
};
export const PAGES = pagesFor(MADRID);
export const CAMPUS_TABS = ["madrid", "exams", "cc", "piscine"] as const;
export type PageKey = (typeof ALL)[number] | (typeof CAMPUS_TABS)[number];
export const onCampus = (k: PageKey | undefined) => (CAMPUS_TABS as readonly string[]).includes(k || "");
/** Before your whole history is read, the band has what the light summary draws, nothing locked or greyed (owner,
 * 2026-11-29): Profile, the holy graph and 42 Madrid; every page once it is read. */
export const SIMPLE: readonly PageKey[] = MADRID ? ["home", "holygraph", "madrid"] : ["home"];
export const bandPages = (simple: boolean): readonly PageKey[] => (simple ? SIMPLE : PAGES);
export const simpleOk = (k: PageKey) => SIMPLE.includes(k) || (MADRID && onCampus(k));
/** The period a page is drawn for: Coalition always shows the student one (coalitions begin with the 42cursus); the
 * chosen one stays in the address for the other pages. */
export const pagePeriod = (key: PageKey, chosen: string) => (key === "coalition" ? "student" : chosen);
export const PATHS: Record<PageKey, string> = {
  home: "/app", projects: "/app/projects", holygraph: "/app/holygraph", evaluations: "/app/evaluations", people: "/app/people", campus: "/app/campus",
  coalition: "/app/coalition", madrid: "/app/madrid", exams: "/app/madrid/exams", cc: "/app/madrid/42cursus", piscine: "/app/madrid/piscine",
};
export const KINDS = ["nice", "rigorous", "interested", "punctuality"];

/** A work experience's part as the pages write it: "Work Experience II - Company Final Evaluation" → "Work Exp. II - …";
 * the whole one keeps its name ("Work Experience II") (owner, 2026-11-10). */
const WORK = /^Work Experience((?: [IVX]+)?)\s+-\s+/;
function workNames(x: any): any {
  if (typeof x === "string") return WORK.test(x) ? x.replace(WORK, "Work Exp.$1 - ") : x;
  if (Array.isArray(x)) return x.map(workNames);
  if (x && typeof x === "object") {
    const out: any = {};
    for (const k in x) out[workNames(k)] = workNames(x[k]);
    return out;
  }
  return x;
}
const shortened = new WeakMap<View, View>();

/** SPIKE: the proposals asked for with ?test=a,b (make dev-live only; production builds never turn one on). */
/** The view's switches this browser keeps (owner, 2026-11-23): the period, Radar | Bars, Skills | RNCP, Received | Given
 * (Over time and the log), everyone or teammates, the circle's mode, "Alive" by your kickoff (Profile's and Projects'
 * apart, 2026-12-18). Filters and searches are not kept. */
const KEPT = ["period", "skills", "domains", "role", "log", "met", "mode", "kick", "kick_projects"];

/** The address's parameters over the ones kept: a page opened without a switch (the brand, Profile, the band's pages) takes
 * the last one chosen; what the address has wins and is kept for next time. */
export function keptParams(query: Record<string, string>, store: { get(k: string): string | null; set(k: string, v: string): void }): Record<string, string> {
  const kept: Record<string, string> = {};
  for (const k of KEPT) {
    if (query[k]) store.set(`view:${k}`, query[k]);
    const v = store.get(`view:${k}`);
    if (v) kept[k] = v;
  }
  return { ...kept, ...query };
}

export const testFlags = (v: unknown) => new Set<string>(import.meta.env.DEV && typeof v === "string" ? v.split(",").filter(Boolean) : []);

export class Page {
  readonly D: Rep;
  readonly period: string;
  readonly v: View;
  // dev: the server holds dev profiles (https://localhost and Vite), never ravazque.info: parts still being tried show there
  constructor(readonly f: Fmt, v: View, readonly key: PageKey, readonly params: Record<string, string>, readonly dev = false) {
    if (!shortened.has(v)) shortened.set(v, workNames(v)); // once per view: a copy, the view as it came stays as it is
    this.v = shortened.get(v)!;
    this.D = this.v.report;
    this.period = this.v.period;
  }

  get light() { return this.v.light === true; }
  /** SPIKE (dev only): ?test=a,b turns proposals on beside the default look, to compare (testFlags; their CSS in a
   * styles/spike.css that main.ts loads in dev alone); the owner picks, the losers and that file go. None open now. */
  is(flag: string) { return testFlags(this.params.test).has(flag); }
  /** The day the period's time series reach ("" for the piscine, which is over): a quiet stretch up to the report's day
   * still shows, as empty days and months. */
  get asOf(): string { return this.period === "piscine" ? "" : (this.D.generated || "").slice(0, 10); }
  get seats() { return this.v.seat_days; }
  get allProjects(): any[] { return this.v.all_projects || this.D.projects; }
  /** Your kickoff: everyone who started the Cursus that week, or (?kick=alive) only who is still in (owner, 2026-12-14).
   * A report read before that day has no alive: everyone's figures meanwhile, and kickStale says to read it again. */
  get kickParam() { return this.key === "projects" ? "kick_projects" : "kick"; } // each page its own
  get kick(): "all" | "alive" { return this.v.promo ? (this.q(this.kickParam, "all", ["all", "alive"]) as "all" | "alive") : "all"; }
  get kickStale(): boolean { return this.kick === "alive" && !this.v.promo?.alive; }
  get promo(): any { return this.kick === "alive" && this.v.promo?.alive ? this.v.promo.alive : this.v.promo; }
  /** The small on/off switch by a kickoff's title (owner, 2026-12-14): on = only who is still in. */
  kickSwitch(target: string): string {
    if (!this.v.promo) return "";
    const on = this.kick === "alive", tip = esc(this.f.t("standing.kick_tip"));
    return `<a class="switch mini kick-sw" role="switch" aria-checked="${on}" aria-label="${tip}" title="${tip}" data-keep`
      + ` href="${esc(this.url(undefined, { [this.kickParam]: on ? "all" : "alive" }))}#${target}"><span class="track"><span class="knob"></span></span>`
      + `<span class="sw-l">${esc(this.f.t("standing.kick_short"))}</span></a>`;
  }

  q(name: string, def = "", allowed?: readonly string[]): string {
    const v = this.params[name] ?? def;
    return allowed && !allowed.includes(v) ? def : v;
  }

  /** This page (or another) with the period kept and some parameters changed; "" removes one. */
  url(page?: PageKey, change: Record<string, string> = {}): string {
    const keep: Record<string, string> = !page || page === this.key ? { ...this.params } : {};
    keep.period = this.period;
    if (testFlags(this.params.test).size) keep.test = this.params.test; // SPIKE: the proposals follow you from page to page
    Object.assign(keep, change);
    const qs = new URLSearchParams(Object.entries(keep).filter(([, v]) => v !== "" && v !== undefined)).toString();
    return PATHS[page || this.key] + (qs ? `?${qs}` : "");
  }

  /** A segmented switch made of links; the app swaps the page in place and keeps the scroll. */
  seg(name: string, options: [string, string][], current: string, label: string, target: string, cls = ""): string {
    return `<div class="seg${cls ? ` ${cls}` : ""}" role="group" aria-label="${esc(label)}">` + options.map(([v, t]) =>
      `<a href="${esc(this.url(undefined, { [name]: v }))}#${target}" data-keep role="button" aria-pressed="${v === current}">${esc(t)}</a>`).join("") + "</div>";
  }
}

export const section = (id: string, title: string, body: string, o: { lede?: string; count?: string; head?: string } = {}) =>
  `<section id="${id}">`
  + (o.head ?? `<h2>${esc(title)}${o.count ? `<span class="count"><span class="sep"> · </span>${esc(o.count)}</span>` : ""}</h2>`)
  + (o.lede ? `<p class="lede">${o.lede}</p>` : "") + body + "</section>";

/** Under a side list with few rows: templates of the rows to come, the first saying what they are. As many as any panel
 * has room for: the list clips them at its base, so they follow its height. Once the rows alone fill it, none. */
const FILL_ROWS = 24;
export const fillRows = (filled: number, label: string) => (filled >= FILL_ROWS ? ""
  : `<li class="fill" aria-hidden="true"><p>${esc(label)}</p>${"<i><b></b><b></b><b></b></i>".repeat(FILL_ROWS)}</li>`);

/** Templates of table rows after a table beside a chart (`<div class="table-wrap fit">`): on a laptop the table takes the
 * chart's height, more rows scroll and the room left shows these, clipped at its base (v2.css). */
export const fillTable = () => `<div class="fill-rows" aria-hidden="true">${"<i></i>".repeat(FILL_ROWS)}</div>`;

/** A project's name within 28 characters, whole words only: the words that fit, then "..." (not counted); a single word
 * longer than that is cut. */
export function shortProject(name: string, max = 28): string {
  if (name.length <= max) return name;
  let out = "";
  for (const w of name.split(" ")) {
    if ((out ? out.length + 1 : 0) + w.length > max) break;
    out += (out ? " " : "") + w;
  }
  return `${out || name.slice(0, max)}...`;
}

/** A project's name in a table: a long one shortened, the whole name one click away (the float of Everyone you met). */
export const projectName = (name: string) => (shortProject(name) === name ? esc(name)
  : `<details class="pop who-pop name-pop" data-float><summary>${esc(shortProject(name))}</summary><div class="pop-panel"><b>${esc(name)}</b></div></details>`);

export const block = (panel: string, body: string, title = "", note = "") =>
  `<div class="block" data-panel="${panel}">${title ? `<h3>${esc(title)}</h3>` : ""}${note ? `<p class="note">${esc(note)}</p>` : ""}${body}</div>`;

/** A block whose key sits on its title's line, at the right: the one place for every chart's key. */
/** The share of the others strictly below you in a standing (ties are not below: a whole kickoff at level 0 is above no
 * one); reports from before the server sent below keep their own figure. */
export const aboveShare = (s: any, old: number) => (typeof s.below === "number" && s.size > 1 ? (100 * s.below) / (s.size - 1) : old);

export const headBlock = (panel: string, title: string, key: string, body: string, note = "") =>
  `<div class="block" data-panel="${panel}"><div class="block-head"><h3>${esc(title)}</h3>${key}</div>${note ? `<p class="note">${esc(note)}</p>` : ""}${body}</div>`;

export const cols = (...blocks: string[]) => `<div class="cols" data-grid>${blocks.join("")}</div>`;

/** A checkbox made of a link (every control is the site's own): the page swaps in place, the box ticked or not. */
export const info = (text: string) =>
  `<span class="info" tabindex="0" role="note" data-tip="${esc(text)}" title="${esc(text)}" aria-label="${esc(text)}"><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="7"/><path d="M8 7.2v4.3M8 4.6v.1"/></svg></span>`;

export const kpis = (items: ([string, string, string[]] | [string, string, string[], string])[]) =>
  `<div class="kpis">${items.map(([k, v, subs, cls]) => `<div${cls ? ` class="${cls}"` : ""}><h3>${esc(k)}</h3><p class="v">${v}</p>${subs.filter(Boolean).map((x) => `<p class="s">${x}</p>`).join("")}</div>`).join("")}</div>`;

export const search = (name: string, value: string, label: string, placeholder: string) =>
  `<label class="field"><span>${esc(label)}</span><input type="search" name="${name}" value="${esc(value)}" placeholder="${esc(placeholder)}" autocomplete="off"></label>`;

/** A filter form: the app reads it on input and puts its fields in the address (keep: the other parameters). */
export const filters = (target: string, body: string) => `<form class="controls" data-filter="${target}">${body}</form>`;

export const select = (name: string, label: string, options: [string, string][], current: string) =>
  `<label class="field"><span>${esc(label)}</span><select name="${name}">${options.map(([v, t]) =>
    `<option value="${esc(v)}"${v === current ? " selected" : ""}>${esc(t)}</option>`).join("")}</select></label>`;

export const radios = (name: string, label: string, options: [string, string][], current: string) =>
  `<div class="seg" role="radiogroup" aria-label="${esc(label)}">${options.map(([v, t]) =>
    `<label><input type="radio" name="${name}" value="${esc(v)}"${v === current ? " checked" : ""}><span>${esc(t)}</span></label>`).join("")}</div>`;

export function noMark(f: Fmt, e: any) {
  return e.no_mark ? esc(f.t(`no_mark.${e.no_mark}`)) : "–";
}

export function flagBadge(f: Fmt, e: any) {
  if (e.outstanding) return badge(f.t("flag.outstanding"), "out");
  if (e.negative_flag) return badge(e.flag || "", "bad");
  return e.flag ? badge(e.flag === "Ok" ? f.t("flag.ok") : e.flag, "ok") : ""; // OK (or any other flag that is not negative) in green
}

/** The negative flags of some evaluations by month (YYYY-MM), each named with how many times, most first. */
export function negativeFlags(evs: any[]): Map<string, string> {
  const by = new Map<string, Map<string, number>>();
  for (const e of evs) {
    if (!e.negative_flag) continue;
    const m = String(e.begin).slice(0, 7), n = e.flag || "?";
    if (!by.has(m)) by.set(m, new Map());
    by.get(m)!.set(n, (by.get(m)!.get(n) || 0) + 1);
  }
  return new Map([...by].map(([m, c]) => [m, [...c].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([n, k]) => (k > 1 ? `${n} ×${k}` : n)).join(", ")]));
}

/** A mark's colour (owner, 2026-11-25): red for a negative flag, a 0 or anything under 80; the counts keep `failed`. */
export const redMark = (e: any) => !!(e.negative_flag || e.negative) || (e.mark !== null && e.mark !== undefined && e.mark < 80);
export const failed = (e: any) => e.negative_flag || (e.mark !== null && e.mark !== undefined && e.mark < 50);

export function myRank(extras: any): string | null {
  const main = (extras?.cursus || []).find((c: any) => c.name === "42cursus");
  if (!main) return null;
  if (main.grade === "Alumni") return "alumni";
  const done = (extras.quests || []).filter((q: any) => q.validated).map((q: any) => q.name as string);
  if (main.grade === "Transcender" || done.includes("Common Core")) return "outer-core";
  const ranks = done.map((n: string) => /^Common Core Rank (\d\d)$/.exec(n)).filter(Boolean).map((m: any) => +m[1]);
  return `rank-${String(ranks.length ? Math.max(...ranks) + 1 : 0).padStart(2, "0")}`;
}

/** The quest that makes you a transcender: the Common Core's Rank 06 (or the whole Common Core), never "Exam Rank 06". */
export const transcendQuest = (quests: any[] | undefined) =>
  (quests || []).find((q: any) => q.validated && (q.name === "Common Core Rank 06" || q.name === "Common Core"));

/** The Common Core track: "python" once the 42Next quest is validated (both tracks share cursus 21), else "c". */
/** A cursus as the site names it (owner, 2026-12-02): the API's "42cursus" is "Cursus"; the others as 42 names them. */
export const cursusLabel = (name: string) => (name === "42cursus" ? "Cursus" : name);

export function myTrack(extras: any): "c" | "python" | null {
  if (!(extras?.cursus || []).some((c: any) => c.name === "42cursus")) return null;
  return (extras.quests || []).some((q: any) => q.name === "42Next" && q.validated) ? "python" : "c";
}

/** 42 renames an account it erased to "3b3-NNNNN": nobody can tell who it was. */
export const erased = (login?: string | null) => /^3b3-\d+$/.test(login || "");

/** A student who asked to be excluded: a label ("Hidden 3"), never a login. */
const hiddenLabel = (login: string) => /^Hidden( \d+)?$/.test(login);

/** A login as shown: an erased account has none ("–"; where no name follows, "Deleted"); a hidden one stays its label;
 * any other opens that student's page on acerezo.top in a new tab, sending nothing else (link false: plain text, as
 * inside a summary that opens a list). */
export const shownLogin = (f: Fmt, login: string, named = true, link = true) =>
  erased(login) ? (named ? "–" : deletedName(f)) : !link || hiddenLabel(login) ? esc(login)
    : `<a class="login-link" href="https://acerezo.top/user/${esc(encodeURIComponent(login))}" target="_blank" rel="noopener noreferrer">${esc(login)}</a>`;

/** The name of an erased account (42 replaces it with placeholder letters): "Deleted", in italics. */
export const deletedName = (f: Fmt) => `<span class="erased">${esc(f.t("who.erased_name"))}</span>`;

/** An ISO instant (any offset) as epoch milliseconds. */
export const msOf = (iso: string) => new Date(iso).getTime();

/** The months from one "YYYY-MM" to another, both included. */
export function monthsBetween(from: string, to: string): string[] {
  const out: string[] = [];
  let [y, m] = from.split("-").map(Number);
  for (let k = `${from}`; k <= to; k = `${y}-${String(m).padStart(2, "0")}`) {
    out.push(k);
    [y, m] = m === 12 ? [y + 1, 1] : [y, m + 1];
  }
  return out;
}

/** Consecutive days and their values carried on to a later day with zeros. */
export function daysTo(days: string[], values: number[], end: string): [string[], number[]] {
  if (!days.length || !end || days[days.length - 1] >= end) return [days, values];
  const d = [...days], v = [...values], t = new Date(`${days[days.length - 1]}T00:00:00Z`);
  for (;;) {
    t.setUTCDate(t.getUTCDate() + 1);
    const k = t.toISOString().slice(0, 10);
    if (k > end) break;
    d.push(k);
    v.push(0);
  }
  return [d, v];
}
