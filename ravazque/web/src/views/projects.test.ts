import { expect, test } from "vitest";
import { achievementSeries, activity, profile, widgetPicker, widgets } from "./profile";
import { Page } from "./page";
import { Fmt } from "../fmt";
import { failedTime, portfolioCsv, projectFilters, projectView, projects, tryChip, unknownSkills } from "./projects";
import { parseCsv } from "../lib/table";

const a = (name: string, description: string, at: string) => ({ name, description, at, tier: "none" });

test("achievements of one series show their highest level first and keep the others", () => {
  const s = achievementSeries([
    a("Attendee", "Attended 1 event.", "2025-09-20"), a("Attendee", "Attended 21 events.", "2026-03-02"),
    a("Solo", "Did it once.", "2026-01-01"), a("Attendee", "Attended 3 events.", "2025-10-04"),
    a("Rich", "Collected 1.000 wallet points.", "2026-02-01"), a("Rich", "Collected 200 wallet points.", "2026-02-01"),
    a("Code Explorer", "Validated your first project.", "2024-10-01"), a("Code Explorer", "Validated 3 projects", "2024-11-01"),
  ]);
  expect(s.map((x) => [x.top.description, x.rest.map((r) => r.description)])).toEqual([
    ["Attended 21 events.", ["Attended 3 events.", "Attended 1 event."]],
    ["Collected 1.000 wallet points.", ["Collected 200 wallet points."]],
    ["Did it once.", []],
    ["Validated 3 projects", ["Validated your first project."]],
  ]);
});

test("an exam try with no mark is a grey chip, not a red one", () => {
  const f = new Fmt("en");
  expect(tryChip(f, { mark: null, passed: false, date: "2026-03-02" })).toMatch(/^<span class="mark" title="[^"]+">–<\/span>$/);
  expect(tryChip(f, { mark: 0, passed: false, date: "2026-03-02" })).toContain('class="mark fail"');
  expect(tryChip(f, { mark: 100, passed: true, date: "2026-03-02" })).toContain('class="mark pass"');
});

test("Activity holds the campuses you have been to, beside titles, expertises and quests", () => {
  const f = new Fmt("en");
  const D = { extras: { achievements: [], events: [], titles: [], expertises: [], quests: [], event_kinds: {} },
    campuses: [{ name: "Madrid", city: "Madrid", joined: "2024-09-16", sessions: 3, hours: 12.5, first: "2024-09-16", last: "2026-11-01" }] };
  const [s] = activity(new Page(f, { report: D, all_projects: [] } as any, "home", {}));
  expect(s.id).toBe("activity");
  const panels = [...s.html.matchAll(/data-panel="([a-z-]+)"/g)].map((m) => m[1]);
  expect(panels).toEqual(["achievements", "events", "misc", "campuses"]);
  expect(s.html).toContain(f.t("foot.campuses"));
  expect(s.html).toContain("12:30h");
});

const extras = { achievements: [], events: [], titles: [{ name: "Mastermind", selected: true, at: "2026-05-18" }], expertises: [], quests: [], event_kinds: {} };
const activityPage = () => new Page(new Fmt("en"), { report: { extras, campuses: [] }, all_projects: [] } as any, "home", {});

test("no tag on the selected title", () => {
  const [s] = activity(activityPage());
  expect(s.html).toContain("Mastermind");
  expect(s.html).not.toContain("selected");
});

test("Activity is a widget like the rest: offered in the picker until added, then drawn with the others", () => {
  expect(widgetPicker(activityPage(), [])[0].html).toContain('value="home:activity"');
  expect(widgetPicker(activityPage(), [{ page: "home", id: "activity" }])[0].html).not.toContain('value="home:activity"');
  const [grid] = widgets(activityPage(), [{ page: "home", id: "activity", wide: false }]);
  expect(grid.html).toContain('class="widget half" data-widget="home:activity"');
  expect(grid.html).toContain('data-panel="achievements"');
  expect(profile(cardPage()).map((s) => s.id)).not.toContain("activity"); // only as a widget
});

const cardPage = (more: any = {}) => new Page(new Fmt("en"), { period: "student", report: {
  profile: { login: "peer01", wallet: 576, correction_point: 5 }, extras: { ...extras, cursus: [{ name: "42cursus", level: 17.29, grade: "Transcender" }] },
  correction_points: { earned: 12, spent: 8 }, summary: { validated: 0, projects: 0, attempts: 0, retries: 0, received: 0, given: 0 },
  logtime: { total_seconds: 0, days_present: 0 }, projects: [{ status: "finished", validated: false }] }, all_projects: [],
  promo: { rank: 3, size: 424, percentile: 99.5, median: 9.2 }, ...more } as any, "home", {});
