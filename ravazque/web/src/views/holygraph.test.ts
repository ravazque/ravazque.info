import { expect, test } from "vitest";
import { Fmt } from "../fmt";
import { Page, type PageKey, type Section } from "./page";
import { BUILT_IN, campusPiscinePage, campusProjectsPage, cohortsSection, holyKind, holyPage } from "./holygraph";

const quests = (...n: number[]) => n.map((k) => ({ name: `Common Core Rank 0${k}`, validated: "2025-01-01" }));
const pageOf = (projects: any[], extras: any = {}, params: Record<string, string> = {}, period = "student", key: PageKey = "holygraph") =>
  new Page(new Fmt("en"), { period, report: { extras: { cursus: [{ name: "42cursus" }], quests: [], ...extras }, projects }, all_projects: projects } as any, key, params);
const done = (slug: string, mark = 100, more: any = {}) => ({ slug, name: slug, status: "finished", validated: true, mark, ...more });
const nodeOf = (html: string, slug: string) => new RegExp(`class="hg-n[^"]*st-([a-z]+)" data-hg="${slug}"`).exec(html)?.[1];

test("the graph shown: the Piscine's in the Piscine period, else your track's; the switch picks another", () => {
  expect(holyKind(pageOf([]))).toBe("c");
  expect(holyKind(pageOf([], { cursus: [{ name: "C Piscine" }, { name: "42cursus" }] }, {}, "piscine"))).toBe("piscine");
  expect(holyKind(pageOf([], { quests: [{ name: "42Next", validated: "2025-01-01" }] }))).toBe("python");
  expect(holyKind(pageOf([], { quests: [{ name: "42Next", validated: "2025-01-01" }] }, { graph: "c" }))).toBe("python"); // only yours
});

test("each project in its state: yours as the report says, an alternative left aside once you took another, modules in order", () => {
  const html = holyPage(pageOf([
    done("42cursus-libft", 115), done("42cursus-get_next_line"), { slug: "42cursus-ft_printf", status: "in_progress" },
    done("born2beroot"), done("pipex"), { slug: "42cursus-push_swap", status: "finished", validated: false, mark: 40 },
    done("cpp-module-00"),
  ], { quests: quests(0, 1, 2, 3) }), null)[0].html;
  expect(nodeOf(html, "42cursus-libft")).toBe("bonus");
  expect(nodeOf(html, "42cursus-ft_printf")).toBe("doing");
  expect(nodeOf(html, "42cursus-push_swap")).toBe("failed");
  expect(nodeOf(html, "minitalk")).toBe("other"); // pipex was the one taken
  expect(nodeOf(html, "so_long")).toBe("open"); // milestone 2 reached, none of the three taken yet
  expect(nodeOf(html, "cpp-module-01")).toBe("open"); // the module after the one done
  expect(nodeOf(html, "cpp-module-02")).toBe("locked"); // not before 01
  expect(nodeOf(html, "ft_transcendence")).toBe("locked"); // milestone 6 not reached
  expect(nodeOf(html, "42cursus-scop")).toBe("locked"); // the Outer Core waits for the Common Core
});

test("a project's panel tells its mark, attempts with their flags, XP and how the campus did on it", () => {
  const p = done("42cursus-minishell", 101, { marked: "2025-11-14 23:52", days_to_validate: 136.9, xp_earned: 2842, attempts: [{ n: 1, start: "2025-07-01 03:58", closed: "2025-11-13 23:36",
    mark: 101, validated: true, evaluations: [{ flag: "Outstanding project" }, { flag: "Outstanding project" }, { flag: "Ok" }] }] });
  const stats = { reasons: ["norme", "crash"], projects: [{ slug: "42cursus-minishell", registered: 848, passed: 783, first_try: 471, median_days: 82.2, reasons: { norme: 6, crash: 116 } }] };
  const html = holyPage(pageOf([p], { quests: quests(0, 1, 2) }), stats)[0].html;
  const panel = /<template data-hg-panel="42cursus-minishell">(.*?)<\/template>/s.exec(html)![1];
  for (const s of ["Validated with bonus", "101", "14 Nov 2025", "136.9 days", "2,814 (2,842 earned)", "1 Jul 2025 → 13 Nov 2025", "Outstanding project ×2 · Ok",
    "848 signed up · 783 passed", "60% on the first try", "median 82.2 days", "Crash 116 · Norm 6"]) expect(panel).toContain(s);
});
test("a project's panel links to it on the intra and says what share of who signed up passed (owner, 2026-12-14)", () => {
  const stats = { reasons: [], projects: [{ slug: "42cursus-minishell", registered: 848, passed: 783 }] };
  const html = holyPage(pageOf([], { quests: quests(0, 1, 2) }), stats)[0].html;
  const panel = /<template data-hg-panel="42cursus-minishell">(.*?)<\/template>/s.exec(html)![1];
  expect(panel).toContain("92% passed");
  expect(panel).toMatch(/<a class="btn[^"]*" href="https:\/\/projects\.intra\.42\.fr\/projects\/42cursus-minishell" target="_blank" rel="noopener noreferrer">/);
});

