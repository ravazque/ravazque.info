// Projects: your level and pace, skills, every project and attempt, exams, technical domains and the cumulative charts.
import { GOOD, S1, S2, type SeatRow, empty, legend, lines, seatbars, vbars } from "../lib/charts";
import { radar, radarTop, type Skill } from "../lib/graphs";
import { ARROW, badge, esc, tipAttr } from "../lib/h";
import { pyRound } from "../fmt";
import { csv, facts, table } from "../lib/table";
import { MADRID, Page, Section, aboveShare, block, cols, filters, headBlock, info, redMark, search, section, select, transcendQuest } from "./page";
import { workExperience } from "./evaluations";
import projectSkills from "@data/project_skills.json";
import tracks from "@data/tracks.json";
import holy from "@data/holygraph.json";

/** The skills 42's transcript associates with each project, by name (the owner's transcript, 2026-11-19: the C track's Common
 * Core and the Outer Core projects in it; "Work Experience" is the internship's, for every part of it). */
const PROJECT_SKILLS = projectSkills as Record<string, string[]>;

/** The students above you in Your promo: the slate faded towards the ground. */
const ABOVE = "color-mix(in oklab, var(--slate) 45%, var(--ground))";

/** The skills 42's transcript gives your validated projects, each with its projects (one project counts in each of its
 * skills; work experience parts take the internship's), most projects first. */
function skillRows(D: any): [string, string[]][] {
  const by = new Map<string, string[]>();
  for (const p of D.projects.filter((p: any) => p.validated === true && !p.exam)) {
    const skills = Object.hasOwn(PROJECT_SKILLS, p.name) ? PROJECT_SKILLS[p.name] : workExperience({ project: p.name }) ? PROJECT_SKILLS["Work Experience"] : [];
    for (const s of skills) by.set(s, [...(by.get(s) || []), p.name]);
  }
  return [...by].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0]));
}

/** The Common Core projects whose skills no transcript has given yet (project_skills.json comes from transcripts the owner
 * was handed), per track, exams left out: the Technical domains tip lists them (owner, 2026-12-02). */
export function unknownSkills(): { c: string[]; python: string[] } {
  const names = (holy as any).projects as Record<string, { name: string }>, py = new Set<string>((tracks as any).python);
  const out = { c: new Set<string>(), python: new Set<string>() };
  for (const [rank, slugs] of Object.entries((tracks as any).common_core as Record<string, string[]>)) {
    if (!rank.startsWith("rank-")) continue;
    for (const slug of slugs) {
      const name = names[slug]?.name;
      if (!name || /exam/i.test(slug) || Object.hasOwn(PROJECT_SKILLS, name)) continue;
      out[py.has(slug) ? "python" : "c"].add(name);
    }
  }
  return { c: [...out.c].sort(), python: [...out.python].sort() };
}

/** The tip's line on the projects whose skills are not known yet, per track (none: nothing). */
const missingSkills = (f: Page["f"]) => {
  const { c, python } = unknownSkills();
  return c.length || python.length ? ` ${f.t("domains.missing", { c: c.join(", ") || "–", python: python.join(", ") || "–" })}` : "";
};

/** The skills radar's levels for the page's period (owner, 2026-11-19: no switch of its own). */
function radarSkills(pg: Page): Skill[] {
  const X = pg.D.extras, cursus = pg.period === "piscine" ? "C Piscine" : "42cursus";
  return X.skills_by_cursus?.[cursus] || (cursus === "42cursus" ? X.skills || [] : []);
}

const PROJECT_GROUPS = ["rank-00", "rank-01", "rank-02", "rank-03", "rank-04", "rank-05", "rank-06", "outer-core", "outside", "piscine"];

const groupLabel = (pg: Page, g: string) => (g === "piscine" ? pg.f.t("track.piscine") : g === "outside" ? pg.f.t("projects.outside") : pg.f.t(`groups.${g}`));

/** The projects of another cursus (a Discovery piscine, a Piscine Reload…), by slug: the ones whose evaluations name
 * some cursus and never the 42cursus. The report files them under Outer Core; one never evaluated can't be told. */
export function outsideCursus(D: any): Set<string> {
  const seen = new Map<string, Set<string>>();
  for (const e of [...(D.received || []), ...(D.given || [])]) {
    if (!seen.has(e.slug)) seen.set(e.slug, new Set());
    for (const c of e.cursus || []) seen.get(e.slug)!.add(c);
  }
  return new Set([...seen].filter(([, cs]) => cs.size && !cs.has("42cursus") && !cs.has("C Piscine")).map(([slug]) => slug));
}

