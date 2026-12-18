// Holy graph: the C Piscine, or the Common Core of a track with the Outer Core around it, each project in the state your
// report gives it and a panel with its attempts, flags, XP and how 42 Madrid did on it (the weekly campus count); then the
// campus figures of that graph.
import data from "@data/holygraph.json";
import { cursusGraph, piscineGraph, type HolyData, type HolyState, type Item } from "../lib/holy";
import { esc } from "../lib/h";
import { donut, ringFunnel, splitBars, type Bar, type Ring, type Side } from "../lib/campusviz";
import { Page, type Section, filters, info, myRank, myTrack, search, section, select } from "./page";

/** The built-in holy graph (tools/holygraph/build.py); the owner's from the editor replaces it while a page draws. */
export const BUILT_IN = data as unknown as HolyData;
let G = BUILT_IN;
export const KINDS = ["piscine", "c", "python"] as const;
export type Kind = (typeof KINDS)[number];
const RANKS = ["rank-00", "rank-01", "rank-02", "rank-03", "rank-04", "rank-05", "rank-06"];
const base = (s: string) => s.replace(/^42cursus-/, "");
const ok = (s: HolyState) => s === "done" || s === "bonus";

/** Every slug an item holds. */
const slugsOf = (it: Item): string[] => (typeof it === "string" ? [it] : "chain" in it ? it.chain : it.alt.flatMap(slugsOf));

/** The graphs that are yours (owner, 2026-12-01): the Piscine's if you did it, your track's if you are in the 42cursus. */
export function myKinds(pg: Page): Kind[] {
  // every course you followed (all_cursus): a period's own report lists only its own (the student period drops the Piscine)
  const all = pg.v.all_cursus || pg.D.extras?.cursus || [], names = all.map((c: any) => c.name), out: Kind[] = [];
  if (names.includes("C Piscine")) out.push("piscine");
  if (names.includes("42cursus")) out.push(myTrack({ ...pg.D.extras, cursus: all }) === "python" ? "python" : "c");
  return out.length ? out : ["c"];
}

/** The graph shown: the Piscine's in the Piscine period, else your track's; the switch picks another of yours only. */
export function holyKind(pg: Page): Kind {
  const mine = myKinds(pg);
  return pg.q("graph", pg.period === "piscine" && mine.includes("piscine") ? "piscine" : mine[mine.length - 1], mine) as Kind;
}

/** The state of every project of the graph, from your report: yours when you have it, else what its prerequisites allow. */
function states(pg: Page, kind: Kind) {
  const f_or = ` ${pg.f.t("holy.or")} `;
  const mine = new Map<string, any>();
  for (const p of pg.allProjects) if (p.slug) { mine.set(p.slug, p); if (!mine.has(base(p.slug))) mine.set(base(p.slug), p); }
  const project = (s: string) => mine.get(s) || mine.get(base(s));
  const rank = myRank(pg.D.extras), reached = rank === "outer-core" || rank === "alumni" ? 7 : rank ? RANKS.indexOf(rank) : 0;
  const own = (s: string): HolyState | null => {
    const p = project(s);
    if (!p) return null;
    if (p.validated === true) return (p.mark ?? 0) > 100 ? "bonus" : "done";
    return p.status !== "finished" ? "doing" : "failed";
  };
  const st = new Map<string, HolyState>(), why = new Map<string, [string, Record<string, string | number>]>();
  const name = (s: string) => G.projects[s]?.name || s;
  // a project not in your report: available or not yet, and why (the panel says it: the intra's "Forbidden" in words)
  const set = (s: string, open: boolean, because?: [string, Record<string, string | number>]) => {
    const o = own(s);
    st.set(s, o ?? (open ? "open" : "locked"));
    if (!o && !open && because) why.set(s, because);
  };
  if (kind === "piscine") G.piscine.flat().forEach((s) => set(s, false));
  else {
    G.common_core[kind].forEach((items, k) => items.forEach((it) => {
      const walk = (x: Item, open: boolean) => {
        if (typeof x === "string") set(x, open, ["holy.why_ms", { n: k }]);
        else if ("chain" in x) x.chain.forEach((s, i) => set(s, open && (i === 0 || ok(st.get(x.chain[i - 1])!)),
          !open ? ["holy.why_ms", { n: k }] : ["holy.why_after", { p: name(x.chain[i - 1]) }]));
        else {
          x.alt.forEach((m) => walk(m, open));
          const taken = x.alt.find((m) => slugsOf(m).some((s) => ok(st.get(s)!) || st.get(s) === "doing"));
          if (taken) x.alt.filter((m) => m !== taken).flatMap(slugsOf).forEach((s) => {
            if (st.get(s) === "open" || st.get(s) === "locked") { st.set(s, "other"); why.set(s, ["holy.why_other", { p: slugsOf(taken).map(name).join(", ") }]); }
          });
        }
      };
      walk(it, k <= reached);
    }));
    const parents = new Map<string, string[]>();
    for (const [a, b] of G.outer.edges) parents.set(b, [...(parents.get(b) || []), a]);
    const cc = reached >= 7, seen = new Set<string>();
    const visit = (s: string) => {
      if (seen.has(s)) return;
      seen.add(s);
      (parents.get(s) || []).forEach(visit);
      const box = G.outer.boxes[s];
      if (box) {
        for (const b of box) {
          const ms = b.modules.map((m) => own(m)), done = ms.filter((x) => x && ok(x)).length;
          st.set(b.slug, done && done === ms.length ? "done" : own(b.slug) || ms.some(Boolean) ? (done === ms.length ? "done" : "doing") : cc ? "open" : "locked");
        }
        return;
      }
      const ps = parents.get(s) || [];
      set(s, ps.length ? ps.some((p) => ok(st.get(p) || "locked")) : cc, ps.length ? ["holy.why_after", { p: ps.map(name).join(f_or) }] : ["holy.why_cc", {}]);
    };
    G.outer.roots.forEach(visit);
    G.outer.edges.forEach(([, b]) => visit(b));
  }
  return { st, project, reached, why };
}

/** The campus count's row of a project (by its slug, or the same project under its other slug). */
function campusRow(stats: any, kind: Kind) {
  const rows = new Map<string, any>();
  for (const p of (kind === "piscine" ? stats?.piscine?.projects : stats?.projects) || []) {
    const had = rows.get(base(p.slug));
    rows.set(p.slug, p);
    if (!had || (p.registered ?? 0) > (had.registered ?? 0)) rows.set(base(p.slug), p);
  }
  return (s: string) => rows.get(s) || rows.get(base(s));
}