test("My holy graph offers only yours: the Piscine and your track, never the other track (owner, 2026-12-01)", () => {
  const cc = { cursus: [{ name: "C Piscine" }, { name: "42cursus" }], quests: quests(0) };
  expect(holyKind(pageOf([], cc, { graph: "python" }))).toBe("c"); // the other track is not offered: yours instead
  const html = holyPage(pageOf([done("42cursus-libft", 115)], cc), null)[0].html;
  const sw = /<div class="seg[^"]*" role="group"[^>]*>(.*?)<\/div>/s.exec(html)![1];
  expect(sw).toContain("graph=piscine");
  expect(sw).toContain("graph=c");
  expect(sw).not.toContain("graph=python");
  expect(html).not.toContain("Not your track");
});

test("someone with only the Piscine sees the Piscine alone, with no switch", () => {
  const pisciner = pageOf([], { cursus: [{ name: "C Piscine" }] });
  expect(holyKind(pisciner)).toBe("piscine");
  expect(holyPage(pisciner, null)[0].html).not.toMatch(/class="seg[^"]*" role="group"/);
});

test("a failed attempt names the negative flag that failed it, or says it had none; a project not open says why", () => {
  const p = { slug: "42cursus-push_swap", status: "finished", validated: false, mark: 0, attempts: [
    { n: 1, start: "2025-01-01 10:00", mark: 0, validated: false, evaluations: [{ flag: "Norme", negative: true }, { flag: "Ok", negative: false }] },
    { n: 2, start: "2025-02-01 10:00", mark: 30, validated: false, evaluations: [{ flag: "Ok", negative: false }] },
  ] };
  const html = holyPage(pageOf([done("42cursus-libft"), p, done("pipex")], { quests: quests(0, 1) }), null)[0].html;
  const panel = (s: string) => new RegExp(`<template data-hg-panel="${s}">(.*?)</template>`, "s").exec(html)![1];
  expect(panel("42cursus-push_swap")).toContain("Negative flag: Norme");
  expect(panel("42cursus-push_swap")).toContain("No negative flag: it failed on its marks");
  expect(panel("minitalk")).toContain("Not needed: you took pipex");
  expect(panel("42cursus-philosophers")).toContain("Opens when you reach Milestone 3.");
  expect(panel("42cursus-scop")).toContain("Opens once the Common Core is done.");
});

test("the Outer Core lists every project of the holy graph, tried or not, branch by branch, with a search and a branch to pick", () => {
  const stats = { generated_at: "2026-11-25T17:00:00Z", requests: 1, seconds: 60, people: { total: 10, by_state: {} }, funnel: { c: { people: 10, reached: [10, 0, 0, 0, 0, 0, 0] }, python: { people: 0, reached: [0, 0, 0, 0, 0, 0, 0] } },
    blackhole: { by_milestone: {}, lost_on: [] }, cohorts: [], reasons: [], projects: [{ slug: "42cursus-scop", name: "scop", milestone: "outer-core", registered: 40, passed: 30, first_try: 20, failed: 5, lost_blackhole: 0 }] };
  const outer = (params: Record<string, string> = {}) => campusProjectsPage(pageOf([], { quests: quests(0) }, params), stats, BARE).find((s) => s.id === "outer-core")!.html;
  const all = outer();
  expect(all).toContain("<b>scop</b>");
  expect(all).toContain("<b>kfs-<wbr>x</b>"); // never tried at 42 Madrid: still there, its donut empty
  expect(all).toContain("no one at 42 Madrid has tried it yet");
  expect(all).toMatch(/<h3>scop<span class="count">/); // a branch of its own, named after its root
  const found = outer({ oq: "kfs" });
  expect(found).toContain("<b>kfs-<wbr>7</b>");
  expect(found).not.toContain("<b>scop</b>");
  const branch = outer({ branch: "42cursus-scop" });
  expect(branch).toContain("<b>humangl</b>");
  expect(branch).not.toContain("<b>kfs-<wbr>x</b>");
});

const statsWith = (projects: any[]) => ({ generated_at: "2026-11-25T17:00:00Z", requests: 1, seconds: 60, people: { total: 10, by_state: {} },
  funnel: { c: { people: 10, reached: [10, 0, 0, 0, 0, 0, 0] }, python: { people: 0, reached: [0, 0, 0, 0, 0, 0, 0] } }, blackhole: { by_milestone: {}, lost_on: [] }, cohorts: [], reasons: [], projects });
// the structure without the owner's editor drawing (nodes, links, groups) the built-in file carries
const BARE = (() => { const g = JSON.parse(JSON.stringify(BUILT_IN)); delete g.nodes; delete g.links; delete g.layout; delete g.outer.groups; return g; })();
const outerOf = (projects: any[], params: Record<string, string> = {}, graph: any = BARE) =>
  campusProjectsPage(pageOf([], { quests: quests(0) }, params), statsWith(projects), graph).find((s) => s.id === "outer-core")!.html;
const byMilestone = (projects: any[]) =>
  campusProjectsPage(pageOf([], { quests: quests(0) }, {}), statsWith(projects), BARE).find((s) => s.id === "by-milestone")!.html;
