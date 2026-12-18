import { expect, test } from "vitest";
import { Fmt } from "../fmt";
import { plain } from "../lib/h";
import { Page } from "./page";
import { lightView, nowPage, rows, until } from "./now";

// synthetic figures only; Sunday 29 Nov 2026, 12:00 in Madrid
const NOW = Date.parse("2026-11-29T11:00:00Z");
const f = new Fmt("en");
const N = (more: any = {}) => ({
  generated: "2026-11-29T10:30:00+00:00",
  profile: { login: "peer01", name: "Peer One", level: 11.42, grade: "Learner", wallet: 576, correction_point: 7, on_campus: true },
  extras: { cursus: [{ name: "42cursus", grade: "Learner", level: 11.42 }], quests: [{ name: "Common Core Rank 04", validated: "2026-10-01 12:00" }] },
  projects: [
    { id: 1, name: "ft_irc", slug: "ft_irc", status: "finished", validated: true, mark: 101, marked: "2026-11-25 11:00", attempts: [] },
    { id: 2, name: "Inception", slug: "inception", status: "in_progress", validated: null, mark: null, marked: null, attempts: [] },
  ],
  coalition: { name: "Zefiria", color: "#E39F0B", score: 5836, place: 2, of: 4 },
  bonus: [
    { hours: 50, points: 500, window_h: 21, need_h: 29, last: null, from: null, state: "short", until: "2026-12-01T00:00:00+00:00" },
    { hours: 80, points: 1000, window_h: 21, need_h: 59, last: null, from: null, state: "short", until: "2026-12-02T06:00:00+00:00" },
  ],
  bonus_paused: false,
  ahead: [
    { at: "2026-11-29 16:30", at_ms: Date.parse("2026-11-29T15:30:00Z"), role: "corrector", project: "ft_irc" },
    { at: "2026-11-30 10:00", at_ms: Date.parse("2026-11-30T09:00:00Z"), role: "corrected", project: null },
    { at: "2026-12-20 10:00", at_ms: Date.parse("2026-12-20T09:00:00Z"), role: "corrected", project: "far" }, // past the 14 days shown
  ],
  points: { given_7d: 9, doubles_3d: 0, sale_at: null },
  ...more,
});
const S = (pool: any) => ({ generated_at: "2026-11-23T03:00:00Z", week: { from: "2026-11-16", to: "2026-11-22", per_student: 2.4, passed: 480, exams_passed: null, outstanding: 210 }, pool });
const sale = { state: "sale", sale: { start: "2026-11-22", end: "2026-11-28", refunded: 496, drain: { median: 800 }, eta_end: { early: "2026-12-02", end: "2026-12-03", late: "2026-12-04" } } };

test("how long until, as the timetable says it", () => {
  expect(until(f, NOW - 1, NOW)).toBe("Now");
  expect(until(f, Date.parse("2026-11-29T15:30:00Z"), NOW)).toBe("Today 16:30");
  expect(until(f, Date.parse("2026-11-30T09:00:00Z"), NOW)).toBe("Tomorrow 10:00");
  expect(until(f, Date.parse("2026-12-05T09:00:00Z"), NOW)).toBe("In 6 days");
  expect(until(f, Date.parse("2027-01-20T09:00:00Z"), NOW)).toBe("~7 weeks");
});

test("what is on comes first, then by time; the sale says when it should run dry, as an estimate", () => {
  const r = rows(f, N(), S(sale), NOW);
  expect(r[0]).toMatchObject({ when: "Now", what: "Evaluation points sale", live: true, est: true, who: "madrid" });
  expect(r[0].sub).toContain("3 Dec 2026 (between 2 Dec 2026 and 4 Dec 2026)");
  expect(r.map((x) => x.what)).toEqual(["Evaluation points sale", "You evaluate ft_irc", "42 Madrid's weekly count", "You are evaluated on an evaluation", "Logtime bonus: 500 for 50h"]);
  expect(r.some((x) => x.what.includes("far"))).toBe(false);
  expect(r.some((x) => x.what.includes("80 h"))).toBe(false); // 59 h away: not yet
});

test("an old sale from the count is not claimed; your own refunds or +2 say one is on", () => {
  expect(rows(f, N(), S(sale), Date.parse("2026-12-10T11:00:00Z")).some((x) => x.live)).toBe(false);
  const mine = rows(f, N({ points: { given_7d: 3, doubles_3d: 1, sale_at: null } }), null, NOW);
  expect(mine[0]).toMatchObject({ what: "Evaluation points sale", sub: "Seen in your own points: a refund or a +2 in the last few days.", est: false });
});

