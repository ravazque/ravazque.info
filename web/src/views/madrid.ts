// The Campus side (owner, 2026-11-26): 42 Madrid as the weekly count sees it, apart from your own pages. Summary (last
// week, the twelve before it, who is here) and Exams (how each exam of both tracks and of the Piscine goes, and you);
// Projects and Piscine are holygraph.ts' campus figures. Every figure under 5 people says so; every tip says how it counts.
import { esc, safeColor, tipAttr } from "../lib/h";
import { vbars, legend, S2, S2_SOFT, GOOD, BAD } from "../lib/charts";
import { table, type Col } from "../lib/table";
import { cohortsSection } from "./holygraph";
import { standingsList } from "./coalition";
import { huchaModule } from "./now";
import { ONLY_MADRID, type Page, type Section, cols, block, info, section } from "./page";

type Count = number | null | undefined;
const num = (v: Count) => v ?? 0;

/** "16 – 22 Nov 2026" */
const span = (pg: Page, from: string, to: string) => `${pg.f.day(from).replace(/ \d{4}$/, "")} – ${pg.f.day(to)}`;

/** No count yet (or one from before the figures asked for): one line saying so. */
const none = (pg: Page, id: string): Section[] => [{ id, nav: "", html: section(id, pg.f.t("campus.none_title"), `<p class="note">${esc(pg.f.t("campus.none"))}</p>`) }];

/** When the figures were counted and when they are counted again (every Monday). */
const when = (pg: Page, S: any) => `<p class="note">${esc(pg.f.t("campus.when", { date: pg.f.stamp(Date.parse(S.generated_at)) }))}</p>`;