const donutOf = (html: string, name: string) => html.match(new RegExp(`<li class="donut[^"]*"[^>]*>(?:(?!</li>)[\\s\\S])*<b>${name}</b>`))![0];

test("a project with 1 to 4 people signed up shows its ring and \"< 5\"; one nobody tried, only the ring's outline", () => {
  const html = outerOf([{ slug: "b", name: "B", milestone: "outer-core", registered: null, passed: 0 }, { slug: "cc1", name: "cc1", milestone: "outer-core", registered: 0 }]);
  const b = donutOf(html, "B"), cc1 = donutOf(html, "cc1");
  expect(b).toContain('class="dn-few"');
  expect(b).toContain(">&lt; 5</text>");
  expect(cc1).toContain("donut empty");
  expect(cc1).toContain('class="dn-edge"');
  expect(cc1).not.toContain("dn-few");
});

test("By milestone's key names only what is drawn: \"under 5\" for an old count alone, \"nobody\" when a project has nobody (owner, 2026-12-18)", () => {
  const f = new Fmt("en"), few = f.t("holy.dn_few_key"), nobody = f.t("holy.dn_nobody");
  const key = (projects: any[]) => /<ul class="sb-key">.*?<\/ul>/s.exec(byMilestone(projects))![0];
  expect(key([{ slug: "cc1", name: "cc1", milestone: "outer-core", registered: 2, passed: 2, logins: ["peer01", "peer02"] }])).not.toContain(few);
  expect(key([{ slug: "b", name: "B", milestone: "outer-core", registered: null, passed: 0 }])).toContain(few);
  expect(key([{ slug: "cc1", name: "cc1", milestone: "outer-core", registered: 0 }])).toContain(nobody);
});

test("a donut's tip in sections: the shares first (passed, failed, out of days, on it, unfinished), a rule, the failed attempts by flag, a rule, how they passed", () => {
  const html = outerOf([{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 159, passed: 120, first_try: 99, failed: 30, lost_blackhole: 5, in_progress: 4,
    abandoned: null, closed_unmarked: 0, attempts: 182, failed_attempts: 41, bonus: 34, max: 15, outstanding: 210, outstanding_3: 40, median_days: 23.2, median_mark: 100,
    reasons: { cheat: 0, norme: 7, leaks: null, eval_marks: 12, auto_grading: 5, no_evaluation: 0, exam: 0 } }]);
  const tip = donutOf(html, "libasm").match(/data-tip="([^"]*)"/)![1].replace(/&lt;/g, "<");
  const lines = tip.split("\n");
  expect(lines.slice(0, 3)).toEqual(["libasm", "159 signed up, 182 attempts", "---"]);
  expect(lines.slice(3, 8)).toEqual(["75% passed · 120", "19% failed, never passed · 30", "3% ran out of days (black hole) · 5", "3% still on it · 4", "Left unfinished: < 5"]);
  const rules = lines.map((l, i) => (l === "---" ? i : -1)).filter((i) => i > 0);
  expect(rules.length).toBe(3);
  expect(lines[rules[1] + 1]).toBe("# Failed attempts: 41");
  expect(lines.slice(rules[1] + 2, rules[2])).toEqual(["· flag Norm: 7", "· flag Leaks: < 5", "· no flag, Evaluation marks: 12", "· no flag, Automatic grading (inferred): 5"]);
  expect(lines[rules[2] + 1]).toBe("# How they passed");
  for (const s of ["first try: 99", "3 Outstandings: 40", "Outstandings given: 210"]) expect(lines.slice(rules[2]).some((l) => l.includes(s))).toBe(true);
  expect(tip).not.toContain("Cheat"); // nothing to say: no line
  expect(tip).toContain("0% closed without a mark · 0"); // 0 has its line too: every tip reads the same (owner, 2026-12-02)
});

test("a donut's ring is everyone who signed up: 3 Outstandings deep green, passed green, failed red, on it grey, the rest empty; the share passed in the middle (owner, 2026-12-02)", () => {
  const html = outerOf([{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 100, passed: 50, outstanding_3: 10, failed: 20, lost_blackhole: 5, in_progress: 15, frozen: 0, closed: 5, closed_unmarked: 5 }]);
  const ring = donutOf(html, "libasm");
  expect([...ring.matchAll(/<path class="dn-(?!sep)([a-z]+)"/g)].map((m) => m[1])).toEqual(["out", "pass", "failed", "lost", "open", "none"]); // out of days apart (owner, 2026-12-11)
  expect(ring).toContain(">50%</text>"); // gomoku's case: the ring no longer looks whole green at 50 %
});

test("the Outer Core's groups: the owner's from the editor, the rest under one heading; without them, branches of two or more and the single ones together", () => {
  const plain = outerOf([]);
  expect(plain).toMatch(/<h3>Single projects<span class="count">/);
  expect(plain).not.toMatch(/<h3>dr-quine<span/); // a branch of one goes with the single ones
  // cc1, which libasm's B and ft_yacc both lead to, shows in both branches
  expect((plain.match(/<b>cc1<\/b>/g) || []).length).toBe(2);
  const g = JSON.parse(JSON.stringify(BARE));
  g.outer.groups = [{ name: "Assembly", slugs: ["libasm", "b"] }];
  const own = outerOf([], {}, g);
  expect(own).toMatch(/<h3>Assembly<span class="count">/);
  expect(own).toMatch(/<h3>Every other project<span class="count">/);
  expect(outerOf([], { branch: "g0" }, g)).not.toContain("<b>scop</b>");
});