export function projectFilters(pg: Page) {
  const statuses = [...new Set(pg.allProjects.map((p) => p.status).filter(Boolean))] as string[]; // the ones your projects have
  const outside = outsideCursus(pg.D);
  const groupOf = (p: any): string => (p.track !== "piscine" && outside.has(p.slug) ? "outside" : p.group || p.track);
  const milestones = PROJECT_GROUPS.filter((g) => pg.allProjects.some((p) => !p.exam && groupOf(p) === g)); // the ones your projects have
  const years = [...new Set(pg.allProjects.map((p) => (p.marked || p.registered || "").slice(0, 4)).filter(Boolean))].sort().reverse() as string[];
  return {
    track: pg.period, search: pg.q("q", "").slice(0, 80), // the page's period (owner, 2026-11-19: no switch of its own)
    marks: pg.q("marks", "all", ["all", "ok", "bonus", "max", "failed"]), year: pg.q("year", "all", ["all", ...years]),
    years, statuses, status: pg.q("status", "all", ["all", ...statuses]), milestone: pg.q("milestone", "", ["", ...milestones]), milestones, groupOf,
  };
}

export function projectView(projects: any[], fl: ReturnType<typeof projectFilters>) {
  const q = fl.search.trim().toLowerCase();
  const markOk: Record<string, (p: any) => boolean> = {
    ok: (p) => p.validated === true, bonus: (p) => (p.mark || 0) > 100, max: (p) => p.mark === 125,
    failed: (p) => !p.validated && p.mark !== null && p.status === "finished",
  };
  return projects.filter((p) => !p.exam // exams have their own section
    && (fl.track === "all" || (p.track === "piscine") === (fl.track === "piscine"))
    && (!q || p.name.toLowerCase().includes(q)) && (markOk[fl.marks] || (() => true))(p)
    && (!fl.milestone || fl.groupOf(p) === fl.milestone) && (fl.status === "all" || p.status === fl.status) && (fl.year === "all" || (p.marked || p.registered || "").startsWith(fl.year)));
}

function markChip(pg: Page, a: any) {
  const f = pg.f;
  const state = a.validated === true ? "pass" : a.validated === false ? "fail" : a.mark === null ? "open" : "";
  const outcome = a.validated === true ? `, ${f.t("outcome.validated").toLowerCase()}` : a.validated === false ? `, ${f.t("outcome.failed").toLowerCase()}` : "";
  const title = [f.t("projects.attempt_title", { n: a.n }) + outcome, a.start, a.members?.length ? f.t("projects.with", { list: a.members.join(", ") }) : "",
    a.moulinette?.length ? f.t("projects.moulinette", { marks: a.moulinette.map((m: any) => m.mark).join(", ") }) : ""].filter(Boolean).join(" · ");
  return `<span class="mark ${state}" title="${esc(title)}">${esc(a.mark ?? f.t("projects.pending"))}</span>`;
}

/** The CSV downloads: the table as filtered, and the portfolio (validated projects, nobody else's data). */
export function projectsCsv(pg: Page): string {
  const f = pg.f, fl = projectFilters(pg);
  return csv([[f.t("col.project"), f.t("col.track"), f.t("col.group"), f.t("col.status"), f.t("col.final"), f.t("col.attempts"), f.t("col.outstanding"),
    f.t("col.xp"), f.t("col.started"), f.t("col.marked")],
  ...projectView(pg.allProjects, fl).map((p) => [p.name, f.t(`track.${p.track}`), groupLabel(pg, p.group || p.track), p.status, p.mark,
    p.attempts.length, p.outstanding, p.xp_earned, (p.registered || "").slice(0, 10), (p.marked || "").slice(0, 10)])]);
}

export function portfolioCsv(pg: Page): string {
  const f = pg.f, cap = (s: string) => s.slice(0, 1).toUpperCase() + s.slice(1);
  // the skills 42's transcript gives the project (official), else its RNCP domains by name, as the chart says them
  const areas = (row: any[]) => {
    const skills = Object.hasOwn(PROJECT_SKILLS, row[0]) ? PROJECT_SKILLS[row[0]] : workExperience({ project: row[0] }) ? PROJECT_SKILLS["Work Experience"] : null;
    return (skills || String(row[2] || "").split(", ").filter(Boolean).map((k) => cap(f.has(`domains.tag.${k}`) ? f.t(`domains.tag.${k}`) : k))).join(", ");
  };
  return csv([[f.t("col.project"), f.t("col.track"), f.t("col.areas"), f.t("col.started"), f.t("col.marked"), f.t("col.final"), f.t("col.attempts"),
    f.t("col.xp"), f.t("col.team"), f.t("col.days_to_validate")], ...(pg.v.derive?.portfolio || []).map((r: any[]) => [r[0], r[1], areas(r), ...r.slice(3)])]);
}

