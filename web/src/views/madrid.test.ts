import { expect, test } from "vitest";
import { Fmt } from "../fmt";
import { Page, type PageKey } from "./page";
import { examsPage, summaryPage } from "./madrid";

// synthetic figures only
const pageOf = (key: PageKey, projects: any[] = []) =>
  new Page(new Fmt("en"), { period: "student", report: { extras: {}, projects }, all_projects: projects } as any, key, {});
const base = { generated_at: "2026-11-23T03:00:00Z", requests: 1800, seconds: 2000, people: { total: 1200, by_state: { active: 400, blackholed: 700, transcender: 60, alumni: 40 } }, cohorts: [] };
const tips = (html: string) => [...html.matchAll(/data-tip="([^"]*)"/g)].map((m) => m[1].replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&amp;/g, "&"));

test("last week as one line of figures (stats), each tip saying the figures, then how it counts (who is left out, under 5)", () => {
  const week = { from: "2026-11-16", to: "2026-11-22", evaluations: 3120, students: 1300, per_student: 2.4, outstanding: 210, negative_flags: 95,
    passed: 480, failed: 160, exams_passed: 70, exams_failed: null, blackholed: 12 };
  const [w] = summaryPage(pageOf("madrid"), { ...base, week, weeks: [] });
  expect(w.id).toBe("week");
  expect(w.html).toContain("16 Nov – 22 Nov 2026");
  expect((w.html.match(/<li class="wl-i[^"]*" data-tip=/g) || []).length).toBe(6);
  const [evals, , , exams] = tips(w.html);
  expect(evals.split("\n").slice(0, 3)).toEqual(["Evaluations · 16 Nov – 22 Nov 2026", "3,120 evaluations · 2.4 per student (1,300 students)", "---"]);
  expect(evals).toContain("# How it counts");
  expect(evals).toContain("Left out: staff and whoever asked to be left out of the statistics.");
  expect(exams).toContain("failed: < 5"); // under 5: no share made up from it
  expect(exams).toContain("· – passed");
});

test("the twelve weeks as two charts, and who is here; a count from before the weekly figures shows what it has", () => {
  const weeks = Array.from({ length: 12 }, (_, i) => ({ from: `2026-09-${String(i + 1).padStart(2, "0")}`, evaluations: 100 + i, passed: 20, failed: 5 }));
  const ids = summaryPage(pageOf("madrid"), { ...base, weeks }).map((s) => s.id);
  expect(ids).toEqual(["week", "trend", "people"]); // week: "comes with the next count"
  expect(summaryPage(pageOf("madrid"), null)[0].html).toContain("No campus count yet");
});

const exam = (slug: string, name: string, more: any) => ({ slug, name, track: slug.startsWith("42next") ? "python" : "c", milestone: "rank-02", ...more });

test("each exam: who signed up, passed, how many sittings failed, passed the first time, in which sitting, median days, and you", () => {
  const stats = { ...base, projects: [
    exam("exam-rank-03", "Exam Rank 03", { registered: 848, passed: 769, attempts: 1976, failed_attempts: 1204, first_try: 366, tries: [366, 175, 86, 142], median_days: 11 }),
    exam("exam-rank-02", "Exam Rank 02", { registered: 1222, passed: 1009, attempts: 4121, failed_attempts: 3087, first_try: 320, tries: [320, 206, 152, 331], median_days: 21.5 }),
    exam("42next-exam-rank-06", "Exam Rank 06", { registered: 3, passed: 2, attempts: 7, failed_attempts: 5, first_try: 1, tries: [1, 0, 1, 0], median_days: null }),
    { slug: "42cursus-libft", name: "Libft", track: "c", registered: 2000 }] };
  const mine = [{ slug: "exam-rank-02", exam: true, attempts: [{ validated: false }, { validated: true }] }, { slug: "exam-rank-03", exam: true, attempts: [{ validated: false }] }];
  const [c, py] = examsPage(pageOf("exams", mine), stats);
  expect(c.id).toBe("exams-c");
  const rows = [...c.html.matchAll(/<tr>(.*?)<\/tr>/gs)].slice(1).map((m) => [...m[1].matchAll(/<td[^>]*>(.*?)<\/td>/gs)].map((d) => d[1]));
  expect(rows.map((r) => r[0])).toEqual(["Exam Rank 02", "Exam Rank 03"]);
  expect(rows[0].slice(1, 6)).toEqual(["1,222", "83% · 1,009", "4,121", "75%", "32%"]);
  expect(rows[0][7]).toBe("21.5");
  expect(rows[0][8]).toBeUndefined(); // stats: nothing of yours
  expect(rows[1][8]).toBeUndefined();
  expect(c.html).toContain("The hardest: Exam Rank 02. 75% of its sittings fail");
  expect(tips(c.html).find((t) => t.startsWith("Exam Rank 02\nMedian sitting: 2"))).toContain("Sitting 4 or later: 331 (33%)");
  expect(py.id).toBe("exams-python"); // 1 to 4 signed up: exact figures (policy v8)
  expect(py.html).toContain("67% · 2");
});

test("42 Madrid is one link of the band, its tabs have addresses of their own and none repeats a page of yours", async () => {
  const { PAGES, PATHS, CAMPUS_TABS } = await import("./page");
  expect(PAGES.at(-1)).toBe("madrid");
  expect(PAGES).not.toContain("exams");
  expect(CAMPUS_TABS.map((k) => PATHS[k])).toEqual(["/app/madrid", "/app/madrid/exams", "/app/madrid/42cursus", "/app/madrid/piscine"]);
});

test("your exams beside 42 Madrid's: the share passing the first time and the median days, your own track's when both share a name", async () => {
  const { examMadrid } = await import("./projects");
  const mine = [
    { slug: "exam-rank-04", name: "Exam Rank 04", exam: true, attempts: [{ start: "2025-03-01 10:00" }, { start: "2025-04-01 10:00" }] },
    { slug: "42next-exam-rank-04", name: "Exam Rank 04", exam: true, attempts: [{ start: "2025-09-01 10:00" }] }];
  const stats = { projects: [exam("exam-rank-04", "Exam Rank 04", { registered: 686, passed: 647, first_try: 357, median_days: 12.7 }),
    exam("42next-exam-rank-04", "Exam Rank 04", { registered: 59, passed: 50, first_try: null, median_days: 5.7 })] };
  const pg = pageOf("projects", mine);
  const c = examMadrid(pg, { name: "Exam Rank 04", attempts: 2, tries: [{ date: "2025-03-01" }, { date: "2025-04-01" }] }, stats)!;
  expect(c.text).toBe("55% first time · 12.7 days");
  expect(c.tip.split("\n")).toContain("# How it counts");
  expect(examMadrid(pg, { name: "Exam Rank 04", attempts: 1, tries: [{ date: "2025-09-01" }] }, stats)!.text).toBe("< 5 first time · 5.7 days");
  expect(examMadrid(pg, { name: "Exam Rank 04", attempts: 1, tries: [{ date: "2025-09-01" }] }, null)).toBeNull(); // no count yet
  const piscine = pageOf("projects", [{ slug: "c-piscine-exam-00", name: "C Piscine Exam 00", exam: true, attempts: [{ start: "2024-07-05 10:00" }] }]);
  expect(examMadrid(piscine, { name: "C Piscine Exam 00", attempts: 1, tries: [{ date: "2024-07-05" }] },
    { projects: [], piscine: { projects: [{ slug: "c-piscine-exam-00", registered: 3958, passed: 810, median_mark: 48 }] } })!.text).toBe("20% passed · mark 48");
});

test("the hucha during a sale: when it should run dry at its pace, from what the last sales paid out", () => {
  const pool = { state: "sale", sale: { start: "2026-11-22", end: "2026-11-28", full: "2026-11-20", refunded: 496,
    drain: { median: 800, low: 761, high: 853 }, eta_end: { early: "2026-12-02", end: "2026-12-03", late: "2026-12-04" } },
    capacity: { median: 750, low: 668, high: 873, cycles: 6 }, week: [], weeks: [], sales: [] };
  const html = summaryPage(pageOf("madrid"), { ...base, weeks: [], pool }).map((s) => s.html).join("");
  expect(html).toContain("runs dry around 3 Dec 2026 (between 2 Dec 2026 and 4 Dec 2026)");
  expect(html).toContain("761 to 853 points (800 as a rule)");
});

test("42 Madrid's charts are about others: slate, never the accent (owner's colour rule, 2026-12-01)", () => {
  const weeks = Array.from({ length: 12 }, (_, i) => ({ from: `2026-09-${String(i + 1).padStart(2, "0")}`, evaluations: 100 + i, passed: 20, failed: 5 }));
  const pool = { state: "filling", net: 400, capacity: { median: 800 }, week: [], weeks: weeks.map((w) => ({ from: w.from, donated: 50, refunded: 10 })), sales: [] };
  const html = summaryPage(pageOf("madrid"), { ...base, weeks, pool }).map((s) => s.html).join("");
  expect(html).not.toContain("var(--accent-data)");
  expect(html).toContain("var(--slate)");
});

test("42 Madrid shows the four coalitions' standing, live, with or without a weekly count (owner, 2026-12-01)", () => {
  const coalitions = [{ name: "Marventis", score: 30, color: "#1E88E5", rank: 1 }, { name: "Zefiria", score: 10, color: "#E39F0B", rank: 2 }];
  const withCount = summaryPage(pageOf("madrid"), { ...base, weeks: [], coalitions });
  const c = withCount.find((s) => s.id === "coalitions")!;
  expect(c.html).toContain("Marventis");
  expect(c.html).not.toContain('class="mine"');
  expect(summaryPage(pageOf("madrid"), { coalitions }).map((s) => s.id)).toContain("coalitions");
});

test("each sale's start and end, told two ways with how many cases back it; the one going on says so (owner, 2026-12-02)", () => {
  const f = new Fmt("en");
  const pool = { state: "sale", sale: { start: "2026-11-22", end: "2026-12-02", full: "2026-11-20", refunded: 600 }, week: [], weeks: [], sales: [],
    sale_ends: [{ start: "2026-11-22 12:37", ongoing: true },
      { start: "2026-09-06 21:51", ongoing: false, refund_end: "2026-10-04", booked_end: "2026-10-04 18:12", short_end: "2026-10-04", short_n: 37, samples: 412 }] };
  const html = summaryPage(pageOf("madrid"), { ...base, weeks: [], pool }).map((s) => s.html).join("");
  expect(html).toContain('data-panel="pool-ends"');
  expect(html).toContain(f.day("2026-11-22"));
  expect(html).toContain("18:12");
  expect(html).toContain("37");
  expect(html).toContain("412");
});

test("a sale's end with no spread says the day once, not 'between that day and that day'", () => {
  const f = new Fmt("en");
  const pool = { state: "sale", sale: { start: "2026-11-22", end: "2026-12-02", full: "2026-11-20", refunded: 600, eta_end: { end: "2026-12-04", early: "2026-12-04", late: "2026-12-04" },
    drain: { median: 900, low: 800, high: 1000 } }, week: [], weeks: [], sales: [] };
  const html = summaryPage(pageOf("madrid"), { ...base, weeks: [], pool }).map((s) => s.html).join("");
  expect(html).toContain(f.day("2026-12-04"));
  expect(html.split(f.day("2026-12-04")).length - 1).toBe(1);
});

test("stats: last week's leaders by login, the exams by rank, and each coalition's points last week and this week", () => {
  const week = { from: "2026-11-16", to: "2026-11-22", evaluations: 300, passed: 40, failed: 9, exams_passed: 8, exams_failed: 20, blackholed: 6, transcended: null,
    exams: { "rank-03": { passed: null, failed: 7 }, "rank-02": { passed: 8, failed: 13 } },
    top: { evaluators: [{ login: "peer02", n: 31 }, { login: "peer07", n: 1 }], projects: [] } };
  const coalitions = [{ name: "Zefiria", score: 1500, color: "#E39F0B", rank: 1 }, { name: "Tiamant", score: 1200, color: "#7FB238", rank: 2 }];
  const coalition_weeks = [{ from: "2026-11-16", scores: { Zefiria: 1000, Tiamant: 1100 } }, { from: "2026-11-23", scores: { Zefiria: 1400, Tiamant: 1150 } }];
  const S = summaryPage(pageOf("madrid"), { ...base, week, weeks: [], coalitions, coalition_weeks });
  expect(S.map((s) => s.id).slice(0, 3)).toEqual(["week", "leaders", "coalitions"]);
  const w = S[0].html;
  expect(w.indexOf("Rank 02")).toBeLessThan(w.indexOf("Rank 03"));
  expect(w).toContain("ft_transcendence validated");
  const lead = S[1].html;
  expect(lead).toMatch(/31<\/b><span class="ld-who">peer02<\/span><span class="ld-u">evaluations/);
  expect(lead).toMatch(/1<\/b><span class="ld-who">peer07<\/span><span class="ld-u">evaluation</);
  expect(lead).toContain("Nobody last week.");
  const coal = S[2].html;
  expect(coal).toMatch(/Zefiria<\/th><td class="num">1,500<\/td><td class="num">\+400<\/td><td class="num cw-now">\+100<\/td>/);
  expect(coal).toMatch(/Tiamant<\/th><td class="num">1,200<\/td><td class="num">\+50<\/td><td class="num cw-now">\+50<\/td>/);
  expect(coal).toContain("Points gained each week");
  const first = summaryPage(pageOf("madrid"), { ...base, week, weeks: [], coalitions, coalition_weeks: coalition_weeks.slice(1) })[2].html;
  expect(first).toContain("last week&#39;s points show from next Monday on");
  expect(first).not.toContain("Points gained each week");
  // a week first read mid-week, or a week missing between two, has no gain to show: "–", never a short or double week
  const late = [coalition_weeks[0], { ...coalition_weeks[1], late: true }];
  const lateHtml = summaryPage(pageOf("madrid"), { ...base, week, weeks: [], coalitions, coalition_weeks: late })[2].html;
  expect(lateHtml).toMatch(/Zefiria<\/th><td class="num">1,500<\/td><td class="num">–<\/td><td class="num cw-now">\+100<\/td>/);
  expect(lateHtml).toContain("This week counts from");
  const gap = [coalition_weeks[0], { ...coalition_weeks[1], from: "2026-11-30" }];
  expect(summaryPage(pageOf("madrid"), { ...base, week, weeks: [], coalitions, coalition_weeks: gap })[2].html).toMatch(/Zefiria<\/th><td class="num">1,500<\/td><td class="num">–<\/td>/);
});