function panel(pg: Page, s: string, state: HolyState, p: any, row: any, kind: Kind, reasons: string[], because?: [string, Record<string, string | number>]): string {
  const f = pg.f, info = G.projects[s] || { name: s }, out: [string, string][] = [];
  const stText = f.t(kind === "piscine" && state === "locked" ? "holy.st.missed" : `holy.st.${state}`);
  const reason = because ? `<p class="hg-p-why">${esc(f.t(because[0], because[1]))}</p>` : "";
  if (p?.mark != null) out.push([f.t("holy.p.mark"), esc(String(p.mark))]);
  if (p?.validated === true && p.marked) out.push([f.t("holy.p.validated"), esc(f.day(p.marked))]);
  if (p?.days_to_validate != null) out.push([f.t("holy.p.took"), esc(f.t("holy.p.days", { n: f.num(p.days_to_validate, 1) }))]);
  if (info.xp) out.push([f.t("holy.p.xp"), esc(p?.xp_earned ? f.t("holy.p.xp_earned", { xp: f.num(info.xp), earned: f.num(p.xp_earned) }) : f.num(info.xp))]);
  if (info.hours) out.push([f.t("holy.p.hours"), esc(info.hours >= 72 ? f.t("holy.p.days", { n: f.num(Math.round(info.hours / 24)) }) : f.t("holy.p.h", { n: f.num(info.hours) }))]);
  const parents = G.outer.edges.filter(([, b]) => b === s).map(([a]) => G.projects[a]?.name || a);
  if (parents.length) out.push([f.t("holy.p.requires"), esc(parents.join(" · "))]);
  const box = Object.values(G.outer.boxes).flat().find((b) => b.slug === s);
  const mods = box?.modules || G.outer.parts[s] || [];
  const attempts = (p?.attempts || []).map((a: any) => {
    const flags = new Map<string, number>();
    for (const e of a.evaluations || []) if (e.flag) flags.set(e.flag, (flags.get(e.flag) || 0) + 1);
    const fl = [...flags].map(([k, n]) => (n > 1 ? `${k} ×${n}` : k)).join(" · ");
    const when = a.start ? `${f.day(a.start)}${a.closed ? ` → ${f.day(a.closed)}` : ""}` : "";
    const mark = a.mark != null ? `${a.mark}${a.validated === true ? " ✓" : a.validated === false ? " ✗" : ""}` : f.t("holy.st.doing");
    // a failed attempt says what failed it: the negative flag an evaluator gave, or none (marks, the automatic grading)
    const neg = [...new Set((a.evaluations || []).filter((e: any) => e.negative && e.flag).map((e: any) => e.flag))] as string[];
    const failedBy = a.validated === false ? `<span class="${neg.length ? "neg" : "sub"}">${esc(neg.length ? f.t("holy.p.neg_flag", { flag: neg.join(", ") }) : f.t((a.evaluations || []).length ? "holy.p.no_neg" : "holy.p.no_eval"))}</span>` : "";
    return `<li><b>#${esc(a.n)}</b> ${esc(when)} · ${esc(mark)}${failedBy}${fl ? `<span class="sub">${esc(fl)}</span>` : ""}</li>`;
  }).join("");
  let campus = "";
  if (row) {
    const first = row.first_try != null && row.passed ? ` (${Math.round((row.first_try / row.passed) * 100)}% ${f.t("holy.p.first")})` : "";
    const n = (v: number | null | undefined) => (v === null ? f.t("holy.under5") : v === undefined ? "–" : f.num(v));
    const top = reasons.filter((k) => (row.reasons?.[k] || 0) > 0).sort((a, b) => row.reasons[b] - row.reasons[a]).slice(0, 3)
      .map((k) => `${f.t(`holy.reason.${k}`)} ${f.num(row.reasons[k])}`).join(" · ");
    campus = `<p class="hg-p-campus"><b>${esc(f.t("holy.campus"))}</b> ${esc(f.t("holy.p.campus_line", { reg: n(row.registered), passed: n(row.passed) }))}${esc(first)}`
      + `${row.median_days != null ? ` · ${esc(f.t("holy.p.median", { n: f.num(row.median_days, Number.isInteger(row.median_days) ? 0 : 1) }))}` : ""}`
      + `${row.median_mark != null && kind === "piscine" ? ` · ${esc(f.t("holy.p.median_mark", { n: f.num(row.median_mark) }))}` : ""}`
      + `${row.registered && row.passed != null ? ` · ${esc(f.t("holy.p.passed_pct", { n: Math.round((row.passed / row.registered) * 100) }))}` : ""}`
      + `${row.passed_admitted != null && row.passed ? ` · ${esc(f.t("holy.p.admitted_of_passed", { n: Math.round((row.passed_admitted / row.passed) * 100) }))}` : ""}${top ? `<span class="sub">${esc(f.t("holy.p.failed_mostly"))} ${esc(top)}</span>` : ""}${row.logins?.length ? `<span class="sub">${esc(f.t("holy.t.who", { who: row.logins.join(", ") }))}</span>` : ""}</p>`;
  }
  return `<template data-hg-panel="${esc(s)}"><p class="hg-p-head"><b>${esc(info.name)}</b><span class="hg-p-st st-${state}">${esc(stText)}</span></p>` + reason
    + (out.length ? `<dl class="hg-p-facts">${out.map(([k, v]) => `<div><dt>${esc(k)}</dt><dd>${v}</dd></div>`).join("")}</dl>` : "")
    + (attempts ? `<p class="hg-p-sub">${esc(f.t("holy.p.attempts"))}</p><ol class="hg-p-list">${attempts}</ol>` : "")
    + (mods.length ? `<p class="hg-p-sub">${esc(f.t(box ? "holy.p.modules" : "holy.p.parts"))}</p><ul class="hg-p-list">${mods.map((m) => `<li>${esc(G.projects[m]?.name || m)}</li>`).join("")}</ul>` : "")
    + campus + `<p class="hg-p-go"><a class="btn secondary" href="https://projects.intra.42.fr/projects/${encodeURIComponent(s)}" target="_blank" rel="noopener noreferrer">`
    + `${esc(f.t("holy.p.intra"))}</a></p></template>`;
}