/** Preview and download, by the section's title; phones have neither (csv-top, owner 2026-11-25). */
const csvButtons = (pg: Page, kind: string, title: string, button: string) =>
  `<span class="head-actions csv-top"><button class="btn secondary" type="button" data-preview="${kind}" data-title="${esc(title)}" aria-haspopup="dialog">${esc(pg.f.t("common.preview"))}</button>`
  + `<button class="btn secondary" type="button" data-download="${kind}">${esc(button)}</button></span>`;

/** One exam try: its mark in green (passed) or red, or a grey "–" when it has none. */
export const tryChip = (f: Page["f"], x: any) =>
  `<span class="mark${x.mark === null || x.mark === undefined ? "" : x.passed ? " pass" : " fail"}" title="${esc(f.day(x.date))}">${esc(x.mark ?? "–")}</span>`;

/** One exam of yours beside 42 Madrid's (the weekly count): its slug from your projects (both tracks name their exams
 * alike: the one with the same sittings and first day), then the share who pass it the first time and the median days.
 * Null with no count, or none for that exam. */
export function examMadrid(pg: Page, e: any, stats: any): { text: string; tip: string } | null {
  const f = pg.f, same = (pg.D.projects || []).filter((p: any) => p.exam && p.name === e.name);
  const mine = same.find((p: any) => p.attempts?.length === e.attempts && String(p.attempts[0]?.start || "").slice(0, 10) === e.tries?.[0]?.date) || same[0];
  const r = mine && (stats?.projects || []).find((p: any) => p.slug === mine.slug);
  const n = (v: number | null | undefined) => (v === null ? f.t("holy.under5") : f.num(v ?? 0));
  const pis = !r && mine && (stats?.piscine?.projects || []).find((p: any) => p.slug === mine.slug); // a Piscine exam: how many passed, the median mark
  if (pis) {
    const passed = pis.passed === null || pis.registered === null ? f.t("holy.under5") : pis.registered ? f.pct(pis.passed ?? 0, pis.registered) : "–";
    const mark = pis.median_mark == null ? "–" : f.num(pis.median_mark);
    return { text: f.t("exams.madrid_piscine", { passed, mark }), tip: [`${e.name} · ${f.t("pages.madrid")}`, f.t("exams.madrid_piscine_tip", { passed, mark, registered: n(pis.registered) }),
      "---", `# ${f.t("campus.how")}`, f.t("exams.madrid_piscine_how")].join("\n") };
  }
  if (!r) return null;
  const first = r.first_try === null || r.passed === null ? f.t("holy.under5") : r.passed ? f.pct(r.first_try ?? 0, r.passed) : "–";
  const days = r.median_days == null ? "–" : f.num(r.median_days, Number.isInteger(r.median_days) ? 0 : 1);
  return { text: f.t("exams.madrid", { first, days }), tip: [`${e.name} · ${f.t("pages.madrid")}`, f.t("exams.madrid_tip", { first, days, registered: n(r.registered) }),
    "---", `# ${f.t("campus.how")}`, f.t("exams.madrid_how")].join("\n") };
}