/** Campus · Summary: last week in six figures, the twelve weeks before it, then who is here by start year. */
export function summaryPage(pg: Page, S: any): Section[] {
  const f = pg.f;
  // the four coalitions, live (owner, 2026-12-01: moved here from your Coalition page), with or without a count
  const coal: Section | null = S?.coalitions?.length ? { id: "coalitions", nav: f.t("standing.coalitions"),
    html: section("coalitions", f.t("standing.coalitions"), ONLY_MADRID ? coalitionWeeks(pg, S.coalitions, S.coalition_weeks || [])
      : cols(block("coalitions", standingsList(pg, S.coalitions)))) } : null;
  if (!S?.generated_at) return [...none(pg, "week"), ...(coal ? [coal] : [])];
  const n = (v: Count) => (v === null ? f.t("holy.under5") : f.num(num(v)));
  const out: Section[] = [];
  const W = S.week;
  if (W) {
    const how = (key: string) => ["---", `# ${f.t("campus.how")}`, ...(f.raw(key) as string[]), f.t("campus.how_optout"), f.t("campus.how_under5")];
    const mod = (title: string, value: string, sub: string, tip: string[]) =>
      `<div${tipAttr([`${title} · ${span(pg, W.from, W.to)}`, ...tip].join("\n"))}><h3>${esc(title)}</h3><p class="v">${value}</p>${sub ? `<p class="s">${esc(sub)}</p>` : ""}</div>`;
    const exams = num(W.exams_passed) + num(W.exams_failed);
    const mods = [
      mod(f.t("campus.w_evals"), esc(n(W.evaluations)), W.per_student != null ? f.t("campus.w_per", { n: f.num(W.per_student, 1) }) : "",
        [f.t("campus.t_evals", { n: n(W.evaluations), per: W.per_student != null ? f.num(W.per_student, 1) : f.t("holy.under5"), students: n(W.students) }), ...how("campus.how_evals")]),
      mod(f.t("campus.w_passed"), esc(n(W.passed)), "", [f.t("campus.t_passed", { n: n(W.passed) }), ...how("campus.how_projects")]),
      mod(f.t("campus.w_failed"), esc(n(W.failed)), "", [f.t("campus.t_failed", { n: n(W.failed) }), ...how("campus.how_projects")]),
      mod(f.t("campus.w_exams"), esc(n(W.exams_passed)), f.t("campus.w_exams_sub", { failed: n(W.exams_failed) }),
        [f.t("campus.t_exams", { passed: n(W.exams_passed), failed: n(W.exams_failed), share: W.exams_passed != null && W.exams_failed != null && exams ? f.pct(num(W.exams_passed), exams) : "–" }), ...how("campus.how_exams")]),
      mod(f.t("campus.w_out"), esc(n(W.outstanding)), f.t("campus.w_flags", { n: n(W.negative_flags) }),
        [f.t("campus.t_out", { out: n(W.outstanding), flags: n(W.negative_flags) }), ...how("campus.how_flags")]),
      mod(f.t("campus.w_bh"), esc(n(W.blackholed)), "", [f.t("campus.t_bh", { n: n(W.blackholed) }), ...how("campus.how_bh")]),
    ];
    out.push({ id: "week", nav: f.t("campus.week"), html: section("week", f.t("campus.week"),
      ONLY_MADRID ? weekLine(pg, W, how) + when(pg, S) : `<div class="kpis six">${mods.join("")}</div>${when(pg, S)}`, { count: span(pg, W.from, W.to) }) });
    const top = ONLY_MADRID ? leadersSection(pg, W) : null;
    if (top) out.push(top);
  } else out.push({ id: "week", nav: f.t("campus.week"), html: section("week", f.t("campus.week"), `<p class="note">${esc(f.t("campus.week_pending"))}</p>${when(pg, S)}`) });
  const weeks: any[] = S.weeks || [];
  if (weeks.length) {
    const labels = weeks.map((w) => f.day(w.from).replace(/ \d{4}$/, ""));
    const v = (k: string) => weeks.map((w) => num(w[k]));
    const tip = (w: any, lines: string[]) => [f.t("campus.t_week", { from: f.day(w.from) }), ...lines].join("\n");
    const evals = vbars(f, labels, [[f.t("campus.w_evals"), v("evaluations"), S2]], { label: f.t("campus.trend_evals"), four: true,
      tips: weeks.map((w) => tip(w, [f.t("campus.t_evals_week", { n: n(w.evaluations) })])), emptyText: f.t("campus.none") });
    const projects = vbars(f, labels, [[f.t("campus.w_passed"), v("passed"), GOOD], [f.t("campus.w_failed"), v("failed"), BAD]], { label: f.t("campus.trend_projects"), four: true,
      tips: weeks.map((w) => tip(w, [f.t("campus.t_passed", { n: n(w.passed) }), f.t("campus.t_failed", { n: n(w.failed) })])), colTips: true, emptyText: f.t("campus.none") });
    out.push({ id: "trend", nav: f.t("campus.trend"), html: section("trend", f.t("campus.trend"), cols(
      block("trend-evals", evals, f.t("campus.trend_evals"), f.t("campus.trend_evals_note")),
      `<div class="block" data-panel="trend-projects"><div class="block-head"><h3>${esc(f.t("campus.trend_projects"))} ${info(f.t("campus.trend_projects_note"))}</h3>`
        + `${legend([[f.t("campus.w_passed"), GOOD], [f.t("campus.w_failed"), BAD]])}</div>${projects}</div>`)) });
  }
  const pool = poolSection(pg, S.pool);
  if (ONLY_MADRID) { // stats: the money and the race first, the long trends after (owner, 2026-12-03)
    if (pool) out.splice(out.findIndex((x) => x.id === "trend") < 0 ? out.length : out.findIndex((x) => x.id === "trend"), 0, pool);
    if (coal) out.splice(out.findIndex((x) => x.id === "trend") < 0 ? out.length : out.findIndex((x) => x.id === "trend"), 0, coal);
  } else {
    if (pool) out.push(pool);
    if (coal) out.push(coal);
  }
  const p = S.people;
  if (p) out.push({ id: "people", nav: f.t("campus.people"), html: section("people", f.t("campus.people"),
    `<p class="hg-lead">${esc(f.t("holy.people_line", { total: n(p.total), active: n(p.by_state?.active), bh: n(p.by_state?.blackholed), tr: n(p.by_state?.transcender), al: n(p.by_state?.alumni), in: n(p.by_state?.inactive) }))}</p>`
    + `<p class="note">${esc(f.t("campus.people_note"))}</p>`) });
  const cohorts = cohortsSection(pg, S);
  if (cohorts) out.push(cohorts);
  return out;
}

/** The 42cursus' evaluation points pool (core.PoolSummary, read after Monday's count): how full it is by inference, when it
 * fills, last week day by day, the 26 weeks before and the last sales. 42 shows none of it: every figure is an estimate. */