/** The graph's section: the switch between the three graphs, the key, the stage and every node's panel. */
function graphSection(pg: Page, kind: Kind, stats: any): Section {
  const f = pg.f, { st, project, reached, why } = states(pg, kind), row = campusRow(stats, kind), reasons: string[] = stats?.reasons || [];
  const name = (s: string) => G.projects[s]?.name || s;
  const look = {
    state: (s: string) => st.get(s) || "locked",
    name,
    label: (s: string) => `${name(s)}: ${f.t(kind === "piscine" && (st.get(s) || "locked") === "locked" ? "holy.st.missed" : `holy.st.${st.get(s) || "locked"}`)}`,
    milestone: (k: number) => reached >= k + 1 || reached >= 7,
  };
  const title = f.t(`holy.kind_${kind}`);
  const svg = kind === "piscine" ? piscineGraph(G, look, title) : cursusGraph(G, kind, look, title);
  const panels = [...st.keys()].map((s) => panel(pg, s, st.get(s)!, project(s), row(s), kind, reasons, why.get(s))).join("");
  const keyStates: HolyState[] = kind === "piscine" ? ["done", "bonus", "failed", "locked"] : ["done", "bonus", "doing", "failed", "open", "locked", "other"];
  // what everyone should know before reading it: the states, what the intra's "Forbidden" is, where it all comes from
  const key = `<ul class="hg-key">${keyStates.map((k) => `<li><i class="st-${k}"></i>${esc(f.t(kind === "piscine" && k === "locked" ? "holy.st.missed" : `holy.st.${k}`))}</li>`).join("")}`
    + `<li>${info(f.t(kind === "piscine" ? "holy.know_piscine" : "holy.know"))}</li></ul>`;
  const zoom = `<div class="hg-zoom">${(["in", "out", "fit"] as const).map((z) => `<button type="button" class="btn secondary" data-hg-zoom="${z}" aria-label="${esc(f.t(`holy.zoom_${z}`))}">${z === "in" ? "+" : z === "out" ? "−" : esc(f.t("holy.zoom_fit"))}</button>`).join("")}</div>`;
  const mine = myKinds(pg), head = mine.length > 1 ? pg.seg("graph", mine.map((k) => [k, f.t(`holy.kind_${k}`)]), kind, f.t("holy.kind_label"), "graph") : "";
  // the whole window, no frame: the switch and the key over the top of it, the zoom at its corner (owner, 2026-11-26)
  return { id: "graph", nav: "", html: `<section id="graph" class="hg-full" aria-label="${esc(title)}"><div class="hg-bar">${head}${key}</div>`
    + `<div class="hg-stage" tabindex="-1">${zoom}${svg}</div><p class="note hg-hint">${esc(f.t("holy.hint"))}</p>${panels}</section>` };
}

/** The title of a campus page's first section, with the switch between the tracks it can show. */
const kindSwitch = (pg: Page, kind: Kind, title: string, kinds: readonly Kind[], tip = "") => kinds.length < 2 ? `<h2>${esc(title)}${tip ? ` ${info(tip)}` : ""}</h2>`
  : `<div class="panel-head"><h2>${esc(title)}${tip ? ` ${info(tip)}` : ""}</h2>${pg.seg("graph", kinds.map((k) => [k, pg.f.t(`holy.kind_${k}`)]), kind, pg.f.t("holy.kind_label"), "madrid", "kind-seg")}</div>`;

// ---- the campus figures (the weekly count): rings, donuts and 100% bars instead of long tables

/** The reasons, grouped so a bar has a handful of colours (the panel and the tips keep every reason): the negative flags
 * first, the worst first, then the rest (FLAG_GROUPS of them are flags). */
const REASON_GROUPS: [string, string[]][] = [
  ["cheat", ["cheat", "forbidden_function"]], ["tech", ["crash", "leaks", "invalid_compilation", "incomplete_work", "empty_work"]], ["norme", ["norme"]],
  ["other", ["cant_explain", "other_flag"]], ["marks", ["eval_marks"]], ["exam", ["exam"]], ["auto", ["auto_grading"]], ["none", ["no_evaluation"]],
];
const FLAG_GROUPS = 4;

type Count = number | null | undefined;
type Row = { registered?: Count; passed?: Count; failed?: Count; lost_blackhole?: Count; first_try?: Count; median_days?: number | null; median_mark?: number | null; reasons?: Record<string, number | null>;
  in_progress?: Count; in_progress_alumni?: Count; frozen?: Count; closed?: Count; abandoned?: Count; closed_unmarked?: Count; attempts?: Count; failed_attempts?: Count; bonus?: Count; max?: Count; outstanding?: Count; outstanding_3?: Count;
  signed_up_open?: Count; signed_up_gone?: Count; // signed up, nothing handed in: apart from the ring (owner, 2026-12-10)
  logins?: string[] }; // who did a project 1 to 4 people signed up for, never how each did (core/campus.go; owner, 2026-12-10)
/** The reasons an attempt fails that are a negative flag, and those that aren't (core/campus.go reasonOrder). */
const FLAGGED = ["cheat", "forbidden_function", "norme", "leaks", "crash", "invalid_compilation", "empty_work", "incomplete_work", "cant_explain", "other_flag"];
const UNFLAGGED = ["eval_marks", "auto_grading", "exam", "no_evaluation"];
const num = (v: number | null | undefined) => v ?? 0;

/** One project's (or a series') donut: first try, after retries, failed, ran out of days; the share that passed inside. */
/** An outcome's figure: exact (counts from 2026-12-02), else 0 (a hidden one of a count from before). */
const outcome = (r: Row, k: keyof Row & string) => (typeof r[k] === "number" ? (r[k] as number) : 0);

/** Who signed up and handed nothing in (counts from 2026-12-10): apart from the ring, still with it open or gone without
 * handing it in; exact, as every figure of a project (owner, 2026-12-11). */
function pending(pg: Page, r: Row) {
  const total = num(r.signed_up_open) + num(r.signed_up_gone);
  const n = (v: Count) => pg.f.num(num(v));
  return { total, under: total ? pg.f.t("holy.dn_pending", { n: n(total) }) : "",
    tip: total ? pg.f.t("holy.t.pending", { n: n(total), open: n(r.signed_up_open), gone: n(r.signed_up_gone) }) : "" };
}
const withPending = (under: string, p: { under: string }) => [under, p.under].filter(Boolean).join("\n"); // a line each

function projectDonut(pg: Page, name: string, r: Row | undefined, under: string): string {
  const f = pg.f;
  // nobody at 42 Madrid has tried it: the ring's outline alone (who only signed up beneath it); a count before policy v8
  // hid a small project whole
  if (!r || r.registered === 0) {
    const p = r ? pending(pg, r) : { under: "", tip: "" };
    return donut([], "–", name, p.under || f.t("holy.dn_none"), [name, f.t("holy.dn_none"), p.tip].filter(Boolean).join("\n"));
  }
  if (r.registered === null) return donut([{ cls: "few", value: 1, label: "" }], f.t("holy.under5"), name, f.t("holy.dn_few"),
    `${name}\n${f.t("holy.t.few")}${r.logins?.length ? `\n${f.t("holy.t.who", { who: r.logins.join(", ") })}` : ""}`);
  // the whole ring is everyone who handed in (owner, 2026-12-02 and 12-11): passed with 3 Outstandings in deep green, on the
  // first try in green, after a retry in pale green, failed in red, out of days in the black hole's grey, still on it in
  // slate, the rest (frozen, closed, closed without a mark) the empty track; the share passed in the middle, every figure
  // exact in the tip. shortcut: a count without first_try (before 2026-11-25) shows every pass as a first try
  const reg = num(r.registered), passed = outcome(r, "passed"), out = Math.min(num(r.outstanding_3), passed);
  const retry = r.first_try == null ? 0 : Math.min(passed - out, Math.max(0, passed - num(r.first_try)));
  const failed = outcome(r, "failed"), lost = outcome(r, "lost_blackhole"), open = outcome(r, "in_progress") + outcome(r, "in_progress_alumni");
  const rest = Math.max(0, reg - passed - failed - lost - open);
  return donut([{ cls: "out", value: out, label: "" }, { cls: "pass", value: passed - out - retry, label: "" }, { cls: "retry", value: retry, label: "" },
    { cls: "failed", value: failed, label: "" }, { cls: "lost", value: lost, label: "" }, { cls: "open", value: open, label: "" }, { cls: "none", value: rest, label: "" }], reg < 5 ? f.t("holy.under5") : `${Math.round((100 * passed) / reg)}%`, name, withPending(under, pending(pg, r)), donutTip(pg, name, r)); // fewer than 5 signed up: "< 5" outside, every figure in the tip
}