export function projects(pg: Page, stats: any = null): Section[] {
  const f = pg.f, D = pg.D, X = D.extras;
  const out: Section[] = [];

  // level, pace and the alumni estimate (Home held them in v1)
  // your pace; the level, the validated projects and the alumni date are Profile's (owner, 2026-11-13: nothing twice)
  const pc = D.insights?.pace;
  const lvl: [string, string][] = [];
  if (pc) {
    if (pc.months_since_kickoff !== null && pc.months_since_kickoff !== undefined) lvl.push([f.t("pace.since"), esc(f.plural(pc.months_since_kickoff, "pace.months"))]);
    lvl.push([f.t("pace.xp_month"), f.num(pc.xp_per_month)]);
  }
  // transcenders (owner, 2026-11-23): how long the Common Core took (42cursus kickoff → the Rank 06 quest) and how far the
  // alumni estimate is (Profile's path has the dates); not in the Piscine's view
  const q6 = transcendQuest(X.quests);
  const kick = (pg.v.all_cursus || X.cursus || []).find((c: any) => c.name === "42cursus")?.begin;
  if (q6 && pg.period !== "piscine") {
    const day = (s: string) => Date.parse(String(s).slice(0, 10)), month = 30.44 * 864e5;
    if (kick) lvl.push([f.t("pace.transcended"), esc(f.plural(Math.round((day(q6.validated) - day(kick)) / month), "pace.months"))]);
    const due = pg.v.derive?.alumni_due;
    if (due && !D.profile?.alumnized) {
      const left = due === "paused" ? NaN : day(due) - day(pg.asOf || new Date().toISOString());
      lvl.push([f.t("pace.alumni_in"), esc(due === "paused" ? f.t("profile.paused") : left <= 0 ? f.t("pace.alumni_due")
        : left < 31 * 864e5 ? f.plural(Math.round(left / 864e5), "pace.days_left") : `≈ ${f.plural(Math.round(left / month), "pace.months")}`)]);
    }
  }
  const months = pc?.months || [], promo = pg.promo;
  const xpLabels = months.map((m: any) => f.monthLabel(m.month));
  // the month's XP in bars, the running total in each tip (owner's pick 2026-11-23); four even steps, as Your promo beside it
  const xpChart = vbars(f, xpLabels, [[f.t("pace.xp"), months.map((m: any) => m.xp), S1]], { label: f.t("pace.xp_title"), four: true, colTips: true, fmt: (v) => f.num(v),
    tips: months.map((m: any, i: number) => `${xpLabels[i]}\n${f.t("pace.xp")}: ${f.num(m.xp)}\n${f.t("pace.cumulative")}: ${f.num(m.cumulative)}`), emptyText: f.t("empty.period") });
  out.push({ id: "pace", nav: f.t("nav.pace"), html: section("pace", f.t("pace.title"), `<dl class="facts">${facts(lvl)}</dl>` + cols(headBlock("pace-xp", f.t("pace.xp_title"), "", xpChart),
    // the same shape as XP per month beside it: title and key on one line, then the plot (its sentence is the title's ⓘ)
    promo ? `<div class="block" data-panel="promo"><div class="block-head"><h3>${esc(f.t("standing.promo"))} ${info((pg.kickStale ? f.t("standing.kick_refresh") + " " : "") + f.t(pg.kick === "alive" && !pg.kickStale ? "standing.promo_lede_alive" : "standing.promo_lede", { rank: f.num(promo.rank), size: f.num(promo.size), pct: f.num(aboveShare(promo, promo.percentile), 1) })
      + (promo.tied ? " " + f.plural(promo.tied, "standing.promo_tied") : ""))}</h3>` + pg.kickSwitch("pace")
      + legend([[f.t("standing.below_you"), S2], [f.t("standing.your_level"), S1], [f.t("standing.above_you"), ABOVE]])
      + "</div>" + promoChart(pg, promo) + "</div>" : "")) });

  const show = pg.q("skills", "radar", ["radar", "bars"]); // phones show one of the two (the switch is theirs only)
  const items = radarSkills(pg);
  let skills = empty(f.t("empty.period"));
  if (items.length) {
    const graded = items.filter((s: any) => s.level > 0);
    // rows of squares on the radar's scale, twenty for its top, as Technical domains and the .io draw them (owner, 2026-12-02)
    const top = radarTop(items);
    const bars = seatbars([...graded].sort((x: any, y: any) => y.level - x.level).map((s: any) => ({ label: s.name, n: Math.min(20, Math.round((20 * s.level) / top)),
      end: f.level(s.level), note: "", tip: `${s.name}\n${f.t("domains.level_tip", { level: f.level(s.level), pct: f.num(Math.round((100 * s.level) / top)), top: f.num(top) })}` })),
      { label: f.t("extras.skills_title"), of: 20 });
    skills = `<div class="radar-pair" data-show="${show}"><div class="radar-fig">${radar(f, items, f.t("extras.skills_title"))}</div><div class="radar-bars">${bars}</div></div>`;
  }
  const sw = items.length ? pg.seg("skills", [["radar", f.t("skills.radar")], ["bars", f.t("skills.bars")]], show, f.t("skills.view"), "skills", "phone-only title-line") : "";
  out.push({ id: "skills", nav: f.t("extras.skills_title"), html: section("skills", "", cols(block("skills", skills)),
    { head: `<div class="panel-head"><h2>${esc(f.t("extras.skills_title"))}</h2>${sw}</div>` }) });

  // every project with each attempt
  const fl = projectFilters(pg);
  const rows = projectView(pg.allProjects, fl);
  const evalLine = (e: any) => {
    const state = e.mark === null || e.mark === undefined ? "open" : redMark(e) ? "fail" : "pass";
    const flag = e.outstanding ? " " + badge(f.t("flag.outstanding"), "out") : e.negative ? " " + badge(e.flag || "", "bad") : "";
    return `<li><span class="code">${esc(e.corrector)}</span> <span class="mark ${state}">${esc(e.mark ?? "–")}</span>${flag} <span class="note">${esc(e.begin ? f.dayTime(e.begin) : "")}</span></li>`;
  };
  const detail = (p: any) => {
    if (!p.attempts.length) return "";
    const lis = p.attempts.map((a: any) => `<li><p><b>${esc(f.t("projects.attempt_title", { n: a.n }))}</b> ${markChip(pg, a)} <span class="note">${esc(f.dayTime(a.start))} ${ARROW} `
      + `${esc(a.closed || a.locked ? f.dayTime(a.closed || a.locked) : f.t("projects.tip_open"))}</span></p><p class="note">${esc(a.members?.length ? f.t("projects_table.team", { list: a.members.join(", ") }) : f.t("projects_table.solo"))}</p>`
      + (a.evaluations?.length ? `<ul class="evals">${a.evaluations.map(evalLine).join("")}</ul>` : `<p class="note">${esc(f.t("projects_table.no_evals"))}</p>`) + "</li>").join("");
    const n = p.attempts.length;
    return `<details><summary>${esc(f.t("projects_table.detail", { count: n, n }))}</summary><ol class="attempts">${lis}</ol></details>`;
  };
  const statusName = (s: string) => (f.has(`status.${s}`) ? f.t(`status.${s}`) : s.replace(/_/g, " "));
  const status = (p: any) => esc(statusName(p.status || ""));
  const capital = (s: string) => s.slice(0, 1).toUpperCase() + s.slice(1);
  // one open list, like the evaluation log (owner, 2026-11-13): the milestone is a column and a filter, not a group
  const groupOf = fl.groupOf;
  const filtering = !!fl.search.trim() || fl.marks !== "all" || fl.status !== "all" || fl.year !== "all" || !!fl.milestone;
  const tbl = table(f, [
    { k: "name", t: f.t("col.project"), cls: "proj" },
    { k: "group", t: f.t("log.milestone"), nw: true, hide: true, sv: (p) => PROJECT_GROUPS.indexOf(groupOf(p)), f: (p) => esc(groupLabel(pg, groupOf(p))) },
    { k: "status", t: f.t("col.status"), nw: true, hide: true, f: status },
    { k: "mark", t: f.t("col.final"), num: true, f: (p) => (p.mark !== null && p.mark !== undefined ? esc(p.mark) : "–") },
    { k: "attempts", t: f.t("col.attempts"), s: f.t("abbr.attempts"), cls: "marks-col", sv: (p) => p.attempts.length,
      f: (p) => '<span class="marks">' + p.attempts.map((a: any, i: number) => (i === 0 ? markChip(pg, a) : `<span class="step">${ARROW}${markChip(pg, a)}</span>`)).join("") + "</span>" },
    { k: "outstanding", t: f.t("col.outstanding"), s: f.t("abbr.outstanding"), num: true },
    { k: "xp_earned", t: f.t("col.xp"), num: true, nw: true, f: (p) => `${f.num(p.xp_earned)}<span class="sub">${esc(f.t("projects_table.xp_base", { xp: f.num(p.xp_base) }))}</span>` },
    { k: "first_ms", t: f.t("col.started"), nw: true, hide: true, f: (p) => esc(f.day(p.registered)) },
  ], rows, { label: f.t("projects_table.title"), sort: ["first_ms", -1], sticky: true, detail, empty: f.t("projects_table.none") });
  const form = filters("projects-table",
    search("q", fl.search, f.t("common.search"), f.t("projects_table.search"))
    + select("milestone", f.t("log.milestone"), [["", f.t("log.milestone_all")], ...fl.milestones.map((m) => [m, groupLabel(pg, m)] as [string, string])], fl.milestone)
    + select("status", f.t("projects_table.status"), [["all", f.t("projects_table.status_all")], ...fl.statuses.map((s) => [s, capital(statusName(s))] as [string, string])], fl.status)
    + select("marks", f.t("projects_table.marks"), ["all", "ok", "bonus", "max", "failed"].map((v) => [v, f.t(`projects_table.marks_${v}`)]), fl.marks)
    + select("year", f.t("projects_table.year"), [["all", f.t("projects_table.year_all")], ...fl.years.map((y) => [y, y] as [string, string])], fl.year)
    + (filtering ? `<a class="btn secondary log-clear" href="${esc(pg.url(undefined, { q: "", milestone: "", status: "", marks: "", year: "" }))}" data-keep>${esc(f.t("log.clear"))}</a>` : ""));
  out.push({ id: "projects-table", nav: f.t("nav.projects_table"), html: section("projects-table", f.t("projects_table.title"),
    form + `<div id="projects-table-results">` + cols(`<div class="block" data-panel="projects-table"><div class="table-wrap tall">${tbl}</div></div>`) + "</div>",
    { head: `<div class="panel-head"><h2>${esc(f.t("projects_table.title"))}<span class="count"><span class="sep"> · </span>${esc(f.plural(rows.length, "projects_table.count"))}</span></h2>`
      + `${csvButtons(pg, "projects", f.t("projects_table.title"), f.t("projects_table.csv"))}</div>` }) });
  // the time a project with a fail took you, attempt by attempt (owner, 2026-12-01): its mark and days, the total; the exams
  // a group of their own, Common Core | Outer Core | All, as a list or a chart of bars (owner, 2026-12-10)
  const zone = pg.q("ftz", "all", ["all", "cc", "outer"]), asChart = pg.q("ftv", "list", ["list", "chart"]) === "chart";
  const ft = failedTime(D.projects, Date.now()).filter((x) => zone === "all" || (zone === "cc" ? x.track === "common-core" : x.track === "outer-core"));
  if (ft.length || zone !== "all") {
    const dur = (a: FailedAttempt) => (a.days < 1 ? f.t("projects.fail_under_day") : f.t("projects.fail_days", { n: a.days }));
    // an attempt's tip, a fact a line (owner, 2026-12-11): which one, its mark and outcome, how long, from when to when
    const tip = (x: FailedProject, a: FailedAttempt, i: number) => [f.t("projects.tip_title", { name: x.name, n: i + 1, of: x.attempts.length }),
      `${capital(f.t("projects.tip_mark", { mark: a.mark ?? "–" }))} · ${f.t(`projects.fail_state_${a.state}`)}`, f.plural(a.days, "count.days"),
      ...(a.from ? [f.t("projects.fail_dates", { from: f.day(a.from), to: a.to ? f.day(a.to) : f.t("projects.fail_now") })] : [])].join("\n");
    const chip = (x: FailedProject) => (a: FailedAttempt, i: number) => `${i ? `<span class="ft-step">${ARROW}</span>` : ""}<span class="ft-chip ${a.state}"${tipAttr(tip(x, a, i))}>`
      + `<span><b>${esc(a.mark ?? "–")}</b> · ${esc(dur(a))}</span></span>`;
    const most = Math.max(1, ...ft.map((x) => x.days));
    const body = (x: FailedProject) => asChart
      // the marks always beside the bar, "42 → 100" (owner, 2026-12-11): every row reads the same, the blocks are the days alone
      ? `<span class="ft-track"><span class="ft-bar" style="width:${pyRound(Math.max(x.days, 0.5) / most * 100, 2)}%">${x.attempts.map((a, i) =>
        `<i class="ft-b ${a.state}" style="flex-grow:${Math.max(a.days, 0.5)}"${tipAttr(tip(x, a, i))}></i>`).join("")}</span>`
        + `<span class="ft-out">${x.attempts.map((a) => esc(a.mark ?? "–")).join(ARROW)}</span></span>`
      : `<p class="ft-chips"><span class="ft-more" hidden></span>${x.attempts.map(chip(x)).join("")}</p>`;
    const row = (x: FailedProject) => `<li class="ft-row${asChart ? " chart" : ""}"><p class="ft-head"><b>${esc(x.name)}</b><span>${esc(f.t("projects.fail_line",
      { days: f.plural(x.days, "count.days"), attempts: f.plural(x.attempts.length, "projects.fail_attempts") }))}</span></p>${body(x)}</li>`;
    const exams = ft.filter((x) => x.exam); // every exam, one passed the first time too: Exams' table is gone from here (owner, 2026-12-11)
    const switches = pg.seg("ftz", [["cc", f.t("track.common-core")], ["outer", f.t("track.outer-core")], ["all", f.t("track.all")]], zone, f.t("projects.fail_zone"), "failed-time")
      + pg.seg("ftv", [["list", f.t("projects.fail_list")], ["chart", f.t("projects.fail_chart")]], asChart ? "chart" : "list", f.t("projects.fail_view"), "failed-time");
    // as Technical domains (owner, 2026-12-11): by the title from 600px; on a phone under the title's line, side by side on one row, a 2 px line under
    out.push({ id: "failed-time", nav: f.t("projects.fail_title"), html: section("failed-time", f.t("projects.fail_title"), `<div class="seg-row">${switches}</div>` +
      (ft.length ? `<ul class="ft-list list${asChart ? " ft-chart" : ""}">${ft.filter((x) => !x.exam).map(row).join("")}`
        + (exams.length ? `<li class="ft-group"><h3>${esc(f.t("nav.exams"))}</h3></li>${exams.map(row).join("")}` : "") + "</ul>"
        : `<p class="note">${esc(f.t("empty.period"))}</p>`),
      { head: `<div class="panel-head"><h2>${esc(f.t("projects.fail_title"))}${info(f.t("projects.fail_note"))}</h2><div class="ft-switches">${switches}</div></div>` }) }); // the lede a tip (owner, 2026-12-11)
  }

  const exams = D.insights?.exams || [];
  // only beside 42 Madrid's figures (its column): otherwise Time on projects holds every exam (owner, 2026-12-11)
  if (MADRID) out.push({ id: "exams", nav: f.t("nav.exams"), html: section("exams", f.t("exams.title"), cols(block("exams", `<div class="table-wrap">${table(f, [
    { k: "name", t: f.t("col.exam"), nw: true },
    { k: "passed", t: f.t("col.status"), nw: true, sv: (e) => (e.passed ? 1 : 0), f: (e) => badge(f.t(e.passed ? "exams.passed" : "exams.pending"), e.passed ? "ok" : "") }, // passed: the passed green (deep green is Outstanding)
    { k: "attempts", t: f.t("col.attempts"), s: f.t("abbr.attempts"), num: true }, { k: "best", t: f.t("col.best"), num: true },
    { k: "days_to_pass", t: f.t("col.days_to_pass"), s: f.t("abbr.days_to_pass"), num: true, f: (e) => esc(f.num(e.days_to_pass)) },
    { k: "tries", t: f.t("col.tries"), ph: true, sv: (e) => e.tries.length, f: (e) => '<span class="marks">' + e.tries.map((x: any) => tryChip(f, x)).join("") + "</span>" },
    ...(MADRID ? [{ k: "madrid", t: f.t("pages.madrid"), nw: true, sv: (e: any) => examMadrid(pg, e, stats)?.text ?? "",
      f: (e: any) => { const m = examMadrid(pg, e, stats); return m ? `<span${tipAttr(m.tip)}>${esc(m.text)}</span>` : "–"; } }] : []),
  ], exams, { label: f.t("exams.title"), sort: ["name", 1], empty: f.t("exams.none") })}</div>`
    + (MADRID && exams.length ? `<p class="note"><a href="${esc(pg.url("exams"))}">${esc(f.t("exams.madrid_all"))}</a></p>` : "")))) });

  const [domains, domainsSwitch] = domainsBody(pg);
  out.push({ id: "domains", nav: f.t("domains.title"), html: section("domains", "", domains,
    { head: `<div class="panel-head"><h2>${esc(f.t("domains.title"))} ${info(`${f.t("domains.skills_note")} ${f.t("domains.xp_note")}${missingSkills(f)}`)}</h2>`
      + `<div class="dom-actions"><button class="btn secondary" type="button" data-preview="portfolio" data-title="${esc(f.t("domains.portfolio_title"))}" aria-haspopup="dialog">`
      + `${esc(f.t("domains.transcript_btn"))}</button>${domainsSwitch("dom-head")}</div></div>` }) }); // "Transcript" (owner, 2026-12-11)

  const retries = D.projects.flatMap((p: any) => p.attempts.slice(1).map((a: any) => a.start_ms)).sort((a: number, b: number) => a - b).map((x: number, i: number) => ({ x, y: i + 1 }));
  const validated = D.projects.map((p: any) => p.attempts.find((a: any) => a.validated && a.end_ms)?.end_ms).filter(Boolean)
    .sort((a: number, b: number) => a - b).map((x: number, i: number) => ({ x, y: i + 1 }));
  const cumulative = [block("cum-retries", lines(f, [[f.t("col.retries"), retries, S1]], { label: f.t("projects.cum_title"), emptyText: f.t("empty.period") }), f.t("projects.cum_title"), f.t("projects.cum_note")),
    block("cum-validated", lines(f, [[f.t("outcome.validated"), validated, GOOD]], { label: f.t("projects.validated_title"), emptyText: f.t("empty.period") }), f.t("projects.validated_title"), f.t("projects.validated_note"))];
  // Projects and retries' attempt timeline is gone (owner, 2026-12-10: Time on projects with a fail has a chart): the two
  // cumulative charts alone, in make dev too
  const head = f.t("projects.cum_section");
  out.push({ id: "timeline", nav: head, html: section("timeline", head, cols(...cumulative)) });
  return out;
}