function poolSection(pg: Page, P: any): Section | null {
  if (!P?.state) return null;
  const f = pg.f, C = P.capacity, pts = (v: number) => f.num(Math.round(v));
  const lines: string[] = [];
  let meter = "";
  if (P.state === "sale") lines.push(f.t("pool.sale", { start: f.day(P.sale.start), full: f.day(P.sale.full), refunded: pts(P.sale.refunded) }));
  const end = P.state === "sale" && P.sale.eta_end;
  if (end) lines.push(f.t(f.day(end.early) === f.day(end.late) ? "pool.sale_end_one" : "pool.sale_end", { end: f.day(end.end), early: f.day(end.early), late: f.day(end.late), drain: pts(P.sale.drain.median), low: pts(P.sale.drain.low), high: pts(P.sale.drain.high) }));
  else if (!C || P.net == null) lines.push(f.t("pool.no_capacity"));
  else {
    lines.push(f.t("pool.filling", { share: f.pct(P.net, C.median), net: pts(P.net), cap: pts(C.median), since: f.day(P.since) }));
    lines.push(!P.eta ? f.t("pool.no_eta") : P.net >= C.median ? f.t("pool.eta_now")
      : f.t(f.day(P.eta.early) === f.day(P.eta.late) ? "pool.eta_one" : "pool.eta", { rate: f.num(P.rate, 1), full: f.day(P.eta.full), early: f.day(P.eta.early), late: f.day(P.eta.late) }));
    const label = f.t("pool.meter", { net: pts(P.net), cap: pts(C.median) });
    meter = `<span class="meter" role="img" aria-label="${esc(label)}"${tipAttr(label)}><i style="width:${Math.min(100, (100 * Math.max(0, P.net)) / C.median).toFixed(1)}%"></i></span>`;
  }
  const head = ONLY_MADRID
    ? `<div class="pool-top">${huchaModule(f, P.sale ? { ...P, sale: { ...P.sale, eta_end: null } } : P, Date.now())}<div class="pool-say"><p class="hg-lead">${esc(lines[0])}</p>${meter}`
      + `${lines[1] ? `<p class="pool-eta">${esc(lines[1])}</p>` : ""}<p class="note">${esc(f.t("pool.how"))}</p></div></div>`
    : `<p class="hg-lead">${esc(lines[0])}</p>${meter}${lines[1] ? `<p class="note">${esc(lines[1])}</p>` : ""}<p class="note">${esc(f.t("pool.how"))}</p>`;
  const week = table(f, [
    { k: "day", t: f.t("pool.c_day"), nw: true, f: (d: any) => esc(f.day(d.day)) },
    { k: "donated", t: f.t("pool.given"), num: true, f: (d: any) => esc(pts(d.donated)) },
    { k: "refunded", t: f.t("pool.refunded"), num: true, f: (d: any) => esc(pts(d.refunded)) },
    { k: "sale", t: f.t("pool.on_sale"), f: (d: any) => (d.sale ? esc(f.t("pool.on_sale")) : "–") },
  ], P.week || [], { label: f.t("pool.week") });
  const weeks: any[] = P.weeks || [];
  const chart = vbars(f, weeks.map((w) => f.day(w.from).replace(/ \d{4}$/, "")), [[f.t("pool.given"), weeks.map((w) => w.donated), S2], [f.t("pool.refunded"), weeks.map((w) => w.refunded), S2_SOFT]],
    { label: f.t("pool.weeks"), fmt: pts, colTips: true, tips: weeks.map((w) => [f.t("campus.t_week", { from: f.day(w.from) }), `${f.t("pool.given")}: ${pts(w.donated)}`, `${f.t("pool.refunded")}: ${pts(w.refunded)}`].join("\n")), emptyText: f.t("campus.none") });
  const sales = table(f, [
    { k: "start", t: f.t("pool.c_start"), nw: true, f: (r: any) => esc(f.day(r.start)) },
    { k: "end", t: f.t("pool.c_end"), nw: true, f: (r: any) => esc(f.day(r.end)) },
    { k: "full", t: f.t("pool.c_full"), nw: true, f: (r: any) => esc(f.day(r.full)) },
    { k: "filled", t: f.t("pool.c_filled"), num: true, f: (r: any) => esc(r.filled == null ? "–" : pts(r.filled)) },
    { k: "refunded", t: f.t("pool.c_refunded"), num: true, f: (r: any) => esc(pts(r.refunded)) },
  ], [...(P.sales || [])].reverse(), { label: f.t("pool.sales") });
  const detail = cols(
    block("pool-week", `<div class="table-wrap">${week}</div>`, f.t("pool.week"), f.t("pool.week_note")),
    `<div class="block" data-panel="pool-weeks"><div class="block-head"><h3>${esc(f.t("pool.weeks"))} ${info(f.t("pool.weeks_note"))}</h3>`
      + `${legend([[f.t("pool.given"), S2], [f.t("pool.refunded"), S2_SOFT]])}</div>${chart}</div>`)
    + block("pool-sales", `<div class="table-wrap">${sales}</div>`, f.t("pool.sales"), f.t("pool.sales_note"))
    + saleEnds(pg, P.sale_ends);
  return { id: "pool", nav: f.t("pool.title"), html: section("pool", f.t("pool.title"), head
    + (ONLY_MADRID ? `<details class="fold"><summary>${esc(f.t("pool.fold"))}</summary>${detail}</details>` : detail)) };
}