/** Everything the count knows of a project, worst to best (owner, 2026-11-25): out of days, failed attempts by flag and
 * without one, never passed, still on it, then passed, on the first try, with a bonus, with three Outstandings, how many
 * Outstandings. A figure under 5 says so; one the count doesn't have (an older count) leaves its line out. */
function donutTip(pg: Page, name: string, r: Row): string {
  const f = pg.f, n = (v: Count) => (v === null ? f.t("holy.under5") : f.num(v ?? 0));
  const has = (v: Count) => v !== undefined, some = (v: Count) => v === null || (v ?? 0) > 0;
  const reasons = (keys: string[], key: string) => keys.filter((k) => some(r.reasons?.[k])).map((k) => f.t(key, { why: f.t(`holy.reason.${k}`), n: n(r.reasons![k]) }));
  // where everyone who signed up stands, as shares first: "75% passed · 120"; a figure under 5 says so, with no share; who
  // did how is never said (owner, 2026-12-10): only who did a small project, above
  const share = (key: string, v: Count) => {
    const label = f.t(`holy.o.${key}`);
    return v === null || !r.registered ? `${label[0].toUpperCase()}${label.slice(1)}: ${n(v)}` : `${Math.round((100 * num(v)) / r.registered)}% ${label} · ${f.num(num(v))}`;
  };
  // still on it: the Outer Core's and the Alumni's together (owner, 2026-12-10); shortcut: a hidden part of a count from
  // before 2026-12-02 counts as 0
  const open: Count = r.in_progress === undefined && r.in_progress_alumni === undefined ? undefined
    : r.in_progress === null && !r.in_progress_alumni ? null : num(r.in_progress) + num(r.in_progress_alumni);
  const failing = [...reasons(FLAGGED, "holy.t.flag"), ...reasons(UNFLAGGED, "holy.t.noflag")];
  const passing = [
    has(r.first_try) && f.t("holy.t.first", { n: n(r.first_try) }),
    has(r.bonus) && f.t("holy.t.bonus", { n: n(r.bonus), m: n(r.max) }),
    has(r.outstanding_3) && f.t("holy.t.out3", { n: n(r.outstanding_3) }),
    has(r.outstanding) && f.t("holy.t.out", { n: n(r.outstanding) }),
    r.median_days != null && f.t("holy.t.median", { days: f.num(r.median_days, Number.isInteger(r.median_days) ? 0 : 1), mark: r.median_mark != null ? f.num(r.median_mark) : "–" }),
  ].filter(Boolean) as string[];
  const lines = [
    // a count from 2026-12-10 on counts who handed in; one before, who signed up
    has(r.signed_up_open) ? f.t("holy.t.handed", { reg: n(r.registered), attempts: n(r.attempts) })
      : has(r.attempts) ? f.t("holy.t.signed", { reg: n(r.registered), attempts: n(r.attempts) }) : f.t("holy.t.signed_only", { reg: n(r.registered) }),
    ...(pending(pg, r).tip ? [pending(pg, r).tip] : []),
    ...(r.logins?.length ? [f.t("holy.t.who", { who: r.logins.join(", ") })] : []), "---",
    share("passed", r.passed),
    ...([["failed", r.failed], ["lost", r.lost_blackhole], ["open", open], ["frozen", r.frozen], ["closed", r.closed], ["gone", r.abandoned], ["unmarked", r.closed_unmarked]] as [string, Count][])
      .filter(([, v]) => has(v)).map(([k, v]) => share(k, v)), // every outcome the count has, 0 included: every tip reads the same (owner, 2026-12-02)
    ...(has(r.failed_attempts) || failing.length ? ["---", `# ${f.t("holy.t.failed_attempts", { n: has(r.failed_attempts) ? n(r.failed_attempts) : "–" })}`, ...failing] : []),
    ...(passing.length ? ["---", `# ${f.t("holy.t.how_passed")}`, ...passing] : []),
  ];
  return [name, ...lines].join("\n");
}

/** The figures of a series of modules added up (CPP 00–04: every attempt of the five). */
function seriesRow(rows: (Row | undefined)[]): Row | undefined {
  const rs = rows.filter(Boolean) as Row[];
  if (!rs.length) return undefined;
  const sum = (k: keyof Row) => rs.reduce((a, r) => a + num(r[k] as number), 0);
  return { registered: sum("registered"), passed: sum("passed"), failed: sum("failed"), lost_blackhole: sum("lost_blackhole"), first_try: sum("first_try"),
    in_progress: sum("in_progress"), in_progress_alumni: sum("in_progress_alumni"), frozen: sum("frozen"), closed: sum("closed"), abandoned: sum("abandoned"), closed_unmarked: sum("closed_unmarked"),
    ...(rs.some((r) => r.signed_up_open !== undefined) ? { signed_up_open: sum("signed_up_open"), signed_up_gone: sum("signed_up_gone") } : {}) };
}

function reasonParts(rows: (Row | undefined)[]) {
  return REASON_GROUPS.map(([key, rs]) => ({ key, value: rows.reduce((a, r) => a + rs.reduce((b, k) => b + num(r?.reasons?.[k]), 0), 0) }));
}

/** Why attempts fail: a bar per group of projects and one for them all, the negative flags left of the axis; a box per group
 * of reasons narrows it, with shortcuts to the negative flags alone or the rest alone (owner, 2026-12-11). */
/** The title with the rule each failed attempt is counted by in its tip, not a line under it (owner, 2026-12-11). */
const whyHead = (f: Page["f"]) => `<h2>${esc(f.t("holy.why"))} ${info(f.t("holy.why_note"))}</h2>`;