const cardLines = (pg: Page) => [...profile(pg)[0].html.matchAll(/<p class="line">(.*?)<\/p>/g)].map((m) => (Object.assign(document.createElement("p"), { innerHTML: m[1] }).textContent || "").trim());

test("the four figures of the card each carry a line: your place in Madrid, in your kickoff, the wallet, the points", () => {
  const f = new Fmt("en");
  expect(cardLines(cardPage({ madrid: { size: 913, rank: 30, top: 3.3 } }))).toEqual([f.t("profile.madrid_top", { pct: "3.3" }),
    f.t("profile.promo_line", { pct: "99.5" }), f.t("profile.wallet_line"),
    f.t("profile.points_line", { earned: "13", spent: "8" })]); // 5 = 12 - 8 + 1 left from the Piscine, counted as earned
  expect(profile(cardPage({ madrid: { size: 913, rank: 30, top: 3.3 } }))[0].html).toContain(f.t("profile.madrid_tip", { n: "913" }));
});

test("low in Madrid it says how many you are above; with no Madrid figures yet, the way to the next level", () => {
  const f = new Fmt("en");
  expect(cardLines(cardPage({ madrid: { size: 1000, rank: 801, top: 80.1 } }))[0]).toBe(f.t("profile.madrid_above", { pct: "19.9" }));
  expect(cardLines(cardPage())[0]).toBe(f.t("profile.level_next", { pct: 29, next: 18 }));
});

test("at level 0 nobody is ranked: no place in Madrid nor in the kickoff, a line that says why", () => {
  const f = new Fmt("en");
  const pg = cardPage({ madrid: { size: 1000, rank: 1000, top: 100 }, promo: { rank: 1, size: 422, percentile: 0, tied: 421 } });
  pg.v.report.extras.cursus[0].level = 0;
  const lines = cardLines(pg);
  expect(lines.slice(0, 2)).toEqual([f.t("profile.unranked"), f.t("profile.unranked")]);
  expect(profile(pg)[0].html).not.toContain("#1<");
});

test("the projects module no longer counts the ones closed without validating", () => {
  const html = profile(cardPage())[1].html;
  expect(html).not.toContain(new Fmt("en").plural(1, "count.closed"));
});

test("the card's figures count up like the modules", () => {
  const html = profile(cardPage())[0].html;
  expect(html.match(/data-count=/g)?.length).toBe(4);
});

test("a widget starts at full width, and keeps the half width the student chose", () => {
  const pg = new Page(new Fmt("en"), { report: { coalition_points: { sources: [], months: [], bonuses: [] }, given: [], projects: [] }, all_projects: [] } as any, "home", {});
  expect(widgets(pg, [{ page: "coalition", id: "bonus" }])[0].html).toContain('class="widget wide"');
  expect(widgets(pg, [{ page: "coalition", id: "bonus", wide: false }])[0].html).toContain('class="widget half"');
  // only a section with figures or a description of them over its charts folds (owner, 2026-11-24): the rest stays open
  expect(widgets(pg, [{ page: "coalition", id: "coal-points", folded: true }])[0].html).toMatch(/class="widget wide folded" data-fold /);
  expect(widgets(pg, [{ page: "coalition", id: "bonus", folded: true }])[0].html).toMatch(/class="widget wide" data-widget=/); // a saved fold left over
});

test("the card names who you are beside your name, and lists coalition, milestone, grade, track and groups as tags", () => {
  const f = new Fmt("en");
  const pg = (grade: string | null, more: any = {}) => new Page(f, { period: "student", report: {
    profile: { login: "peer01", name: "Pat Peer", groups: ["Mentor"], coalition: { name: "Zefiria", color: "#e39f0b", rank: 3 }, ...more },
    extras: { ...extras, titles: [], cursus: [{ name: "42cursus", level: 9.5, grade }], quests: [{ name: "Common Core Rank 02", validated: "2026-01-01" }] },
    summary: { validated: 0, projects: 0, attempts: 0, retries: 0, received: 0, given: 0 }, logtime: { total_seconds: 0, days_present: 0 }, projects: [] }, all_projects: [] } as any, "home", {});
  const student = profile(pg(null))[0].html;
  expect(student).toContain(`<span class="pf-status">${f.t("profile.st_student")}</span>`);
  expect(student).toMatch(/<span class="badge tag k-coal" style="--tag:[^"]+">Zefiria<\/span>/); // its name alone: no dot, no place, framed in its colour
  expect(student).not.toContain(f.t("home.nth", { n: 3 }));
  expect(student).toContain(`<span class="badge tag k-milestone g-cc">${f.t("groups.rank-03")}</span>`); // its state's colour: Common Core
  expect(student).toContain('<span class="badge tag k-group">Mentor</span>');
  expect(profile(pg("Transcender"))[0].html).toContain(`<span class="pf-status">${f.t("profile.st_outer")}</span>`);
  expect(profile(pg("Alumni"))[0].html).toContain(`<span class="pf-status">${f.t("profile.st_alumni")}</span>`);
});