/** Each announced sale's start and its end told two ways, with how many cases back it (owner, 2026-12-02; core.SaleEnd):
 * the last booking that still paid its corrector double, and the last day evaluations under an hour paid double. */
function saleEnds(pg: Page, ends: any[] | undefined): string {
  if (!ends?.length) return "";
  const f = pg.f, when = (s: string) => `${f.day(s.slice(0, 10))} ${s.slice(11, 16)}`;
  const items = ends.map((e) => `<li><b>${esc(f.t("pool.end_start", { start: when(e.start) }))}</b>`
    + (e.ongoing ? `<span>${esc(f.t("pool.end_going"))}</span>`
      : `<span>${esc(e.booked_end ? f.t("pool.end_booked", { end: when(e.booked_end) }) : f.t("pool.end_unknown"))}</span>`
        + (e.short_end ? `<span class="note">${esc(f.t("pool.end_short", { day: f.day(e.short_end), n: f.num(e.short_n) }))}</span>` : "")
        + `<span class="note">${esc(f.t("pool.end_samples", { n: f.num(e.samples || 0), refunds: e.refund_end ? f.day(e.refund_end) : "–" }))}</span>`) + "</li>").join("");
  return block("pool-ends", `<ul class="pool-ends">${items}</ul>`, f.t("pool.ends"), f.t("pool.ends_note"));
}

type Exam = { slug: string; name: string; registered?: Count; passed?: Count; attempts?: Count; failed_attempts?: Count; first_try?: Count; tries?: Count[]; median_days?: number | null };

const RANK = /^(?:42next-)?exam-rank-0(\d)$/;

/** The sitting half of those who passed needed at most: 1, 2, 3 or "4+" (from how many passed at each). */
function medianTries(tries: Count[]): string {
  const t = tries.map(num), total = t.reduce((a, b) => a + b, 0);
  let run = 0;
  for (let i = 0; i < t.length; i++) if ((run += t[i]) >= total / 2) return i === 3 ? "4+" : `${i + 1}`;
  return "–";
}

/** Campus · Exams: each exam of the C and Python Common Core (how many fail, pass the first time, how long it takes, you),
 * then the Piscine's. */