/** Your promo by level, your level's bar in the accent. */
function promoChart(pg: Page, promo: any) {
  const f = pg.f;
  const hist = new Map<number, number>(promo.histogram.map((h: any) => [h.level, h.count]));
  const keys = [...hist.keys()];
  const levels = keys.length ? Array.from({ length: Math.max(...keys) - Math.min(...keys) + 1 }, (_, i) => Math.min(...keys) + i) : [];
  const mine = Math.floor(promo.mine);
  const tips = levels.map((lv) => [f.t("standing.level_tip", { level: lv }), f.plural(hist.get(lv) || 0, "standing.n_students"), ...(lv === mine ? [f.t("standing.you_here")] : [])].join(" · "));
  // below you and above you in two tones, your level marked by a line and "You" (owner's pick 2026-11-20: your bar alone may be a sliver)
  const part = (keep: (lv: number) => boolean) => levels.map((lv) => (keep(lv) ? hist.get(lv) || 0 : 0));
  return vbars(f, levels.map(String), [[f.t("standing.below_you"), part((lv) => lv < mine), S2], [f.t("standing.your_level"), part((lv) => lv === mine), S1],
    [f.t("standing.above_you"), part((lv) => lv > mine), ABOVE]], { label: f.t("standing.promo"), stacked: true, four: true, colTips: true, fmt: (v) => f.num(v), tips, mark: [levels.indexOf(mine), f.t("network.key_me")] });
}