test("the projects table filters by status (the ones your projects have) and by a validated mark", () => {
  const p = (name: string, status: string, mark: number | null, validated: boolean | null) => ({ name, status, mark, validated, track: "student", attempts: [], registered: "2026-01-01" });
  const all = [p("Libft", "finished", 100, true), p("minishell", "waiting_for_correction", null, null), p("cub3d", "searching_a_group", null, null), p("pipex", "finished", 40, false)];
  const page = (q: Record<string, string>) => new Page(new Fmt("en"), { period: "student", report: { projects: all }, all_projects: all } as any, "projects", q);
  const names = (q: Record<string, string>) => projectView(all, projectFilters(page(q))).map((x) => x.name);
  expect(projectFilters(page({})).statuses).toEqual(["finished", "waiting_for_correction", "searching_a_group"]);
  expect(names({ status: "waiting_for_correction" })).toEqual(["minishell"]);
  expect(names({ status: "searching_a_group" })).toEqual(["cub3d"]);
  expect(names({ status: "nonsense" })).toEqual(["Libft", "minishell", "cub3d", "pipex"]);
  expect(names({ marks: "ok" })).toEqual(["Libft"]);
});

const at = (name: string, group: string, spans: [number, number][], o: any = {}) => ({ name, group, track: group === "piscine" ? "piscine" : "common-core", status: "finished", mark: 100, validated: true,
  registered: "2026-01-01", first_ms: spans[0][0], xp_earned: 0, xp_base: 0, outstanding: 0, ...o,
  attempts: spans.map(([a, b], i) => ({ n: i + 1, start_ms: a, end_ms: b, start: "2026-01-01 10:00", validated: true, mark: 100, days: 1, evals: [] })) });

test("the projects table is one open list like the evaluation log: no groups, its count in the title, a milestone filter, Clear filters while one is set", () => {
  const all = [at("Libft", "rank-00", [[1, 2]]), at("get_next_line", "rank-01", [[3, 4]]), at("ft_printf", "rank-01", [[5, 6]], { status: "in_progress" })];
  const html = (q: Record<string, string>) => {
    const f = new Fmt("en");
    const D = { projects: all, extras: { cursus: [], skills: [] }, insights: {}, summary: {} };
    return projects(new Page(f, { period: "student", report: D, all_projects: all, derive: {} } as any, "projects", q)).find((s) => s.id === "projects-table")!.html;
  };
  const rowsOf = (h: string) => [...h.matchAll(/<td class="proj" data-v="([^"]+)"/g)].map((m) => m[1]);
  const first = html({});
  expect(first).not.toContain('<tbody class="group');
  expect(rowsOf(first)).toEqual(["ft_printf", "get_next_line", "Libft"]); // newest first
  expect(first).toContain('class="table-wrap tall"'); // the log's box
  expect(first).toMatch(/<h2>Projects<span class="count"><span class="sep"> · <\/span>3 projects<\/span><\/h2>/);
  expect(first).toMatch(/<option value="rank-01"[^>]*>Milestone 1</);
  expect(first).not.toMatch(/<option value="rank-02"/); // only the milestones your projects have
  expect(first).not.toContain("log-clear");
  const one = html({ milestone: "rank-01" });
  expect(rowsOf(one)).toEqual(["ft_printf", "get_next_line"]);
  expect(one).toContain("log-clear");
  expect(rowsOf(html({ milestone: "nonsense" })).length).toBe(3);
});