export function examsPage(pg: Page, S: any): Section[] {
  const f = pg.f;
  if (!S?.generated_at) return none(pg, "exams-c");
  const n = (v: Count) => (v === null ? f.t("holy.under5") : v === undefined ? "–" : f.num(v));
  const share = (a: Count, b: Count) => (a === null || b === null ? f.t("holy.under5") : num(b) ? f.pct(num(a), num(b)) : "–");
  const ratio = (a: Count, b: Count) => (a === null || b === null || !num(b) ? null : num(a) / num(b));
  // yours, from your report: the sitting you passed it in, or how many you have sat
  const mine = new Map<string, any>(pg.allProjects.filter((p: any) => p.exam).map((p: any) => [p.slug, p]));
  const you = (e: Exam) => {
    const p = mine.get(e.slug);
    if (!p?.attempts?.length) return "";
    const at = p.attempts.findIndex((a: any) => a.validated === true);
    return at >= 0 ? f.t("campus.you_passed", { n: at + 1 }) : f.plural(p.attempts.length, "campus.you_sat");
  };
  const triesBar = (e: Exam) => {
    const t = (e.tries || []).map(num), total = t.reduce((a, b) => a + b, 0);
    if (!total || (e.tries || []).some((x) => x === null)) return `<span class="note">${esc(total ? f.t("holy.under5") : "–")}</span>`;
    const lines = [e.name, f.t("campus.t_tries", { median: medianTries(e.tries!) }), "---",
      ...t.map((v, i) => f.t(i === 3 ? "campus.t_try_more" : "campus.t_try", { n: i + 1, count: f.num(v), share: f.pct(v, total) })), "---", `# ${f.t("campus.how")}`, f.t("campus.how_tries")];
    return `<span class="tries-bar"${tipAttr(lines.join("\n"))} role="img" aria-label="${esc(lines.slice(0, 2).join(". "))}">${t.map((v, i) => `<i class="t${i + 1}" style="flex-grow:${v}"></i>`).join("")}</span>`;
  };
  const colsOf = (withYou: boolean): Col<Exam>[] => [
    { k: "name", t: f.t("col.exam"), nw: true },
    { k: "registered", t: f.t("campus.c_registered"), num: true, f: (e) => esc(n(e.registered)) },
    { k: "passed", t: f.t("campus.c_passed"), num: true, nw: true, sv: (e) => ratio(e.passed, e.registered), f: (e) => esc(e.passed === null ? n(null) : `${share(e.passed, e.registered)} · ${n(e.passed)}`) },
    { k: "attempts", t: f.t("campus.c_sittings"), num: true, f: (e) => esc(n(e.attempts)) },
    { k: "failed_attempts", t: f.t("campus.c_failed"), num: true, sv: (e) => ratio(e.failed_attempts, e.attempts), f: (e) => esc(share(e.failed_attempts, e.attempts)) },
    { k: "first_try", t: f.t("campus.c_first"), num: true, sv: (e) => ratio(e.first_try, e.passed), f: (e) => esc(share(e.first_try, e.passed)) },
    { k: "tries", t: f.t("campus.c_tries"), ph: true, sv: (e) => medianTries(e.tries || []), f: triesBar },
    { k: "median_days", t: f.t("campus.c_days"), num: true, f: (e) => esc(e.median_days == null ? "–" : f.num(e.median_days, Number.isInteger(e.median_days) ? 0 : 1)) },
    ...(withYou ? [{ k: "you", t: f.t("campus.c_you"), nw: true, sv: (e: Exam) => you(e), f: (e: Exam) => esc(you(e) || "–") }] : []),
  ];
  const head = (title: string, note: string) => `<h2>${esc(title)} ${info(note)}</h2>`;
  const out: Section[] = [];
  const tries = `<ul class="sb-key">${[1, 2, 3, 4].map((i) => `<li><i class="tries-key t${i}"></i>${esc(f.t(i === 4 ? "campus.k_try_more" : "campus.k_try", { n: i }))}</li>`).join("")}</ul>`;
  for (const track of ["c", "python"] as const) {
    const rows: Exam[] = (S.projects || []).filter((p: any) => p.track === track && RANK.test(p.slug)).sort((a: any, b: any) => a.slug.localeCompare(b.slug));
    if (!rows.length) continue;
    // the hardest: the most sittings that failed, among the exams with a share to show
    const hard = rows.filter((e) => ratio(e.failed_attempts, e.attempts) !== null).sort((a, b) => ratio(b.failed_attempts, b.attempts)! - ratio(a.failed_attempts, a.attempts)!)[0];
    const lede = hard ? f.t("campus.exams_lede", { exam: hard.name, failed: share(hard.failed_attempts, hard.attempts), first: share(hard.first_try, hard.passed), days: hard.median_days == null ? "–" : f.num(hard.median_days, 1) }) : "";
    const tbl = table(f, colsOf(!ONLY_MADRID), rows, { label: f.t(`campus.exams_${track}`), sort: ["name", 1] });
    out.push({ id: `exams-${track}`, nav: f.t(`campus.exams_${track}`), html: section(`exams-${track}`, "",
      (lede ? `<p class="lede">${esc(lede)}</p>` : "") + tries + `<div class="table-wrap">${tbl}</div>`, { head: head(f.t(`campus.exams_${track}`), f.t("campus.exams_note")) }) });
  }
  const pis: any[] = (S.piscine?.projects || []).filter((p: any) => /^c-piscine-(?:exam-0\d|final-exam)$/.test(p.slug)).sort((a: any, b: any) => a.slug.localeCompare(b.slug));
  if (pis.length) {
    const tbl = table(f, [
      { k: "name", t: f.t("col.exam"), nw: true, f: (e: any) => esc(String(e.name).replace(/^C Piscine /, "")) },
      { k: "registered", t: f.t("campus.c_registered"), num: true, f: (e: any) => esc(n(e.registered)) },
      { k: "passed", t: f.t("campus.c_passed"), num: true, sv: (e: any) => ratio(e.passed, e.registered), f: (e: any) => esc(e.passed === null ? n(null) : `${share(e.passed, e.registered)} · ${n(e.passed)}`) },
      { k: "median_mark", t: f.t("campus.c_mark_piscine"), num: true, f: (e: any) => esc(e.median_mark == null ? "–" : f.num(e.median_mark)) },
    ], pis, { label: f.t("campus.exams_piscine"), sort: ["name", 1] });
    out.push({ id: "exams-piscine", nav: f.t("campus.exams_piscine"), html: section("exams-piscine", "", `<div class="table-wrap">${tbl}</div>${when(pg, S)}`,
      { head: head(f.t("campus.exams_piscine"), f.t("campus.exams_piscine_note")) }) });
  }
  return out.length ? out : none(pg, "exams-c");
}