function whyBars(pg: Page, groups: [string, (Row | undefined)[]][], target = "why"): string {
  const f = pg.f, all = REASON_GROUPS.map(([k]) => k);
  const off = new Set(pg.q("whyx", "").split(",").filter((k) => all.includes(k)));
  const open = pg.q("whyo", "", ["", "1"]) === "1"; // the reasons' list stays open while you tick through it
  const href = (keys: string[], keep = true) => `${pg.url(undefined, { whyx: keys.join(","), whyo: keep ? "1" : "" })}#${target}`;
  const flagKeys = all.slice(0, FLAG_GROUPS), restKeys = all.slice(FLAG_GROUPS);
  const same = (keys: string[]) => keys.length === off.size && keys.every((k) => off.has(k));
  // the shortcuts close the reasons' list (owner, 2026-12-11): Page.seg would keep whyo
  const now = same([]) ? "" : same(restKeys) ? restKeys.join(",") : same(flagKeys) ? flagKeys.join(",") : "-";
  const presets = `<div class="seg" role="group" aria-label="${esc(f.t("holy.why_show"))}">` + ([["", f.t("holy.why_all")], [restKeys.join(","), f.t("holy.side_flag")], [flagKeys.join(","), f.t("holy.side_noflag")]] as const)
    .map(([v, t]) => `<a href="${esc(href(v ? v.split(",") : [], false))}" data-keep role="button" aria-pressed="${v === now}">${esc(t)}</a>`).join("") + "</div>";
  // a multiple choice of the reasons (owner, 2026-12-11): each with its colour and its count of failed attempts, a side at once
  const everyRow = groups.flatMap(([, rs]) => rs), total = reasonParts(everyRow);
  // what a group of several flags holds, flag by flag (owner, 2026-12-11): "Crash 1,200 · Leaks 300 …", none at 0
  const sub = (k: string, rows: (Row | undefined)[]) => {
    const keys = REASON_GROUPS.find(([g]) => g === k)?.[1] || [];
    return keys.length < 2 ? "" : keys.map((r) => [r, rows.reduce((a, x) => a + num(x?.reasons?.[r]), 0)] as const).filter(([, v]) => v)
      .sort((a, b) => b[1] - a[1]).map(([r, v]) => `${f.t(`holy.reason.${r}`)} ${f.num(v)}`).join(" · ");
  };
  const box = (on: boolean) => `<svg viewBox="0 0 16 16" aria-hidden="true"><rect x="1.5" y="1.5" width="13" height="13"/>${on ? '<path d="M4.5 8.2l2.4 2.4 4.6-5"/>' : ""}</svg>`;
  const opt = (k: string) => `<li><a class="why-opt" href="${esc(href(off.has(k) ? [...off].filter((x) => x !== k) : [...off, k]))}" data-keep role="checkbox" aria-checked="${!off.has(k)}">`
    + `${box(!off.has(k))}<i class="sb-${k}" aria-hidden="true"></i><span>${esc(f.t(`holy.rg.${k}`))}</span><b>${esc(f.num(total.find((p) => p.key === k)?.value || 0))}</b>`
    + "</a></li>";
  const col = (label: string, keys: string[]) => {
    const allOn = keys.every((k) => !off.has(k));
    const flip = allOn ? [...new Set([...off, ...keys])] : [...off].filter((k) => !keys.includes(k));
    return `<div class="why-col"><p><span>${esc(label)}</span><a href="${esc(href(flip))}" data-keep>${esc(f.t(allOn ? "holy.why_clear" : "holy.why_all"))}</a></p><ul>${keys.map(opt).join("")}</ul></div>`;
  };
  const picked = all.length - off.size;
  // its own row under the switches when open, moving what follows down: everything stays in sight (owner, 2026-12-11)
  const pick = `<a class="why-pick" href="${esc(href([...off], !open))}" data-keep role="button" aria-expanded="${open}"><span>${esc(f.t("holy.why_reasons"))}</span>`
    + `<b>${esc(picked === all.length ? f.t("holy.why_all") : f.t("holy.why_of", { n: picked, total: all.length }))}</b></a>`;
  const form = `<div class="why-filters">${presets}${pick}</div>`
    + (open ? `<div class="why-panel">${col(f.t("holy.side_flag"), flagKeys)}${col(f.t("holy.side_noflag"), restKeys)}</div>` : "");
  if (off.size === all.length) return form + `<p class="note">${esc(f.t("holy.why_none"))}</p>`;
  const shown = ([k]: [string, string[]]) => !off.has(k);
  const bar = (label: string, rows: (Row | undefined)[]): Bar => {
    const every = reasonParts(rows), parts = every.filter((p) => !off.has(p.key));
    const n = parts.reduce((a, p) => a + p.value, 0), of = every.reduce((a, p) => a + p.value, 0);
    // filtered, the lead is what the chosen reasons are of all the row's failed attempts: "flagged" would read 100% on one side
    return { label, count: f.num(n), parts, lead: off.size ? `${of ? Math.round((100 * n) / of) : 0}%` : undefined,
      tip: (k, v, sh) => [`${label} · ${f.t(`holy.rg.${k}`)}: ${f.num(v)} (${Math.round(sh * 100)}%)`, ...sub(k, rows).split(" · ").filter(Boolean)].join("\n") };
  };
  const side = (label: string, gs: [string, string[]][]): Side => ({ label: f.t(label), keys: gs.map(([key]) => ({ key, label: f.t(`holy.rg.${key}`) })) }); // what a group holds is in each part's tip (owner, 2026-12-11)
  return form + splitBars(bar(f.t("holy.sum"), groups.flatMap(([, rs]) => rs)), groups.map(([label, rs]) => bar(label, rs)), side("holy.side_flag", REASON_GROUPS.slice(0, FLAG_GROUPS).filter(shown)),
    side("holy.side_noflag", REASON_GROUPS.slice(FLAG_GROUPS).filter(shown)), { lead: f.t(off.size ? "holy.h_shown" : "holy.h_flag"), count: f.t("holy.h_failed") }, f.t("holy.why"), f.num);
}

/** The Outer Core's branches as the intra draws them, clockwise from the top: each root (a piscine box: its piscines) and
 * every project hanging from it; a project two branches lead to (cc1: ft_yacc and B) is in both. */
export function outerBranches(g: HolyData = G): { root: string; slugs: string[] }[] {
  const kids = new Map<string, string[]>();
  for (const [a, b] of g.outer.edges) kids.set(a, [...(kids.get(a) || []), b]);
  return g.outer.roots.map((root) => {
    const out: string[] = [], seen = new Set<string>();
    const walk = (x: string) => {
      if (seen.has(x)) return;
      seen.add(x);
      out.push(...(g.outer.boxes[x] ? g.outer.boxes[x].map((b) => b.slug) : [x]));
      (kids.get(x) || []).forEach(walk);
    };
    walk(root);
    return { root, slugs: out };
  });
}

/** The Outer Core's groups on the page: the owner's from the editor (outer.groups) and every other project under one
 * heading; without them, each branch of two or more projects and the single ones together. */