test("the logtime bonus: ready at the next logout, in cooldown until a date, or paused", () => {
  const ready = rows(f, N({ bonus: [{ hours: 50, points: 500, window_h: 52.3, need_h: 0, state: "ready" }] }), null, NOW);
  expect(ready[0]).toMatchObject({ when: "At logout", sub: "You have 52.3h in the last 7 days: your next logout earns it." });
  const cool = rows(f, N({ bonus: [{ hours: 50, points: 500, window_h: 60, need_h: 0, state: "cooldown", last: "2026-11-26T10:00:00Z", from: "2026-12-03T10:00:00Z" }] }), null, NOW);
  expect(cool.find((x) => x.what.startsWith("Logtime bonus"))?.when).toBe("In 4 days");
  const paused = rows(f, N({ bonus_paused: true }), null, NOW);
  expect(paused.filter((x) => x.what.startsWith("Logtime bonus"))).toEqual([]);
  expect(paused[0].what).toBe("The logtime bonus looks paused");
});

test("the hucha filling is an estimate; nothing ahead says so", () => {
  const filling = rows(f, N({ ahead: [], bonus: [] }), S({ state: "filling", eta: { early: "2027-01-20", full: "2027-01-25", late: "2027-02-01" } }), NOW);
  expect(filling.at(-1)).toMatchObject({ what: "The evaluation points pool fills", est: true, when: "~8 weeks" });
  const pg = new Page(f, lightView(N()), "home", {});
  expect(nowPage(pg, N({ ahead: [], bonus: [] }), null, null, { now: NOW, full: false, busy: false })[0].html).toContain("Nothing ahead in the next 14 days.");
});

/** The row of the "You and 42 Madrid" table whose header is `label`. */
const row = (html: string, label: string) => html.split("<tr").find((r) => r.includes(`>${label}<`)) || "";

test("you and 42 Madrid: your figures beside the count's last week and the hourly ones, with the whole-history button", () => {
  const n = N({ points: { given_7d: 9, given_week: 3, week_from: "2026-11-16", doubles_3d: 0, sale_at: null },
    projects: [...N().projects, { id: 3, name: "push_swap", slug: "push_swap", status: "finished", validated: true, mark: 100, marked: "2026-11-18 12:00", attempts: [] },
      { id: 4, name: "Exam Rank 03", slug: "exam-rank-03", status: "finished", validated: true, mark: 100, marked: "2026-11-22 20:00", attempts: [] }] });
  const pg = new Page(f, lightView(n), "home", {});
  const [next, ym, foot] = nowPage(pg, n, { on_campus: 214, level_median: 7.8, students: 2400 }, S(sale), { now: NOW, full: false, busy: false, madrid: true });
  expect(next.html).not.toContain("<aside"); // the old "You" column
  expect(ym.id).toBe("you-madrid");
  expect(plain(ym.html)).toContain("You and 42 Madrid");
  expect(ym.html).toContain(f.day("2026-11-16"));
  expect(row(ym.html, "Level")).toContain("11.42");
  expect(row(ym.html, "Level")).toContain("Milestone 5 · Learner");
  expect(row(ym.html, "Level")).toContain(f.level(7.8));
  expect(row(ym.html, "Level")).toContain("median of 2,400");
  expect(row(ym.html, "Evaluations given")).toMatch(/>3<.*>2\.4<.*per student/s);
  expect(row(ym.html, "Projects passed")).toMatch(/>1<.*>480<.*in all/s); // push_swap; the exam apart
  expect(row(ym.html, "Exams passed")).toMatch(/>1<.*&lt; 5/s);
  expect(row(ym.html, "Outstandings")).toMatch(/>·<.*>210</s);
  expect(row(ym.html, "On campus now")).toMatch(/>Yes<.*>214<.*people/s);
  expect(row(ym.html, "Evaluation points")).toMatch(/>7<.*sale on/s);
  expect(row(ym.html, "Zefiria")).toContain("2 of 4");
  expect(row(ym.html, "Wallet")).toContain("576 ₳");
  expect(ym.html).toContain("data-full");
  expect((foot.html.match(/<i class="on"/g) || []).length).toBe(5); // milestones 0 to 4 done, 5 the current one
  expect(foot.html).toContain('<i class="now"');
  const busy = nowPage(pg, n, null, null, { now: NOW, full: false, busy: true, madrid: true })[1].html;
  expect(busy).toContain("Reading your whole history");
  expect(busy).not.toContain("data-full");
  expect(nowPage(pg, n, null, null, { now: NOW, full: true, busy: false, madrid: true })[1].html).not.toMatch(/data-full|nx-reading/);
});

test("you and 42 Madrid without the count nor the hourly figures: your column, dots for 42 Madrid", () => {
  const n = N({ points: null });
  const ym = nowPage(new Page(f, lightView(n), "home", {}), n, null, null, { now: NOW, full: false, busy: false, madrid: true })[1].html;
  expect(plain(ym)).toContain("You and 42 Madrid");
  expect(ym).not.toMatch(/undefined|NaN|null/);
  expect(row(ym, "Level")).toMatch(/11\.42.*>·</s);
  expect(row(ym, "Evaluations given")).toMatch(/>·<.*>·</s);
});