/** stats (owner, 2026-12-03): last week as one typeset line, each figure at poster size beside what it counts, then the
 * exams by rank; every figure keeps its tip saying how it counts. */
function weekLine(pg: Page, W: any, how: (key: string) => string[]): string {
  const f = pg.f, n = (v: Count) => (v === null ? f.t("holy.under5") : f.num(num(v)));
  const item = (v: Count, label: string, tip: string[], cls = "") =>
    `<li class="wl-i${cls}"${tipAttr([`${label} · ${span(pg, W.from, W.to)}`, ...tip].join("\n"))}><b>${esc(n(v))}</b><span>${esc(label)}</span></li>`;
  const items = [
    item(W.evaluations, f.t("campus.w_evals"), [f.t("campus.t_evals", { n: n(W.evaluations), per: W.per_student != null ? f.num(W.per_student, 1) : f.t("holy.under5"), students: n(W.students) }), ...how("campus.how_evals")]),
    item(W.passed, f.t("campus.w_passed"), [f.t("campus.t_passed", { n: n(W.passed) }), ...how("campus.how_projects")], " good"),
    item(W.failed, f.t("campus.w_failed"), [f.t("campus.t_failed", { n: n(W.failed) }), ...how("campus.how_projects")], " bad"),
    item(W.exams_passed, f.t("campus.w_exams"), [f.t("campus.t_exams", { passed: n(W.exams_passed), failed: n(W.exams_failed),
      share: W.exams_passed != null && W.exams_failed != null && num(W.exams_passed) + num(W.exams_failed) ? f.pct(num(W.exams_passed), num(W.exams_passed) + num(W.exams_failed)) : "–" }), ...how("campus.how_exams")]),
    ...(W.transcended !== undefined ? [item(W.transcended, f.t("campus.w_trans"), [f.t("campus.t_trans"), ...how("campus.how_projects")])] : []),
    item(W.outstanding, f.t("campus.w_out"), [f.t("campus.t_out", { out: n(W.outstanding), flags: n(W.negative_flags) }), ...how("campus.how_flags")]),
    item(W.blackholed, f.t("campus.w_bh"), [f.t("campus.t_bh", { n: n(W.blackholed) }), ...how("campus.how_bh")]),
  ];
  const ranks = Object.entries(W.exams || {}).sort(([a], [b]) => a.localeCompare(b));
  const exams = ranks.length ? `<div class="wl-exams"><h3>${esc(f.t("campus.w_exams_rank"))}</h3><ul>${ranks.map(([r, e]: [string, any]) => {
    const label = f.t("campus.rank_n", { n: r.slice(-2) });
    return `<li${tipAttr(`${label} · ${f.t("campus.t_rank", { passed: n(e.passed), failed: n(e.failed) })}`)}><b>${esc(label)}</b>`
      + `<span class="ok">${esc(f.t("campus.rank_passed", { n: n(e.passed) }))}</span><span>${esc(f.t("campus.rank_failed", { n: n(e.failed) }))}</span></li>`;
  }).join("")}</ul></div>` : "";
  return `<ul class="week-line">${items.join("")}</ul>${exams}`;
}