test("a count before exact figures (every outcome hidden): the ring stays a ring, the empty track, not the outline of nobody", () => {
  const html = outerOf([{ slug: "war", name: "war", milestone: "outer-core", registered: 7, passed: null, failed: null, lost_blackhole: null, first_try: null }]);
  const war = donutOf(html, "war");
  expect(war).toContain('class="dn-none"');
  expect(war).not.toContain("donut empty");
  expect(war).toContain("7 signed up");
});

const sectionOf = (stats: any, id: string, kind = "c") => {
  const pg = pageOf([], { quests: quests(0) }, kind === "c" ? {} : { graph: kind });
  const all = [...(kind === "piscine" ? campusPiscinePage(pg, stats) : campusProjectsPage(pg, stats)), cohortsSection(pg, stats)].filter(Boolean) as Section[];
  return all.find((s) => s.id === id)!.html;
};
const cells = (html: string, row: string) => {
  const li = new RegExp(`<li class="${row}">([\\s\\S]*?)</li>`).exec(html)![1];
  const keys = (cell: string) => [...(new RegExp(`<span class="${cell}">([\\s\\S]*?)</span>`).exec(li)?.[1] || "").matchAll(/class="sb-([a-z-]+)"/g)].map((m) => m[1]);
  return { li, left: keys("spl-l"), right: keys("spl-r"), lead: /<span class="spl-lead">([^<]*)</.exec(li)![1] };
};

test("why attempts fail: the negative flags left of one axis in reds, the rest right of it, a total row with the share flagged, a key with totals", () => {
  const html = sectionOf(statsWith([{ slug: "42cursus-libft", name: "Libft", milestone: "milestone-0", registered: 100, passed: 60,
    reasons: { crash: 20, norme: 10, eval_marks: 50, auto_grading: 20 } }]), "why");
  const sum = cells(html, "spl-sum");
  expect(sum.li).toContain("In total");
  expect(sum.lead).toBe("30%");
  expect(sum.left).toEqual(["tech", "norme"]); // the worst furthest from the axis
  expect(sum.right).toEqual(["marks", "auto"]);
  expect(html).toMatch(/<p class="spl-side">Negative flag<\/p>/);
  expect(html).toMatch(/<i class="sb-norme"><\/i><span>Norm<\/span><b>10<\/b><em>10%<\/em>/);
});

test("by start year: still here or finished left of the axis, from Alumni to frozen, the black hole right of it, every year at one scale", () => {
  const stats = { ...statsWith([]), cohorts: [{ cohort: "2024-09", active: 30, transcender: 10, alumni: 0, inactive: 5, blackholed: 55 }, { cohort: "2023-09", alumni: 20, blackholed: 80 }] };
  const html = sectionOf(stats, "cohorts");
  const sum = cells(html, "spl-sum");
  expect(sum.lead).toBe("33%"); // 65 of 200
  expect(sum.left).toEqual(["st-alumni", "st-transcender", "st-active", "st-inactive"]);
  expect(sum.right).toEqual(["st-blackholed"]);
  expect(html).toMatch(/<li><span class="sb-label">2024<\/span><span class="spl-lead">45%<\/span>/);
  expect(html).toMatch(/--l:\d+(\.\d)?%/);
});

test("a project 1 to 4 people signed up for names them in its donut's tip and its panel; who left one unfinished has a line", () => {
  const html = outerOf([{ slug: "b", name: "B", milestone: "outer-core", registered: null, logins: ["peer01", "peer02"] },
    { slug: "libasm", name: "libasm", milestone: "outer-core", registered: 40, passed: 20, first_try: 10, failed: 5, in_progress: 8, abandoned: 7, closed_unmarked: 6 }]);
  expect(donutOf(html, "B")).toMatch(/data-tip="B\n[^"]*\nWho did it: peer01, peer02"/);
  expect(donutOf(html, "libasm").match(/data-tip="([^"]*)"/)![1]).toContain("18% left unfinished · 7");
  expect(donutOf(html, "libasm").match(/data-tip="([^"]*)"/)![1]).toContain("15% closed without a mark · 6");
  const graph = holyPage(pageOf([], { quests: quests(0) }), statsWith([{ slug: "b", name: "B", milestone: "outer-core", registered: null, logins: ["peer01", "peer02"] }]))[0].html;
  expect(/<template data-hg-panel="b">(.*?)<\/template>/s.exec(graph)![1]).toContain("Who did it: peer01, peer02");
});