function outerGroups(pg: Page): { key: string; name: string; slugs: string[] }[] {
  const branches = outerBranches(), all = [...new Set(branches.flatMap((b) => b.slugs))];
  const own = (G.outer.groups || []).map((g, i) => ({ key: `g${i}`, name: g.name, slugs: g.slugs.filter((s) => G.projects[s]) }));
  if (own.length) {
    const grouped = new Set(own.flatMap((g) => g.slugs)), rest = all.filter((s) => !grouped.has(s));
    return [...own, ...(rest.length ? [{ key: "rest", name: pg.f.t("holy.o_rest"), slugs: rest }] : [])].filter((g) => g.slugs.length);
  }
  const single = branches.filter((b) => b.slugs.length < 2).flatMap((b) => b.slugs);
  return [...branches.filter((b) => b.slugs.length >= 2).map((b) => ({ key: b.root, name: G.projects[b.root]?.name || b.root, slugs: b.slugs })),
    ...(single.length ? [{ key: "single", name: pg.f.t("holy.o_single"), slugs: single }] : [])];
}

function campusSections(pg: Page, kind: "c" | "python", stats: any, glance = true): Section[] {
  const f = pg.f, S = stats;
  if (!S?.people || !S.generated_at) return []; // no count yet, or one of another shape
  const n = (v: number | null | undefined) => (v === null ? f.t("holy.under5") : v === undefined ? "–" : f.num(v));
  const row = campusRow(S, kind), F = S.funnel[kind], people = num(F.people);
  const note = f.t("holy.campus_note", { date: f.stamp(Date.parse(S.generated_at)), requests: f.num(S.requests), time: ((m) => (m >= 60 ? `${Math.floor(m / 60)} h ${String(m % 60).padStart(2, "0")} min` : `${m} min`))(Math.max(1, Math.round(S.seconds / 60))) });
  // where they got: a ring per milestone, filled to the share of the track that reached it, then the black hole on it
  const bhTotal = RANKS.map((m) => num(S.blackhole.by_milestone[m]));
  const rings: Ring[] = RANKS.map((m, i) => {
    const reached = people ? num(F.reached[i]) / people : 0, lost = num(S.funnel.c.people) + num(S.funnel.python.people) ? bhTotal[i] / (num(S.funnel.c.people) + num(S.funnel.python.people)) : 0;
    return { label: `${i}`, reached, lost, tip: f.t("holy.ring_tip", { m: f.t(`groups.${m}`), reached: n(F.reached[i]), share: Math.round(reached * 100), bh: n(S.blackhole.by_milestone[m]) }) };
  });
  const funnel = `<div class="hg-funnel">${ringFunnel(rings, f.num(people), f.t("holy.funnel"))}<div class="hg-funnel-text">`
    + `<p class="hg-lead">${esc(f.t("holy.funnel_lead", { people: n(F.people), track: f.t(`holy.track_${kind}`), m6: Math.round((100 * num(F.reached[6])) / Math.max(1, people)) }))}</p>`
    + `<ul class="sb-key"><li><i class="rf-reached"></i>${esc(f.t("holy.key_reached"))}</li><li><i class="rf-lost"></i>${esc(f.t("holy.key_bh"))}</li></ul>`
    + `<p class="note">${esc(f.t("holy.people_line", { total: n(S.people.total), active: n(S.people.by_state.active), bh: n(S.people.by_state.blackholed), tr: n(S.people.by_state.transcender), al: n(S.people.by_state.alumni), in: n(S.people.by_state.inactive) }))}</p>`
    + (S.people.excluded !== undefined && S.people.excluded !== 0 ? `<p class="note">${esc(f.t("holy.excluded", { n: n(S.people.excluded) }))}</p>` : "")
    + `<p class="note">${esc(note)}</p></div></div>`;
  // every project of the track's milestones as a donut; alternatives side by side; a series of modules as one
  const strips = G.common_core[kind].map((items, k) => {
    const donuts = items.map((it) => {
      if (typeof it === "string") return projectDonut(pg, G.projects[it]?.name || it, row(it), row(it)?.median_days != null ? f.t("holy.dn_days", { n: f.num(row(it)!.median_days!) }) : "");
      if ("chain" in it) {
        const names = it.chain.map((s) => G.projects[s]?.name || s);
        return projectDonut(pg, `${names[0]} – ${names[names.length - 1].split(" ").pop()}`, seriesRow(it.chain.map(row)), f.t("holy.dn_series", { n: it.chain.length }));
      }
      return `<li class="donut-alt" style="--n:${it.alt.length}"><ol>${it.alt.map((m) => typeof m === "string" ? projectDonut(pg, G.projects[m]?.name || m, row(m), f.t("holy.dn_or"))
        : ((ch: string[]) => projectDonut(pg, `${G.projects[ch[0]]?.name || ch[0]} – ${(G.projects[ch[ch.length - 1]]?.name || "").split(" ").slice(-2).join(" ")}`, seriesRow(ch.map(row)), f.t("holy.dn_series", { n: ch.length })))((m as { chain: string[] }).chain)).join("")}</ol></li>`;
    }).join("");
    const rs = items.flatMap(slugsOf).map(row).filter(Boolean) as Row[];
    const avg = rs.length ? Math.round((100 * rs.reduce((a, r) => a + num(r.passed), 0)) / Math.max(1, rs.reduce((a, r) => a + num(r.registered), 0))) : 0;
    return `<div class="hg-strip"><h3>${esc(f.t(`groups.${RANKS[k]}`))}<span class="count"><span class="sep"> · </span>${esc(f.t("holy.strip_avg", { n: avg }))}</span></h3><ol class="donuts" data-roving>${donuts}</ol></div>`;
  }).join("");
  // the Outer Core's projects as the graph draws them (no internship part, no project 42 retired)
  const drawn = new Set([...G.outer.roots, ...G.outer.edges.map(([, x]) => x), ...Object.values(G.outer.boxes).flat().map((b) => b.slug)].map(base));
  const umbrella = new Set(Object.values(G.outer.boxes).flat().filter((b) => b.modules?.length).map((b) => b.slug)); // Rushes: its modules count, not it
  const outer = (S.projects || []).filter((p: any) => p.milestone === "outer-core" && drawn.has(base(p.slug)) && !umbrella.has(p.slug) && num(p.registered) >= 5).sort((a: any, b: any) => num(b.registered) - num(a.registered));
  // the Outer Core: every project the holy graph draws, tried at 42 Madrid or not, branch by branch as on the intra, with a
  // search and a branch to pick (owner, 2026-11-25)
  const groups = outerGroups(pg), oq = pg.q("oq", "").trim().toLowerCase().slice(0, 60);
  const branch = pg.q("branch", "", ["", ...groups.map((b) => b.key)]);
  const pname = (s: string) => G.projects[s]?.name || s;
  const shown = groups.filter((b) => !branch || b.key === branch).map((b) => ({ ...b, slugs: b.slugs.filter((x) => !oq || pname(x).toLowerCase().includes(oq)) })).filter((b) => b.slugs.length);
  const every = [...new Set(groups.flatMap((b) => b.slugs))], tried = every.filter((x) => num(row(x)?.registered) > 0 || row(x)?.registered === null).length;
  const outerForm = filters("outer-core", search("oq", oq, f.t("holy.o_search"), f.t("holy.o_search_ph"))
    + select("branch", f.t("holy.o_branch"), [["", f.t("holy.o_all")], ...groups.map((b) => [b.key, b.name] as [string, string])], branch));
  const outerHtml = outerForm // its lead is the title's tip (owner, 2026-12-10)
    + (shown.length ? shown.map((b) => `<div class="hg-strip"><h3>${esc(b.name)}<span class="count"><span class="sep"> · </span>${esc(f.plural(b.slugs.length, "holy.o_count"))}</span></h3>`
      + `<ol class="donuts" data-roving>${b.slugs.map((x) => {
        // a box of modules (Rushes) is its modules: its own row is an umbrella nobody hands in (owner, 2026-12-11)
        const mods = Object.values(G.outer.boxes).flat().find((bx) => bx.slug === x)?.modules;
        if (mods?.length) return projectDonut(pg, pname(x), seriesRow(mods.map(row)), f.t("holy.dn_series", { n: mods.length }));
        return projectDonut(pg, pname(x), row(x), row(x)?.median_days != null ? f.t("holy.dn_days", { n: f.num(row(x)!.median_days!) }) : "");
      }).join("")}</ol></div>`).join("")
      : `<p class="note">${esc(f.t("holy.o_none"))}</p>`);
  const donutKey = `<ul class="sb-key">${(["out", "pass", "retry", "failed", "lost", "open", "rest"] as const).map((k) => `<li><i class="dn-${k === "rest" ? "none" : k}"></i>${esc(f.t(`holy.dn_${k}`))}</li>`).join("")}`
    + ([["few", "dn_few_key", 'class="dn-few"'], ["nobody", "dn_nobody", "donut empty"]] as const) // only when a ring of theirs is drawn
      .map(([c, t, mark]) => ((strips + outerHtml).includes(mark) ? `<li><i class="dn-${c}"></i>${esc(f.t(`holy.${t}`))}</li>` : "")).join("") + "</ul>";
  // why attempts failed, per milestone and for the Outer Core
  const reasonBars = whyBars(pg, [...G.common_core[kind].map((items, k): [string, (Row | undefined)[]] => [f.t(`groups.${RANKS[k]}`), items.flatMap(slugsOf).map(row)]), [f.t("groups.outer-core"), outer]]);
  // main (owner, 2026-12-03): no At a glance; its C/Python switch and the count's date go to By milestone
  const milestones = glance ? section("by-milestone", f.t("holy.by_milestone"), donutKey + strips)
    : section("by-milestone", f.t("holy.by_milestone"), donutKey + strips, { head: kindSwitch(pg, kind, f.t("holy.by_milestone"), ["c", "python"], note) }); // the count's line a tip (owner, 2026-12-10)
  return [
    ...(glance ? [{ id: "madrid", nav: f.t("holy.glance"), html: section("madrid", f.t("holy.glance"), funnel, { head: kindSwitch(pg, kind, f.t("holy.campus"), ["c", "python"]) }) }] : []),
    { id: "by-milestone", nav: f.t("holy.by_milestone"), html: milestones },
    { id: "outer-core", nav: f.t("groups.outer-core"), html: section("outer-core", f.t("groups.outer-core"), donutKey + outerHtml,
      { head: `<h2>${esc(f.t("groups.outer-core"))} ${info(f.t("holy.o_lead", { n: every.length, tried }))}</h2>` }) },
    { id: "why", nav: f.t("holy.why"), html: section("why", f.t("holy.why"), reasonBars, { head: whyHead(f) }) },
  ];
}