/** stats: last week's leaders, three each, by login (policy v11; the opted-out never). */
function leadersSection(pg: Page, W: any): Section | null {
  const f = pg.f, T = W?.top;
  if (!T || (!T.evaluators?.length && !T.projects?.length)) return null;
  const list = (title: string, rows: { login: string; n: number }[], unit: string) => `<div class="ld"><h3>${esc(title)}</h3>`
    + (rows.length ? `<ol>${rows.map((r) => `<li><b class="ld-n">${esc(f.num(r.n))}</b><span class="ld-who">${esc(r.login)}</span><span class="ld-u">${esc(f.plural(r.n, unit))}</span></li>`).join("")}</ol>`
      : `<p class="note">${esc(f.t("campus.lead_none"))}</p>`) + "</div>";
  return { id: "leaders", nav: f.t("campus.leaders"), html: section("leaders", f.t("campus.leaders"),
    `<div class="leaders">${list(f.t("campus.lead_evals"), T.evaluators || [], "campus.lead_evals_u")}${list(f.t("campus.lead_projects"), T.projects || [], "campus.lead_projects_u")}</div>`
    + `<p class="note">${esc(f.t("campus.lead_note"))}</p>`, { count: span(pg, W.from, W.to) }) };
}

/** stats: the four coalitions live, with the points each gained last week and so far this week (the scores the server
 * keeps on Monday, core.CoalitionWeeks), then the weeks before as bars in each coalition's colour. */
function coalitionWeeks(pg: Page, C: any[], weeks: { from: string; scores: Record<string, number>; late?: boolean }[]): string {
  const f = pg.f, last = weeks[weeks.length - 1], prev = weeks[weeks.length - 2];
  // a gain only between two Mondays a week apart, both read on time: a week first read mid-week (a start then) or a week
  // missing between two would show a short or a double week as one
  const whole = (a: any, b: any) => !a.late && !b.late && Date.parse(a.from) - Date.parse(b.from) === 7 * 864e5;
  const gain = (a: any, b: any, name: string) => (a && b && whole(a, b) && a.scores[name] != null && b.scores[name] != null ? a.scores[name] - b.scores[name] : null);
  const signed = (v: number | null) => (v === null ? "–" : `${v >= 0 ? "+" : ""}${f.num(v)}`);
  const rows = C.map((c: any) => {
    const now = last && last.scores[c.name] != null ? c.score - last.scores[c.name] : null, before = gain(last, prev, c.name);
    return `<tr><th scope="row"><i class="cw-dot" style="background:${safeColor(c.color)}" aria-hidden="true"></i>${esc(c.name)}</th>`
      + `<td class="num">${esc(f.num(c.score))}</td><td class="num">${esc(signed(before))}</td><td class="num cw-now">${esc(signed(now))}</td></tr>`;
  }).join("");
  const table = `<table class="cw"><thead><tr><th scope="col">${esc(f.t("coal.cw_name"))}</th><th scope="col" class="num">${esc(f.t("coal.cw_score"))}</th>`
    + `<th scope="col" class="num">${esc(f.t("coal.cw_last"))}</th><th scope="col" class="num">${esc(f.t("coal.cw_now"))}</th></tr></thead><tbody>${rows}</tbody></table>`;
  const pairs = weeks.slice(1).map((w, i) => ({ from: weeks[i].from, w, p: weeks[i] })).filter((x) => whole(x.w, x.p));
  const chart = pairs.length ? vbars(f, pairs.map((x) => f.day(x.from).replace(/ \d{4}$/, "")),
    C.map((c: any) => [c.name, pairs.map((x) => Math.max(0, gain(x.w, x.p, c.name) ?? 0)), safeColor(c.color)] as [string, number[], string]),
    { label: f.t("coal.cw_weeks"), colTips: true, fmt: (v) => f.num(v), tips: pairs.map((x) => [f.t("campus.t_week", { from: f.day(x.from) }),
      ...C.map((c: any) => `${c.name}: ${signed(gain(x.w, x.p, c.name))}`)].join("\n")), emptyText: f.t("campus.none") }) : "";
  const note = !last ? f.t("coal.cw_wait") : !prev ? f.t("coal.cw_first", { from: f.day(last.from) }) : last.late ? f.t("coal.cw_late") : "";
  return cols(block("coalitions", standingsList(pg, C)), block("coal-weeks", table + (note ? `<p class="note">${esc(note)}</p>` : ""), f.t("coal.cw_title")))
    + (chart ? `<div class="block" data-panel="coal-weeks-chart"><div class="block-head"><h3>${esc(f.t("coal.cw_weeks"))}</h3>`
      + `${legend(C.map((c: any) => [c.name, safeColor(c.color)] as [string, string]))}</div>${chart}</div>` : "");
}