test("42 Madrid · 42cursus switches between the two tracks only, the graph itself not on it; 42 Madrid · Piscine has its title alone", () => {
  const pg = pageOf([done("42cursus-libft", 115)], { quests: quests(0) }, {}, "student", "cc");
  const html = campusProjectsPage(pg, statsWith([])).map((s) => s.html).join("");
  const seg = /<section id="madrid"><div class="panel-head"><h2>42 Madrid<\/h2>(<div class="seg kind-seg".*?<\/div>)/s.exec(html)![1];
  expect([...seg.matchAll(/href="([^"]+)"/g)].map((m) => m[1].replace(/&amp;/g, "&"))).toEqual(["/app/madrid/42cursus?period=student&graph=c#madrid", "/app/madrid/42cursus?period=student&graph=python#madrid"]);
  expect(html).not.toContain('class="hg-stage"');
  expect(html).not.toContain('id="cohorts"'); // on the summary now
  const piscine = campusPiscinePage(pageOf([], {}, {}, "student", "piscine"), { ...statsWith([]), piscine: { people: { total: 10, admitted: 5 }, piscines: [], projects: [] } });
  expect(piscine[0].html).toMatch(/^<section id="madrid"><h2>42 Madrid<\/h2>/);
});

test("a recent Piscine is pending only with nobody admitted yet: 1 to 4 admitted (null) is not pending", () => {
  const pg = pageOf([], {}, {}, "student", "piscine");
  const of = (admitted: number | null) => campusPiscinePage(pg, { ...statsWith([]), generated_at: "2026-11-20T00:00:00Z",
    piscine: { people: { total: 40, admitted: 10 }, piscines: [{ cohort: "2026-09", people: 20, admitted }], projects: [] } }).map((s) => s.html).join("");
  expect(of(0)).toContain("2026-09 · admissions pending");
  expect(of(0)).toMatch(/admissions pending<\/span><span class="spl-lead">–<\/span>/); // no share yet, not 0%
  expect(of(null)).not.toContain("admissions pending");
});

test("the Holy graph page is the graph alone: no section title, the switch and key over it", () => {
  const [graph, ...rest] = holyPage(pageOf([done("42cursus-libft", 115)], { cursus: [{ name: "C Piscine" }, { name: "42cursus" }], quests: quests(0) }), statsWith([]));
  expect(rest).toEqual([]);
  expect(graph.html).toMatch(/^<section id="graph" class="hg-full" aria-label="[^"]+"><div class="hg-bar"><div class="seg"/);
  expect(graph.html).not.toContain("<h2>");
});


test("a project 1 to 4 people did (policy v8): its slices and its whole tip with who did it, \"< 5\" in the middle", () => {
  const html = outerOf([{ slug: "b", name: "B", milestone: "outer-core", registered: 2, passed: 1, failed: 1, first_try: 1, attempts: 3, failed_attempts: 2,
    logins: ["peer01", "peer02"], reasons: { norme: 2 } }]);
  const b = donutOf(html, "B");
  expect(b).toContain(">&lt; 5</text>");
  expect([...b.matchAll(/<path class="dn-(?!sep)([a-z]+)"/g)].map((m) => m[1])).toEqual(["pass", "failed"]);
  const lines = b.match(/data-tip="([^"]*)"/)![1].split("\n");
  expect(lines.slice(0, 4)).toEqual(["B", "2 signed up, 3 attempts", "Who did it: peer01, peer02", "---"]);
  for (const s of ["50% passed · 1", "50% failed, never passed · 1", "· flag Norm: 2", "Passed on the first try: 1"]) expect(lines).toContain(s);
});

test("by start year adds who is still here months after starting, cohort by cohort, and their average level (owner, 2026-12-01)", () => {
  const ret = (a: any, b: any, c: any, d: any) => ({ 3: a, 6: b, 12: c, 18: d });
  const stats = { ...statsWith([]), cohorts: [
    { cohort: "2024-09", people: 100, active: 30, transcender: 10, alumni: 0, inactive: 5, blackholed: 55, retention: ret(1, 0.9, 0.5, 0.45), level_avg: 8 },
    { cohort: "2026-10", people: 60, active: 60, retention: ret(null, null, null, null), level_avg: 2 },
    { cohort: "2025-12", people: null, retention: ret(null, null, null, null), level_avg: null }] }; // under 5: no row
  const html = sectionOf(stats, "cohorts");
  expect(html).toContain('class="ret"');
  const row = html.split("<tr").find((r) => r.includes(">Sep 2024<"))!;
  expect(row).toMatch(/>100%<.*>90%<.*>50%<.*>45%<.*>100</s);
  expect(html.split("<tr").find((r) => r.includes(">Oct 2026<"))).toContain('class="ret-none"');
  expect(html).toContain("4.4"); // (8·40 + 2·60) / 100 of who is still here
  expect(html).not.toContain(">Dec 2025<");
  expect(sectionOf({ ...statsWith([]), cohorts: [{ cohort: "2024-09", active: 30, blackholed: 55 }] }, "cohorts")).not.toContain('class="ret"'); // a count from before
});

test("42 Madrid · 42cursus switches to either track whatever yours is (review: holyKind refused the other one)", () => {
  const pg = pageOf([], { cursus: [{ name: "C Piscine" }, { name: "42cursus" }], quests: quests(0) }, { graph: "python" }, "student", "cc");
  const html = campusProjectsPage(pg, statsWith([])).map((s) => s.html).join("");
  expect(html).toMatch(/aria-pressed="true">[^<]*Python/);
});