test("projects of another cursus (a Discovery piscine, a Piscine Reload) are a milestone of their own, in the table's filter", () => {
  const all = [at("ft_ls", "outer-core", [[1, 2]], { slug: "ft_ls", track: "outer-core" }), at("Cellule0.0 - Shell", "outer-core", [[3, 4]], { slug: "cellule0-0-shell", track: "outer-core" }),
    at("Piscine Django", "outer-core", [[5, 6]], { slug: "piscine-django", track: "outer-core" })];
  const D = { projects: all, extras: { cursus: [], skills: [] }, insights: {}, summary: {}, given: [],
    received: [{ slug: "cellule0-0-shell", cursus: ["Discovery Piscine - Web"] }, { slug: "ft_ls", cursus: ["42cursus", "42Senior"] }] };
  const f = new Fmt("en");
  const secs = projects(new Page(f, { period: "student", report: D, all_projects: all, derive: {} } as any, "projects", {}, true));
  const table = secs.find((s) => s.id === "projects-table")!.html;
  expect(table).toContain(`<option value="outside">${f.t("projects.outside")}</option>`);
  expect(table).not.toContain("csv-bottom"); // phones: no Preview nor Download (owner, 2026-11-25)
  const only = (m: string) => [...projects(new Page(f, { period: "student", report: D, all_projects: all, derive: {} } as any, "projects", { milestone: m }))
    .find((s) => s.id === "projects-table")!.html.matchAll(/<td class="proj" data-v="([^"]+)"/g)].map((x) => x[1]).sort();
  expect(only("outside")).toEqual(["Cellule0.0 - Shell"]);
  expect(only("outer-core")).toEqual(["Piscine Django", "ft_ls"]); // not evaluated in another cursus: it stays
});

test("the portfolio's areas: the skills 42's transcript gives a project, else its RNCP domains by name; work experience the internship's", () => {
  const f = new Fmt("en");
  const row = (name: string, track: string, areas: string) => [name, track, areas, "2024-09-17", "2024-10-09", 125, 2, 578, 1, 17.3];
  const pg = { f, v: { derive: { portfolio: [row("Libft", "common-core", ""), row("dslr", "outer-core", "ai"), row("ft_ping", "outer-core", "unix, security"),
    row("Work Experience I - Duration", "outer-core", ""), row("Exam Rank 02", "common-core", "")] } } } as any;
  const areas = parseCsv(portfolioCsv(pg)).slice(1).map((r) => r[2]);
  expect(areas).toEqual(["Algorithms & AI, Imperative programming, Rigor", "DB & Data, Algorithms & AI", "Unix & kernel, Security",
    "Group & interpersonal, Company experience", ""]); // exams have none
});