/** Where each start year of the 42cursus stands now (Campus' summary). */
export function cohortsSection(pg: Page, S: any): Section | null {
  const f = pg.f;
  if (!S?.cohorts?.length) return null;
  // where each start year stands now: still here or finished (Alumni furthest from the axis, frozen nearest), the black hole
  const STILL = ["alumni", "transcender", "active", "inactive"], years = new Map<string, Record<string, number>>(), allYears: Record<string, number> = {};
  for (const c of S.cohorts || []) {
    const y = String(c.cohort).slice(0, 4), acc = years.get(y) || {};
    for (const k of [...STILL, "blackholed"]) { acc[k] = (acc[k] || 0) + num(c[k]); allYears[k] = (allYears[k] || 0) + num(c[k]); }
    years.set(y, acc);
  }
  const yearBar = (label: string, acc: Record<string, number>): Bar => ({ label, count: f.num(Object.values(acc).reduce((a, v) => a + v, 0)),
    parts: [...STILL, "blackholed"].map((k) => ({ key: `st-${k}`, value: acc[k] || 0 })),
    tip: (k, v, sh) => `${label} · ${f.t(`holy.state.${k.slice(3)}`)}: ${f.num(v)} (${Math.round(sh * 100)}%)` });
  const yearBars = splitBars(yearBar(f.t("holy.sum"), allYears), [...years].sort((a, b) => b[0].localeCompare(a[0])).map(([y, acc]) => yearBar(y, acc)),
    { label: f.t("holy.side_still"), keys: STILL.map((k) => ({ key: `st-${k}`, label: f.t(`holy.state.${k}`) })) },
    { label: f.t("holy.state.blackholed"), keys: [{ key: "st-blackholed", label: f.t("holy.state.blackholed") }] },
    { lead: f.t("holy.h_still"), count: f.t("holy.h_people") }, f.t("holy.cohorts"), f.num);
  return { id: "cohorts", nav: f.t("holy.cohorts"), html: section("cohorts", f.t("holy.cohorts"), `<p class="note">${esc(f.t("holy.cohorts_note"))}</p>${yearBars}${retention(pg, S.cohorts)}`) };
}

/** Who is still here 3, 6, 12 and 18 months after starting, kickoff month by month, newest first (owner, 2026-12-01: a
 * count from then on), and the average level of who is still here. 42 Madrid's: slate, darker the more stayed. */
function retention(pg: Page, cohorts: any[]): string {
  // a kickoff month under 5 people has nothing to show: left out rather than a row of dots
  const f = pg.f, rows = cohorts.filter((c) => c.retention && c.people != null).sort((a, b) => String(b.cohort).localeCompare(String(a.cohort)));
  if (!rows.length) return "";
  const MONTHS = ["3", "6", "12", "18"];
  let lv = 0, n = 0;
  for (const c of rows) if (c.level_avg != null) { const k = num(c.active) + num(c.transcender); lv += c.level_avg * k; n += k; }
  const label = (k: string) => `${f.monthLabel(k).split(" ")[0]} ${k.slice(0, 4)}`;
  const cell = (v: number | null) => v == null ? `<td class="ret-none">·</td>` : `<td style="--v:${v.toFixed(3)}">${esc(f.pct(v, 1))}</td>`;
  const head = `<thead><tr><th scope="col">${esc(f.t("holy.ret_cohort"))}</th>${MONTHS.map((m) => `<th scope="col">${esc(f.t("holy.ret_col", { n: m }))}</th>`).join("")}`
    + `<th scope="col">${esc(f.t("holy.ret_people"))}</th></tr></thead>`;
  const body = rows.map((c) => `<tr><th scope="row">${esc(label(String(c.cohort)))}</th>${MONTHS.map((m) => cell(c.retention[m])).join("")}`
    + `<td class="ret-n">${c.people == null ? esc(f.t("holy.under5")) : esc(f.num(c.people))}</td></tr>`).join("");
  return `<h3 class="ret-title">${esc(f.t("holy.ret_title"))}</h3>${n ? `<p class="hg-lead">${esc(f.t("holy.ret_level", { level: f.num(lv / n, 1) }))}</p>` : ""}`
    + `<div class="table-wrap"><table class="ret">${head}<tbody>${body}</tbody></table></div><p class="note">${esc(f.t("holy.ret_note"))}</p>`;
}