test("your graphs come from every course you followed, not the period shown (review: a period lists only its own)", () => {
  const view = (period: string, cursus: any[], all: any[]) => new Page(new Fmt("en"), { period, periods: ["all", "piscine", "student"],
    report: { extras: { cursus, quests: quests(0) }, projects: [] }, all_projects: [], all_cursus: all } as any, "holygraph", {});
  const noPiscine = [{ name: "42cursus" }];
  expect(holyPage(view("student", noPiscine, noPiscine), null)[0].html).not.toMatch(/class="seg[^"]*" role="group"/); // no Piscine offered
  const both = [{ name: "C Piscine" }, { name: "42cursus" }];
  const sw = /<div class="seg[^"]*" role="group"[^>]*>(.*?)<\/div>/s.exec(holyPage(view("piscine", [{ name: "C Piscine" }], both), null)[0].html)?.[1] || "";
  expect(sw).toContain("graph=c"); // in the Piscine period your track is still offered
});

test("open attempts by zone in a donut's tip: an Alumni still on an Outer project, closed accounts, and frozen on the Common Core (owner, 2026-12-02)", () => {
  const html = outerOf([{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 100, passed: 60, failed: 10, lost_blackhole: 5, in_progress: 10,
    in_progress_alumni: 8, frozen: 0, closed: 7, closed_unmarked: 0 }]);
  const tip = donutOf(html, "libasm").match(/data-tip="([^"]*)"/)![1];
  expect(tip).toContain("18% still on it · 18"); // Outer Core and Alumni on one line (owner, 2026-12-10)
  expect(tip).not.toContain("Alumni");
  expect(tip).toContain("7% account closed · 7");
  expect(tip).toContain("0% frozen · 0"); // 0 has its line too
  expect(tip).not.toContain("Left unfinished");
});

test("a bigger project names nobody, even an outcome of 1 to 4 people of a count from before (owner, 2026-12-10), and its ring shows who is still on it", () => {
  const html = outerOf([{ slug: "tokenizer", name: "tokenizer", milestone: "outer-core", registered: 10, passed: null, failed: 0, lost_blackhole: 0, in_progress: 8,
    in_progress_alumni: null, frozen: 0, closed: 0, closed_unmarked: 0, who: { passed: ["peer09", "peer10"], in_progress_alumni: ["peer11"] } }]);
  const donut = donutOf(html, "Tokenizer");
  expect(donut).toContain("dn-open");
  const tip = donut.match(/data-tip="([^"]*)"/)![1].replace(/&lt;/g, "<");
  expect(tip).toContain("Passed: < 5");
  expect(tip).toContain("80% still on it · 8"); // the Alumni's hidden part of a count from before left out
  expect(tip).not.toContain("peer");
});

test("a small project's ring says < 5 in the middle, its tip every figure and who did it, never how each did (owner, 2026-12-10); a ring with no colour keeps its outline", () => {
  const html = outerOf([{ slug: "b", name: "B", milestone: "outer-core", registered: 3, passed: 0, failed: 3, in_progress: 0, attempts: 3, failed_attempts: 3,
    logins: ["peer01", "peer02", "peer03"], reasons: { cheat: 3 }, who: { failed: ["peer01", "peer02", "peer03"] }, who_reasons: { cheat: ["peer01", "peer02", "peer03"] } },
    { slug: "cc1", name: "cc1", milestone: "outer-core", registered: 6, passed: 0, failed: 0, in_progress: 0, frozen: 0, closed: 6 }]);
  const b = donutOf(html, "B");
  expect(b).toContain(">&lt; 5</text>");
  expect(b).toContain('class="dn-failed"'); // the red ring
  const tip = b.match(/data-tip="([^"]*)"/)![1];
  expect(tip).toContain("Who did it: peer01, peer02, peer03");
  expect(tip).toContain("100% failed, never passed · 3\n");
  expect(tip).toMatch(/Cheat: 3(\n|$)/);
  expect(tip.split("\n").filter((l) => l.includes("peer01"))).toEqual(["Who did it: peer01, peer02, peer03"]);
  expect(tip).not.toContain("&lt; 5");
  expect(donutOf(html, "cc1")).toContain("dn-edge"); // all of it the empty track: outlined, not a missing figure
});

test("every tip reads the same whatever the size: each outcome line, 0 included, the failed attempts and how they passed always (owner, 2026-12-02)", () => {
  const html = outerOf([{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 12, passed: 6, failed: 1, lost_blackhole: 0, in_progress: 5,
    in_progress_alumni: 0, frozen: 0, closed: 0, closed_unmarked: 0, attempts: 10, failed_attempts: 1, first_try: 6, bonus: 2, max: 1, outstanding_3: 1, outstanding: 10,
    median_days: 74.6, median_mark: 125, reasons: { empty_work: 1 }, who: { failed: ["peer01"], bonus: ["peer02", "peer03"] }, who_reasons: { empty_work: ["peer01"] } }]);
  const lines = donutOf(html, "libasm").match(/data-tip="([^"]*)"/)![1].split("\n");
  for (const l of ["50% passed · 6", "8% failed, never passed · 1", "0% ran out of days (black hole) · 0", "42% still on it · 5", "0% frozen · 0", "0% account closed · 0",
    "# Failed attempts: 1", "· flag Empty work: 1", "# How they passed", "Passed on the first try: 6"]) expect(lines).toContain(l);
  expect(lines.join("\n")).not.toContain("peer0");
  expect(lines.join("\n")).not.toMatch(/[<>] ?5/);
});