test("Technical domains: Skills or RNCP, RNCP first when there is any; RNCP a square per validated project, Skills twenty lit by the radar's level; the XP", () => {
  const f = new Fmt("en");
  const libft = { name: "Libft", validated: true, exam: false, xp_earned: 462, attempts: [] }; // three skills in the transcript
  const skills42 = [{ name: "Rigor", level: 7.5 }, { name: "Imperative programming", level: 10 }, { name: "Algorithms & AI", level: 2.6 }, { name: "Unix", level: 0 }];
  const view = (domains: any[]) => ({ period: "student", report: { projects: [libft], extras: { skills: skills42 }, insights: {} }, all_projects: [libft], derive: { domains } }) as any;
  const lit = (h: string) => [...h.matchAll(/<span class="seats"[^>]*>(.*?)<\/span>/g)].map((m) => [m[1].match(/class="on"/g)?.length || 0, m[1].match(/<i/g)!.length]);
  const html = (domains: any[], q = {}) => projects(new Page(f, view(domains), "projects", q)).find((s) => s.id === "domains")!.html;
  const web = [{ key: "web", xp: 1234, projects: ["webserv", "ft_transcendence"] }];
  expect(html(web)).toContain(`${f.t("domains.tag.web")}</span>`); // RNCP shown first
  expect(html(web)).toContain("2 projects · ≈ 1,234 XP");
  expect(html(web)).toContain('style="--of:10"'); // ten squares at least, the same on every row
  expect(lit(html(web))).toEqual([[2, 10]]);
  const skills = html(web, { domains: "skills" });
  expect(skills.match(/<li>/g)?.length).toBe(3); // Libft's three skills
  expect(skills).toContain("1 project · ≈ 462 XP");
  // the radar's scale: its top is the highest level rounded up to a multiple of 5 (10 here), a lit square per 5 %
  expect(skills).toContain('style="--of:20"');
  expect(lit(skills)).toEqual([[20, 20], [15, 20], [5, 20]]); // the highest level first
  expect(skills).toContain("Level 7.50 · 75% of 10"); // in the tip: the level and its share of the radar's top
  expect(skills).toMatch(/aria-label="[^"]*Rigor Level 7\.50/); // the level is read out too
  expect(html([])).toMatch(/aria-pressed="true">Skills/); // no RNCP domain: the skills
  expect(html(web)).toContain('data-preview="portfolio"'); // the portfolio is previewed, not downloaded (owner, 2026-11-23)
  expect(html(web)).not.toContain('data-download="portfolio"');
  expect(html(web).match(/class="seg dom-switch/g)?.length).toBe(2); // by the title, and on top of the rows for phones
  expect(html(web)).not.toContain("csv-bottom"); // phones: no Preview (owner, 2026-11-25)
});

test("Pace for a transcender: how long the Common Core took, and how far the alumni estimate is", () => {
  const f = new Fmt("en");
  const view = (o: { quests?: any[]; due?: string; alumnized?: string; period?: string } = {}) => ({ period: o.period || "student", derive: { alumni_due: o.due },
    report: { generated: "2026-11-23T10:00:00", projects: [], profile: { alumnized: o.alumnized }, insights: { pace: { months_since_kickoff: 26, xp_per_month: 100, months: [] } },
      extras: { cursus: [{ name: "42cursus", begin: "2024-09-02T08:00:00" }], quests: o.quests ?? [{ name: "Common Core Rank 06", validated: "2026-01-15T10:00:00" }], skills: [] } },
    all_projects: [] }) as any;
  const pace = (o = {}) => projects(new Page(f, view(o), "projects", {})).find((s) => s.id === "pace")!.html;
  const html = pace({ due: "2027-03-23" });
  expect(html).toContain(f.t("pace.transcended"));
  expect(html).toContain("16 months"); // 2 Sep 2024 → 15 Jan 2026
  expect(html).toContain(f.t("pace.alumni_in"));
  expect(html).toContain("≈ 4 months"); // 23 Nov 2026 → 23 Mar 2027
  expect(pace({ due: "2026-12-10" })).toContain("17 days left");
  expect(pace({ due: "paused" })).toContain(f.t("profile.paused"));
  expect(pace({ due: "2027-03-23", alumnized: "2026-11-01" })).not.toContain(f.t("pace.alumni_in")); // alumni already
  expect(pace({ quests: [] })).not.toContain(f.t("pace.transcended")); // not a transcender
  expect(pace({ quests: [{ name: "Exam Rank 06", validated: "2026-04-30T11:32:00" }] })).not.toContain(f.t("pace.transcended")); // the exam is no transcender (owner, 2026-12-14)
  expect(pace({ period: "piscine" })).not.toContain(f.t("pace.transcended"));
});

test("the grade tag takes its state's colour, as in Connections: Transcender orange, Alumni blue, a Cadet green", () => {
  const f = new Fmt("en");
  const card = (grade: string, quests: any[]) => profile(new Page(f, { period: "student", report: {
    profile: { login: "peer01", name: "Pat Peer" }, extras: { ...extras, titles: [], cursus: [{ name: "42cursus", level: 12, grade }], quests },
    summary: { validated: 0, projects: 0, attempts: 0, retries: 0, received: 0, given: 0 }, logtime: { total_seconds: 0, days_present: 0 }, projects: [] }, all_projects: [] } as any, "home", {}))[0].html;
  expect(card("Transcender", [{ name: "Common Core", validated: "2026-01-01" }])).toContain('class="badge tag k-grade g-outer">Transcender<');
  expect(card("Alumni", [])).toContain('class="badge tag k-grade g-alumni">Alumni<');
  expect(card("Cadet", [{ name: "Common Core Rank 02", validated: "2026-01-01" }])).toContain('class="badge tag k-grade g-cc">Cadet<');
});

test("Exams' table only beside 42 Madrid's figures (owner, 2026-12-11); there a passed exam's badge is the passed green, not the Outstanding one", async () => {
  const { projects } = await import("./projects"), { MADRID } = await import("./page");
  const html = projects(new Page(new Fmt("en"), { period: "student", all_projects: [], report: { profile: { login: "me" }, extras: { cursus: [], quests: [] }, projects: [],
    summary: {}, logtime: {}, insights: { exams: [{ name: "Exam Rank 02", passed: true, attempts: 1, best: 100, tries: [100] }] } } } as any, "projects", {})).map((s) => s.html).join("");
  if (!MADRID) return expect(html).not.toContain('<section id="exams">'); // every exam is in Time on projects instead
  expect(html).toContain('<span class="badge ok">');
  expect(html).not.toMatch(/<span class="badge out">[^<]*Passed/);
});


test("time on projects with a fail: each attempt's days and mark, the total, newest first; open ones up to now (owner, 2026-12-01)", () => {
  const D = 864e5, now = Date.parse("2026-12-01T12:00:00Z");
  const at = (n: number, start: string, days: number | null, mark: number | null, validated: boolean | null, status = "finished") =>
    ({ n, start_ms: Date.parse(start), end_ms: days === null ? null : Date.parse(start) + days * D, days, mark, validated, status });
  const projects = [
    { name: "ft_irc", attempts: [at(1, "2026-10-01T10:00:00Z", 12, 42, false), at(2, "2026-10-14T10:00:00Z", 4, 0, false), at(3, "2026-10-20T10:00:00Z", 18, 101, true)] },
    { name: "libft", attempts: [at(1, "2026-01-01T10:00:00Z", 9, 115, true)] }, // never failed: not listed
    { name: "Inception", attempts: [at(1, "2026-11-01T10:00:00Z", 5, 60, false), at(2, "2026-11-25T12:00:00Z", null, null, null, "in_progress")] },
  ];
  const out = failedTime(projects, now);
  expect(out.map((p) => p.name)).toEqual(["Inception", "ft_irc"]);
  expect(out[1]).toEqual({ name: "ft_irc", days: 34, exam: false, track: "", attempts: [{ mark: 42, days: 12, state: "fail", from: null, to: null }, { mark: 0, days: 4, state: "fail", from: null, to: null }, { mark: 101, days: 18, state: "pass", from: null, to: null }] });
  expect(out[0].attempts[1]).toMatchObject({ mark: null, days: 6, state: "open" });
  expect(out[0].days).toBe(11);
  // the report's open attempt (music-room, 2026-12-11): days 0 and end_ms the team's lock a minute after its start, still
  // open: up to now, with its dates for the tip
  const open = failedTime([{ name: "music-room", attempts: [at(1, "2026-05-28T21:11:00Z", 126, 0, false),
    { n: 2, start: "2026-10-08 12:49", start_ms: Date.parse("2026-10-08T10:49:00Z"), locked: "2026-10-08 12:52", closed: null, end_ms: Date.parse("2026-10-08T10:52:00Z"), days: 0, mark: null, validated: null, status: "in_progress" }] }], now);
  expect(open[0].attempts[1]).toEqual({ mark: null, days: 54, state: "open", from: "2026-10-08 12:49", to: null });
});

test("the Common Core projects whose skills no transcript has given yet, per track, for the Technical domains tip (owner, 2026-12-02)", () => {
  const { c, python } = unknownSkills();
  expect(python).not.toContain("Python Module 00"); // from a Python transcript
  expect(python).not.toContain("Fly-in");
  expect(c).not.toContain("Libft");
  expect([...c, ...python].some((n) => /exam/i.test(n))).toBe(false); // exams have no skills
  expect(new Set(c).size).toBe(c.length);
});

test("the skills' bars are rows of squares on the radar's scale, as Technical domains and the .io draw them (owner, 2026-12-02)", () => {
  const pg = new Page(new Fmt("en"), { period: "student", report: { extras: { skills: [{ name: "Rigor", level: 10 }, { name: "Unix", level: 5 }, { name: "Web", level: 0 }] }, projects: [] }, all_projects: [] } as any, "projects", {});
  const html = projects(pg).find((s) => s.id === "skills")!.html;
  expect(html).toContain('class="seatbars"');
  expect(html).not.toContain('class="hbars');
  const rows = [...html.matchAll(/<li><span class="sb-label"[^>]*>([^<]+)<\/span><span class="seats"[^>]*>((?:<i[^>]*><\/i>)+)<\/span>/g)].map((m) => [m[1], (m[2].match(/class="on"/g) || []).length]);
  expect(rows).toEqual([["Rigor", 20], ["Unix", 10]]); // the radar's top (10) is twenty squares; a skill at 0 has no row
});

test("the holy graph opens from a small globe at the end of the card's tags, not a button on a line of its own (owner, 2026-12-10)", () => {
  const html = profile(cardPage())[0].html;
  const tags = html.match(/<div class="pf-sub pf-tags">([\s\S]*?)<\/div><\/div><\/div>/)?.[1] || "";
  expect(tags).toMatch(/<a class="pf-holy" href="\/app\/holygraph[^"]*" aria-label="My Holy graph" title="My Holy graph"><svg/);
  expect(html).not.toContain("pf-actions");
});

// Time on projects with a fail (owner, 2026-12-10): exams in one group (every one, a first-try pass too), a Common Core |
// Outer Core | All switch, List | Chart; the attempt timeline ("Projects and retries") is gone
const ftPage = (q: Record<string, string> = {}, dev = true) => {
  const day = 864e5, t0 = Date.parse("2026-01-01T10:00:00Z");
  const att = (n: number, d0: number, days: number, mark: number, ok: boolean) => ({ n, start_ms: t0 + d0 * day, end_ms: t0 + (d0 + days) * day, start: "2026-01-01 10:00", days, mark, validated: ok, evals: [] });
  const all = [
    { ...at("ft_irc", "outer-core", [[0, 1]]), track: "outer-core", attempts: [att(1, 0, 12, 0, false), att(2, 20, 3, 125, true)] },
    { ...at("minishell", "rank-03", [[0, 1]]), attempts: [att(1, 1, 30, 40, false), att(2, 40, 9, 101, true)] },
    { ...at("Exam Rank 04", "rank-04", [[0, 1]], { exam: true }), attempts: [att(1, 50, 0.2, 100, true)] }, // passed the first time
    { ...at("Exam Rank 05", "rank-05", [[0, 1]], { exam: true }), attempts: [att(1, 60, 0.2, 0, false), att(2, 70, 0.2, 100, true)] },
  ];
  const D = { projects: all, extras: { cursus: [], skills: [] }, insights: {}, summary: {} };
  return projects(new Page(new Fmt("en"), { period: "student", report: D, all_projects: all, derive: {} } as any, "projects", q, dev));
};
const ftOf = (q: Record<string, string> = {}) => ftPage(q).find((s) => s.id === "failed-time")!.html;
const ftNames = (h: string) => [...h.matchAll(/<li class="ft-row[^"]*"[^>]*><p class="ft-head"><b>([^<]+)<\/b>/g)].map((m) => m[1]);

test("time on projects with a fail: the exams in a group of their own, a first-try pass too; a Common Core | Outer Core | All switch", () => {
  expect(ftOf()).not.toContain("check-link"); // the exams always, no box (owner, 2026-12-11)
  const h = ftOf();
  expect(ftNames(h)).toEqual(["minishell", "ft_irc", "Exam Rank 05", "Exam Rank 04"]);
  expect(h).toMatch(/<li class="ft-group"><h3>Exams<\/h3><\/li><li class="ft-row[^"]*"[^>]*><p class="ft-head"><b>Exam Rank 05/);
  expect(h).toContain('aria-label="Common Core or Outer Core"');
  expect(ftNames(ftOf({ ftz: "cc" }))).toEqual(["minishell", "Exam Rank 05", "Exam Rank 04"]);
  expect(ftNames(ftOf({ ftz: "outer" }))).toEqual(["ft_irc"]);
  expect(ftOf({ ftz: "outer" })).not.toContain("ft-group");
});

test("time on projects with a fail keeps each row to one line: a hidden +N before the chips, for the browser to fill (Dashboard fitChips)", () => {
  const h = ftOf();
  expect(h).toMatch(/<p class="ft-chips"><span class="ft-more" hidden><\/span><span class="ft-chip fail" data-tip="minishell · attempt 1 of 2\nMark 40 · failed\n30 days\n1 Jan 2026 → now"/);
});

test("time on projects with a fail as a chart: a bar per project, a block per attempt as long as its days, the bars on one scale", () => {
  const h = ftOf({ ftv: "chart" });
  expect(h).not.toContain("ft-chips");
  expect(ftNames(h)).toEqual(["minishell", "ft_irc", "Exam Rank 05", "Exam Rank 04"]);
  const bar = (name: string) => h.match(new RegExp(`<b>${name}</b>[\\s\\S]*?<span class="ft-bar" style="width:([\\d.]+)%">([\\s\\S]*?)</span>(?:<span class="ft-out">|</span></li>)`))!;
  expect(+bar("minishell")[1]).toBe(100); // the longest: 39 days
  expect(+bar("ft_irc")[1]).toBeCloseTo(15 / 39 * 100, 1);
  expect(bar("ft_irc")[2]).toMatch(/^<i class="ft-b fail" style="flex-grow:12"[^>]*><\/i><i class="ft-b pass" style="flex-grow:3"[^>]*><\/i>$/);
  expect(h).toMatch(/<b>ft_irc<\/b>[\s\S]*?<span class="ft-out">0<span class="arr">➜<\/span>125<\/span>/); // the marks always beside the bar (owner, 2026-12-11)
  expect(h).toMatch(/<b>Exam Rank 04<\/b>[\s\S]*?<span class="ft-out">100<\/span>/);
});

test("Projects and retries' attempt timeline is gone, in make dev too: the two cumulative charts stay", () => {
  const t = ftPage({}, true).find((s) => s.id === "timeline")!;
  expect(t.html).not.toContain('data-panel="timeline"');
  expect(t.nav).toBe("Retries and validated, cumulative");
  expect(t.html).toContain('data-panel="cum-retries"');
  expect(t.html).toContain('data-panel="cum-validated"');
});

test("your kickoff counts everyone or only who is still in (owner, 2026-12-14): a small switch by the title, only when the report has both", () => {
  const f = new Fmt("en");
  const alive = { rank: 2, size: 300, percentile: 99.7, median: 9.9, mine: 17.29, histogram: [{ level: 17, count: 1 }] };
  // a report read before 2026-12-14 has no alive: the switch is there, and on it says to read your history again
  const old = (kick?: string) => new Page(new Fmt("en"), cardPage().v as any, "home", kick ? { kick } : {});
  expect(profile(old())[0].html).toContain('role="switch"');
  expect(cardLines(old("alive"))[1]).toBe(f.t("standing.kick_refresh"));
  expect(profile(old("alive"))[0].html).toContain("/ 424</small>"); // everyone's figures meanwhile
  expect(profile(new Page(new Fmt("en"), { ...cardPage().v, promo: undefined } as any, "home", {}))[0].html).not.toContain('role="switch"'); // no kickoff, no switch
  const pg = (kick?: string) => new Page(new Fmt("en"), { ...cardPage().v, promo: { ...cardPage().v.promo, alive } } as any, "home", kick ? { kick } : {});
  const tab = (html: string) => /data-module="promo"><h3 class="tab">(.*?)<\/h3>/s.exec(html)![1];
  expect(tab(profile(pg())[0].html)).toMatch(/role="switch" aria-checked="false"[^>]*href="[^"]*kick=alive/); // in the title's line, off
  expect(tab(profile(pg("alive"))[0].html)).toMatch(/role="switch" aria-checked="true"[^>]*href="[^"]*kick=all/); // off is said in the address, so the browser keeps it
  expect(profile(pg())[0].html).not.toContain('class="seg'); // nothing under the figure
  expect(cardLines(pg())[1]).toBe(f.t("profile.promo_line", { pct: "99.5" }));
  expect(cardLines(pg("alive"))[1]).toBe(f.t("profile.promo_line_alive", { pct: "99.7" }));
  expect(profile(pg("alive"))[0].html).toContain("/ 300</small>");
  expect(tab(profile(pg("nope"))[0].html)).toContain('aria-checked="false"'); // an unknown value is everyone
});

test("the path so far marks Transcender at the Common Core's Rank 06 quest, never at the exam of that name (owner, 2026-12-14)", () => {
  const f = new Fmt("en");
  const path = (quests: any[]) => profile(new Page(f, { period: "student", report: { generated: "2026-11-23T10:00:00",
    profile: { login: "peer01" }, extras: { ...extras, titles: [], cursus: [{ name: "42cursus", level: 9.98, grade: "Cadet", begin: "2025-03-17T08:00:00" }], quests },
    summary: { validated: 0, projects: 0, attempts: 0, retries: 0, received: 0, given: 0 }, logtime: { total_seconds: 0, days_present: 0 }, projects: [] }, all_projects: [] } as any, "home", {}))
    .find((s) => s.id === "path")?.html || "";
  const exam = path([{ name: "Common Core Rank 05", validated: "2026-03-13T23:27:00" }, { name: "Exam Rank 06", validated: "2026-04-30T11:32:00" }]);
  expect(exam).not.toContain(f.t("profile.transcender"));
  expect(exam).not.toContain("phase oc");
  expect(path([{ name: "Common Core Rank 06", validated: "2026-04-30T11:32:00" }])).toContain(f.t("profile.transcender"));
});