/** The Piscine's figures: everyone who did it in Madrid, admitted or not: who got in per Piscine, and every day, rush and
 * exam as a donut. */
function piscineSections(pg: Page, stats: any): Section[] {
  const f = pg.f, P = stats?.piscine;
  if (!P?.people) return [];
  const n = (v: number | null | undefined) => (v === null ? f.t("holy.under5") : v === undefined ? "–" : f.num(v));
  const row = campusRow(stats, "piscine");
  const share = num(P.people.total) ? Math.round((100 * num(P.people.admitted)) / num(P.people.total)) : 0;
  const summary = `<div class="hg-funnel">${ringFunnel([{ label: "", reached: share / 100, lost: 0, tip: f.t("holy.adm_tip", { adm: n(P.people.admitted), total: n(P.people.total), share }) }], `${share}%`, f.t("holy.admission"))}`
    + `<div class="hg-funnel-text"><p class="hg-lead">${esc(f.t("holy.piscine_lead", { total: n(P.people.total), adm: n(P.people.admitted), share }))}</p>`
    + (P.people.excluded !== undefined && P.people.excluded !== 0 ? `<p class="note">${esc(f.t("holy.excluded", { n: n(P.people.excluded) }))}</p>` : "")
    + (stats.generated_at ? `<p class="note">${esc(f.t("holy.piscine_note", { date: f.stamp(Date.parse(stats.generated_at)) }))}</p>` : "") + "</div></div>";
  const strip = (title: string, slugs: string[]) => `<div class="hg-strip"><h3>${esc(title)}</h3><ol class="donuts" data-roving>${slugs.map((s) => projectDonut(pg, G.projects[s]?.name.replace(/^C Piscine /, "") || s, row(s),
    row(s)?.median_mark != null ? f.t("holy.dn_mark", { n: f.num(row(s)!.median_mark!) }) : "")).join("")}</ol></div>`;
  const days = G.piscine.slice(0, 2).flat().sort(), [rushes, exams] = [G.piscine[2], G.piscine[3]];
  const donutKey = `<ul class="sb-key">${(["pass", "failed", "rest"] as const).map((k) => `<li><i class="dn-${k === "rest" ? "none" : k}"></i>${esc(f.t(`holy.dn_${k}`))}</li>`).join("")}</ul>`;
  const admBar = (label: string, people: number | null, admitted: number): Bar => ({ label, count: n(people),
    parts: [{ key: "st-active", value: admitted }, { key: "st-piscine", value: num(people) - admitted }],
    tip: (k, v, sh) => `${label} · ${f.t(k === "st-active" ? "holy.admitted" : "holy.not_admitted")}: ${f.num(v)} (${Math.round(sh * 100)}%)` });
  const ps = (P.piscines || []).slice().reverse().filter((p: any) => num(p.people));
  // a Piscine whose admissions aren't out yet (none admitted, within three months of the count) says so, not "0%"
  const at = Date.parse(P.generated_at || stats.generated_at || ""), pending = (p: any) => p.admitted === 0 && at - Date.parse(`${p.cohort}-01`) < 92 * 864e5;
  const adm = splitBars(admBar(f.t("holy.sum"), ps.reduce((a: number, p: any) => a + num(p.people), 0), ps.reduce((a: number, p: any) => a + num(p.admitted), 0)),
    ps.map((p: any) => pending(p) ? { ...admBar(`${p.cohort} · ${f.t("holy.adm_pending")}`, p.people, 0), lead: "–" } : admBar(p.cohort, p.people, num(p.admitted))), { label: f.t("holy.admitted"), keys: [{ key: "st-active", label: f.t("holy.admitted") }] },
    { label: f.t("holy.not_admitted"), keys: [{ key: "st-piscine", label: f.t("holy.not_admitted") }] }, { lead: f.t("holy.admitted"), count: f.t("holy.h_people") }, f.t("holy.piscines"), f.num);
  return [
    { id: "madrid", nav: f.t("holy.glance"), html: section("madrid", f.t("holy.glance"), summary, { head: kindSwitch(pg, "piscine", f.t("holy.campus"), []) }) },
    { id: "by-milestone", nav: f.t("holy.by_project"), html: section("by-milestone", f.t("holy.by_project"), donutKey + strip(f.t("holy.pi_days"), days) + strip(f.t("holy.pi_rushes"), rushes) + strip(f.t("holy.pi_exams"), exams)) },
    { id: "why", nav: f.t("holy.why"), html: section("why", f.t("holy.why"), whyBars(pg, [[f.t("holy.pi_days"), days.map(row)], [f.t("holy.pi_rushes"), rushes.map(row)], [f.t("holy.pi_exams"), exams.map(row)]]), { head: whyHead(f) }) },
    { id: "piscines", nav: f.t("holy.piscines"), html: section("piscines", f.t("holy.piscines"), `<p class="note">${esc(f.t("holy.under5_sums"))}</p>${adm}`) },
  ];
}

/** The Holy graph page: the graph alone over the whole window, yours marked (Profile's button leads here). */
export function holyPage(pg: Page, stats: any, drawn: HolyData | null = null): Section[] {
  G = drawn || BUILT_IN;
  return [graphSection(pg, holyKind(pg), stats)];
}

/** Campus · Projects: a Common Core track's figures (C or Python, yours first) and the Outer Core's. */
export function campusProjectsPage(pg: Page, stats: any, drawn: HolyData | null = null, glance = true): Section[] {
  G = drawn || BUILT_IN;
  // 42 Madrid's: either track, yours first (not holyKind: that one offers only your own graphs)
  return campusSections(pg, pg.q("graph", myTrack(pg.D.extras) === "python" ? "python" : "c", ["c", "python"]) as "c" | "python", stats, glance);
}

/** Campus · Piscine: everyone who did the C Piscine in Madrid. */
export function campusPiscinePage(pg: Page, stats: any, drawn: HolyData | null = null): Section[] {
  G = drawn || BUILT_IN;
  return piscineSections(pg, stats);
}