test("your evaluations stand beside the count's week only when it is the same week; else your last 7 days, said so", () => {
  const n = N({ points: { given_7d: 9, given_week: 3, week_from: "2026-11-23", doubles_3d: 0, sale_at: null } });
  const ym = nowPage(new Page(f, lightView(n), "home", {}), n, null, S(null), { now: NOW, full: false, busy: false, madrid: true })[1].html;
  expect(row(ym, "Evaluations given")).toMatch(/>9<.*in the last 7 days.*>2\.4</s);
  const half = nowPage(new Page(f, lightView(n), "home", {}), n, null, S({ state: "filling", net: 416, capacity: { median: 800 } }), { now: NOW, full: false, busy: false, madrid: true })[1].html;
  expect(row(half, "Evaluation points")).toMatch(/52%.*of the pool/s);
});

test("every value is escaped; more than twelve projects fold into a list", () => {
  const many = Array.from({ length: 15 }, (_, i) => ({ id: i, name: i ? `p${i}` : "<img src=x>", slug: `p${i}`, status: "finished", validated: true, mark: 100, marked: `2026-11-${String(10 + i).padStart(2, "0")} 10:00`, attempts: [] }));
  const n = N({ projects: many, ahead: [{ at: "", at_ms: Date.parse("2026-11-29T15:30:00Z"), role: "corrector", project: "<b>x</b>" }] });
  const html = nowPage(new Page(f, lightView(n), "home", {}), n, null, null, { now: NOW, full: false, busy: false }).map((s) => s.html).join("");
  expect(html).not.toContain("<img src=x>");
  expect(html).not.toContain("<b>x</b>");
  expect(html).toContain("+3 more");
});

test("before your summary lands, the You column says nothing it does not know (no 0, no No)", () => {
  const ym = nowPage(new Page(f, lightView(null), "home", {}), null, { on_campus: 214, level_median: 7.8, students: 2400 }, S(sale), { now: NOW, full: false, busy: false, madrid: true })[1].html;
  for (const label of ["Level", "Projects passed", "Exams passed", "On campus now", "Evaluation points", "Wallet"]) expect(row(ym, label)).toMatch(/<\/th><td class="ym-none">·<\/td>/);
  expect(row(ym, "Projects passed")).toContain(">480<"); // 42 Madrid's side is known
});

test("the hucha on top: filled to the pool's share with when it fills; on sale it bursts; none without a count (owner, 2026-12-01)", () => {
  const pg = new Page(f, lightView(N()), "home", {}), o = { now: NOW, full: false, busy: false };
  const filling = { state: "filling", net: 416, capacity: { median: 800 }, eta: { early: "2026-12-20", full: "2026-12-27", late: "2027-01-03" } };
  const top = nowPage(pg, N(), null, S(filling), o)[0];
  expect(top.id).toBe("next"); // above the timetable, in its section
  expect(top.html).toContain('data-share="0.52"');
  expect(top.html).toContain("52%");
  expect(top.html).not.toContain("burst");
  const sold = nowPage(pg, N(), null, S(sale), o)[0].html;
  expect(sold).toMatch(/class="hucha[^"]* burst"/);
  expect(sold).toContain("Sale on");
  expect(nowPage(pg, N(), null, null, o)[0].html).not.toContain("hucha");
});

test("my logtime bonus as a ring of the 50 h tier: hours of 50, and what comes next", () => {
  const pg = new Page(f, lightView(N()), "home", {}), o = { now: NOW, full: false, busy: false };
  const top = nowPage(pg, N(), null, null, o)[0].html;
  expect(top).toContain('data-ring="0.42"'); // 21 of 50 h
  expect(top).toContain(">21h<");
  expect(top).toContain("of 50h");
  const ready = nowPage(pg, N({ bonus: [{ hours: 50, points: 500, window_h: 51, need_h: 0, state: "ready", until: "2026-11-29T11:00:00+00:00" }] }), null, null, o)[0].html;
  expect(ready).toContain('data-ring="1"');
  expect(nowPage(pg, N({ bonus_paused: true }), null, null, o)[0].html).toContain(f.t("now.bonus_paused"));
});

test("review: a bonus tier with no hours draws an empty ring, never NaN; the hucha bursts once a tab, then stays cracked", () => {
  const pg = new Page(f, lightView(N()), "home", {}), o = { now: NOW, full: false, busy: false };
  const empty = nowPage(pg, N({ bonus: [{ hours: 0, points: 500, window_h: 3, need_h: 0, state: "short", until: "2026-12-01T00:00:00+00:00" }] }), null, null, o)[0].html;
  expect(empty).toContain('data-ring="0"');
  expect(empty).not.toContain("NaN");
  sessionStorage.removeItem("hucha:played");
  const first = nowPage(pg, N(), null, S(sale), o)[0].html, again = nowPage(pg, N(), null, S(sale), o)[0].html;
  expect(first).toMatch(/class="hucha play burst"/);
  expect(again).toMatch(/class="hucha burst"/);
});