test("main's Cursus page has no At a glance: its C/Python switch and the count's date open By milestone (owner, 2026-12-03)", () => {
  const stats = { generated_at: "2026-11-25T17:00:00Z", requests: 1, seconds: 60, people: { total: 10, by_state: {} }, funnel: { c: { people: 10, reached: [10, 0, 0, 0, 0, 0, 0] }, python: { people: 0, reached: [0, 0, 0, 0, 0, 0, 0] } },
    blackhole: { by_milestone: {}, lost_on: [] }, cohorts: [], reasons: [], projects: [] };
  const secs = campusProjectsPage(pageOf([], { quests: quests(0) }), stats, null, false);
  expect(secs.find((s) => s.id === "madrid")).toBeUndefined();
  const m = secs.find((s) => s.id === "by-milestone")!.html;
  expect(m).toContain("graph=python");
  expect(campusProjectsPage(pageOf([], { quests: quests(0) }), stats).find((s) => s.id === "madrid")).toBeDefined();
});

test("an older count with no failed_attempts says \"–\" over its failed attempts, never 0 above a list of them", () => {
  const html = outerOf([{ slug: "b", name: "B", milestone: "outer-core", registered: 40, passed: 20, failed: 20, attempts: 60, reasons: { norme: 12 } }]);
  const b = donutOf(html, "B");
  expect(b).not.toMatch(/Failed attempts: 0/);
  expect(b).toMatch(/Failed attempts: –/);
});

test("By milestone's count line and the Outer Core's lead are tips by their titles, not lines of text (owner, 2026-12-10)", () => {
  const secs = campusProjectsPage(pageOf([], { quests: quests(0) }), statsWith([]), BARE, false);
  const by = secs.find((s) => s.id === "by-milestone")!.html, outer = secs.find((s) => s.id === "outer-core")!.html;
  expect(by).toMatch(/<h2>By (?:\[\[)?milestone(?:\]\])? <span class="info"[^>]*data-tip="Count of [^"]*requests to 42[^"]*&lt; 5\."/);
  expect(by).not.toMatch(/<p class="note">Count of/);
  expect(outer).toMatch(/<h2>Outer Core <span class="info"[^>]*data-tip="Every Outer Core project of the Holy graph, \d+ of them/);
  expect(outer).not.toMatch(/<p class="note">Every Outer Core/);
});

// owner, 2026-12-10: the ring is who handed in an attempt; who only signed up stands apart, under the donut and in the tip,
// split into still with it open and gone without handing it in, a line each, every figure exact (owner, 2026-12-11)
test("a donut counts who handed in; who only signed up stands apart, under it and in its tip", () => {
  const html = outerOf([{ slug: "42cursus-famine", name: "famine", milestone: "outer-core", registered: 10, passed: 6, failed: 2, lost_blackhole: 0, in_progress: 2, in_progress_alumni: 0, frozen: 0, closed: 0,
    signed_up_open: 5, signed_up_gone: 2, attempts: 20, failed_attempts: 4 },
    { slug: "42cursus-pestilence", name: "pestilence", milestone: "outer-core", registered: 2, passed: 2, failed: 0, in_progress: 0, signed_up_open: 1, signed_up_gone: 0, attempts: 3, logins: ["peer01", "peer02"] },
    { slug: "42cursus-war", name: "war", milestone: "outer-core", registered: 0, passed: 0, signed_up_open: 3, signed_up_gone: 0 }]);
  const big = donutOf(html, "famine"), tip = big.match(/data-tip="([^"]*)"/)![1];
  expect(big).toContain("60%");
  const under = (n: string) => html.match(new RegExp(`<b>${n}</b><span>([^<]*)</span>`))![1];
  expect(under("famine")).toBe("+7 signed up");
  expect(tip).toContain("10 handed in an attempt, 20 attempts");
  expect(tip).toContain("Signed up, nothing handed in yet: 7\nWith it open: 5\nLeft without handing it in: 2");
  expect(donutOf(html, "pestilence").match(/data-tip="([^"]*)"/)![1]).toContain("Signed up, nothing handed in yet: 1\nWith it open: 1\nLeft without handing it in: 0");
  expect(outerOf([{ slug: "42cursus-famine", name: "famine", milestone: "outer-core", registered: 10, passed: 6, median_days: 4, signed_up_open: 9, signed_up_gone: 0 }]))
    .toMatch(/<span>[^<]*\n\+9 signed up<\/span>/); // under a figure of its own: a line each
  const none = donutOf(html, "war");
  expect(under("war")).toBe("+3 signed up");
  expect(none).toContain("Signed up, nothing handed in yet: 3");
});