/** Technical domains: the skills 42's transcript gives your validated projects, or the RNCP domains, one at a time (RNCP
 * first when you have any, owner 2026-11-23), each row across the whole width with the projects and the XP they add up to
 * (a project counts in each of its skills or domains). RNCP: a square per validated project, out of the longest list (ten
 * at least). Skills: twenty squares lit by the skill's level on the radar's scale, a square per 5 % (owner, 2026-11-23).
 * Returns the body and the Skills | RNCP switch (by the title from 600px; on phones under the title's line). */
function domainsBody(pg: Page): [string, (cls: string) => string] {
  const f = pg.f, areas: any[] = pg.v.derive?.domains || [];
  const cap = (s: string) => s.slice(0, 1).toUpperCase() + s.slice(1);
  const xpOf = new Map<string, number>(pg.D.projects.filter((p: any) => p.validated === true).map((p: any) => [p.name, p.xp_earned || 0]));
  const lists = {
    skills: skillRows(pg.D).map(([label, projects]) => ({ label, projects, xp: projects.reduce((t, n) => t + (xpOf.get(n) || 0), 0) })),
    rncp: areas.map((a) => ({ label: cap(f.t(`domains.tag.${a.key}`)), projects: a.projects as string[], xp: a.xp as number })),
  };
  const show = pg.q("domains", lists.rncp.length ? "rncp" : "skills", ["skills", "rncp"]) as "skills" | "rncp";
  const radarItems = radarSkills(pg), top = radarTop(radarItems), SQUARES = 20;
  const levelOf = new Map(radarItems.map((s) => [s.name, s.level || 0]));
  const of = show === "skills" ? SQUARES : Math.max(10, ...lists.rncp.map((r) => r.projects.length));
  const rows: SeatRow[] = lists[show].map((r) => ({ ...r, level: levelOf.get(r.label) || 0 }))
    .sort((a, b) => (show === "skills" ? b.level - a.level : 0) || b.projects.length - a.projects.length || b.xp - a.xp).map((r) => {
      const end = f.plural(r.projects.length, "domains.projects") + (r.xp ? ` · ≈ ${f.num(r.xp)} XP` : ""); // work experience parts carry none
      const note = show === "skills" ? f.t("domains.level_tip", { level: f.level(r.level), pct: f.num(Math.round((100 * r.level) / top)), top: f.num(top) }) : "";
      return { label: r.label, n: show === "skills" ? Math.min(SQUARES, Math.round((SQUARES * r.level) / top)) : r.projects.length, end, note,
        tip: `${r.label}\n${note ? `${note}\n` : ""}${end}\n---\n${r.projects.join("\n")}` };
    });
  const sw = (cls: string) => pg.seg("domains", [["skills", f.t("domains.skills_title")], ["rncp", f.t("domains.rncp_title")]], show, f.t("domains.title"), "domains", `dom-switch ${cls}`);
  const chart = seatbars(rows, { label: f.t(`domains.${show}_title`), of, emptyText: f.t("domains.none") });
  return [cols(`<div class="block" data-panel="domains">${sw("under-title")}${chart}</div>`), sw];
}