// owner, 2026-12-11: a pass after a retry shows apart from one on the first try (a small project of three who all passed,
// one at the second go, is no longer a ring all one green), and who ran out of days takes the black hole's colour
test("a donut tells a pass on the first try from one after a retry, and who ran out of days", () => {
  const html = outerOf([{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 3, passed: 3, first_try: 2, failed: 0, in_progress: 0, attempts: 4 },
    { slug: "42cursus-famine", name: "famine", milestone: "outer-core", registered: 10, passed: 4, first_try: 4, failed: 2, lost_blackhole: 3, in_progress: 1, attempts: 12 }]);
  const ssl = donutOf(html, "libasm");
  expect(ssl).toContain('class="dn-pass"');
  expect(ssl).toContain('class="dn-retry"');
  const famine = donutOf(html, "famine");
  expect(famine).toContain('class="dn-lost"');
  expect(famine).not.toContain('class="dn-retry"');
  expect(html).toContain("Passed after a retry");
});

// owner, 2026-12-11: a box of modules (Rushes) is its modules; its own row is an umbrella nobody hands in, whose only
// "outcome" is who signed up and ran out of days
test("a box of modules counts its modules, not its umbrella row", () => {
  const html = outerOf([{ slug: "42cursus-rushes", name: "Rushes", milestone: "outer-core", registered: 8, passed: 0, failed: 0, lost_blackhole: 2, closed_unmarked: 6, attempts: 8 }]);
  const rushes = donutOf(html, "Rushes");
  expect(rushes).not.toContain("dn-lost");
  expect(rushes).toContain("no one at 42 Madrid has tried it yet");
  const done = donutOf(outerOf([{ slug: "rushes-hotrace", name: "hotrace", milestone: "outer-core", registered: 6, passed: 6, first_try: 6, failed: 0, attempts: 6 }]), "Rushes");
  expect(done).toContain("100%");
});

// owner, 2026-12-11: Why attempts fail can be narrowed: a multiple choice of the reasons (each with its count, a side at
// once), shortcuts to the negative flags alone or the rest alone; filtered, the lead is the chosen reasons' share of all
test("why attempts fail filters its groups of reasons", () => {
  const rows = [{ slug: "libasm", name: "libasm", milestone: "outer-core", registered: 10, passed: 5, failed: 5, failed_attempts: 10, reasons: { norme: 4, eval_marks: 6 } }];
  const why = (q: Record<string, string> = {}) => campusProjectsPage(pageOf([], { quests: quests(0) }, q), statsWith(rows), BARE).find((s) => s.id === "why")!.html;
  const all = why();
  expect(all).toMatch(/<a class="why-pick" href="[^"]*whyo=1#why" data-keep role="button" aria-expanded="false"><span>Reasons<\/span><b>All<\/b><\/a>/);
  expect(all).not.toContain('class="why-panel"'); // closed: its list is not drawn
  expect(why({ whyo: "1" })).toMatch(/<a class="why-opt" href="[^"]*whyx=norme[^"]*#why" data-keep role="checkbox" aria-checked="true">[\s\S]*?<span>Norm<\/span><b>4<\/b><\/a>/);
  expect(all).toContain('class="sb-norme"');
  expect(all).not.toContain('<p class="note">Each failed attempt'); // the rule is the title's tip
  expect(all).toMatch(/<h2>Why attempts (?:\[\[)?fail(?:\]\])? <span class="info"[^>]*data-tip="Each failed attempt counts once/);
  const noNorm = why({ whyx: "norme", whyo: "1" });
  expect(noNorm).toMatch(/<\/div><div class="why-panel">/); // open: a row of its own after the switches, moving what follows
  expect(noNorm).toMatch(/aria-pressed="true">All<\/a>|<a href="[^"]*" data-keep role="button" aria-pressed="false">All<\/a>/);
  expect(noNorm.match(/<div class="seg"[^>]*>([\s\S]*?)<\/div>/)![1]).not.toContain("whyo=1"); // the shortcuts close the list
  expect(noNorm).toMatch(/<b>7 of 8<\/b>/);
  expect(noNorm).not.toContain('<i class="sb-norme" style');
  expect(noNorm).toMatch(/aria-checked="false">[\s\S]*?<span>Norm<\/span>/);
  expect(noNorm).toMatch(/<span class="spl-lead">Of all<\/span>[\s\S]*?<span class="spl-lead">60%<\/span>/); // 6 of the 10 failed attempts
  // a group of several flags tells what it holds, flag by flag, in each part's tip (owner, 2026-12-11)
  const mixed = campusProjectsPage(pageOf([], { quests: quests(0) }), statsWith([{ ...rows[0], reasons: { crash: 3, leaks: 5, norme: 2 } }]), BARE).find((s) => s.id === "why")!.html;
  expect(mixed).not.toContain("<small>"); // only in the tips: no line under the choice nor the key
  expect(mixed).toMatch(/data-tip="[^"]*incomplete: 8 \(80%\)\nLeaks 5\nCrash 3"/);
  const flags = why({ whyx: "marks,exam,auto,none" });
  expect(flags).not.toContain('<i class="sb-marks" style'); // the negative flags alone
  expect(flags).toMatch(/<span class="spl-lead">40%<\/span>/);
});