export type FailedAttempt = { mark: number | null; days: number; state: "pass" | "fail" | "open"; from: string | null; to: string | null };
export type FailedProject = { name: string; days: number; exam: boolean; track: string; attempts: FailedAttempt[] };

/** The projects with a failed attempt and every exam (one passed the first time too: they are a group of their own, owner
 * 2026-12-10), newest first: each attempt's mark, days (start → closed or locked; an open one up to now) and state, and
 * the days in all. */
export function failedTime(projects: any[], now: number): FailedProject[] {
  return projects.filter((p) => (p.attempts || []).some((a: any) => a.validated === false) || (p.exam && p.attempts?.length)).map((p) => {
    const attempts: FailedAttempt[] = p.attempts.map((a: any) => {
      const state = a.validated === true ? "pass" : a.validated === false ? "fail" : "open";
      // an open one runs up to now: the report's days and end_ms stop at the team's lock (music-room's "< 1 d", 2026-12-11)
      const days = state === "open" && !a.closed ? (now - a.start_ms) / 864e5 : typeof a.days === "number" ? a.days : ((a.end_ms || now) - a.start_ms) / 864e5;
      return { mark: a.mark ?? null, days: Math.max(0, Math.round(days)), state, from: a.start ?? null, to: a.closed ?? null };
    });
    return { name: p.name, days: attempts.reduce((n, a) => n + a.days, 0), exam: !!p.exam, track: p.track || "", attempts,
      last: Math.max(...p.attempts.map((a: any) => a.start_ms || 0)) };
  }).sort((x, y) => y.last - x.last).map(({ last, ...x }) => (void last, x));
}
