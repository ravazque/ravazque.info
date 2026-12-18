import { expect, test } from "vitest";
import { Fmt } from "../fmt";
import { allPoints, coalition, everySource, monthsBySource, tigSplit } from "./coalition";
import { Page } from "./page";

const award = (i: number) => ({ at: `2026-01-${String(1 + i).padStart(2, "0")}T10:00:00.000Z`, key: "evaluations", points: 250, id: i });
const pageWith = (points: any) => new Page(new Fmt("en"), { report: { coalition_points: points, given: [{ id: 3, project: "minishell" }], projects: [] }, all_projects: [] } as any, "coalition", {});

test("All points lists every award, with what it came from", () => {
  const html = allPoints(pageWith({ awards: [award(3), award(2), award(1)], recent: [award(3)] }));
  expect(html.match(/<li>/g)?.length).toBe(3);
  expect(html).toContain("Evaluated minishell");
});

test("a report saved before every award was kept shows its latest ones", () => {
  expect(allPoints(pageWith({ recent: [award(3), award(2)] })).match(/<li>/g)?.length).toBe(2);
});

test("a deduction in All points reads as minus, in red, never +-", () => {
  const html = allPoints(pageWith({ awards: [{ ...award(2), points: -250 }, award(1)] }));
  expect(html).not.toContain("+-");
  expect(html).toContain('<span class="when neg">-250</span>');
  expect(html).toContain('<span class="when">+250</span>');
});

const tig = (at: string, points = -2100) => ({ at, key: "other", points, id: 1 });

test("points taken away are TIGs, apart from the other sources and in their month", () => {
  const P = { sources: [{ key: "evaluations", points: 500, count: 2 }, { key: "other", points: -2520, count: 3 }],
    months: [{ month: "2026-01", logtime: 0, other: -3700 }, { month: "2026-02", logtime: 500, other: 1680 }],
    awards: [tig("2026-01-10T10:00:00Z"), tig("2026-01-20T10:00:00Z"), { at: "2026-01-21T10:00:00Z", key: "evaluations", points: 500, id: 2 },
      { at: "2026-02-21T10:00:00Z", key: "other", points: 1680, id: 3 }] };
  const { sources, months } = tigSplit(P);
  expect(sources).toEqual([{ key: "evaluations", points: 500, count: 2 }, { key: "other", points: 1680, count: 1 }, { key: "tigs", points: -4200, count: 2 }]);
  expect(months[0]).toEqual({ month: "2026-01", logtime: 0, other: 500, tigs: -4200 });
  expect(months[1]).toEqual({ month: "2026-02", logtime: 500, other: 1680, tigs: 0 });
});

test("with no other source left, Other goes; a report without every award stays as it was", () => {
  expect(tigSplit({ sources: [{ key: "other", points: -2100, count: 1 }], months: [], awards: [tig("2026-01-10T10:00:00Z")] }).sources.map((s: any) => s.key)).toEqual(["tigs"]);
  const old = { sources: [{ key: "other", points: -2100, count: 1 }], months: [{ month: "2026-01", logtime: 0, other: -2100 }], recent: [] };
  expect(tigSplit(old).sources).toEqual(old.sources);
  expect(tigSplit(old).months[0].tigs).toBe(0);
});

test("All points calls a deduction a TIG", () => {
  const html = allPoints(pageWith({ awards: [tig("2026-01-10T10:00:00Z")] }));
  expect(html).toContain("TIGs");
  expect(html).not.toContain(">Other<");
});

test("All points shows templates of the rows to come while it has room, and none once it is full", () => {
  const fill = (n: number) => allPoints(pageWith({ awards: Array.from({ length: n }, (_, i) => award(i % 20)) }));
  expect(fill(2)).toContain('class="fill"');
  expect(fill(24)).not.toContain('class="fill"');
});

test("every source shows, at nothing too: biggest first, zeros in their order, what takes points away last", () => {
  const keys = (src: any[]) => everySource(src).map((s: any) => [s.key, s.points]);
  expect(keys([{ key: "tigs", points: -2100, count: 1 }, { key: "projects", points: 900, count: 1 }])).toEqual([["projects", 900], ["evaluations", 0], ["exams", 0], ["logtime_50", 0],
    ["logtime_80", 0], ["wallet", 0], ["other", 0], ["tigs", -2100]]);
  expect(everySource([]).map((s: any) => s.count)).toEqual([0, 0, 0, 0, 0, 0, 0, 0]);
});

test("Points by source reads from its title, with every source, also for someone with no points yet", () => {
  const f = new Fmt("en");
  const html = coalition(pageWith({ total: 0, count: 0, sources: [], months: [], awards: [], bonuses: [] })).map((s) => s.html).join("");
  expect(html).not.toContain("centred");
  for (const k of ["evaluations", "projects", "exams", "logtime_50", "logtime_80", "wallet", "other", "tigs"]) expect(html).toContain(f.t(`coal.src.${k}`));
});

test("Points by source lists every source, the ones at nothing too, in three colours: the page's accent, a tone of it for the hours, red for TIGs", () => {
  const P = { total: 600, count: 3, sources: [{ key: "evaluations", points: 500, count: 1 }, { key: "logtime_50", points: 400, count: 1 }, { key: "tigs", points: -300, count: 1 }],
    months: [], awards: [], bonuses: [] };
  const pg = new Page(new Fmt("en"), { report: { profile: { coalition: { name: "Ignisaria", color: "#ff6950" } }, coalition_points: P, given: [], projects: [] }, all_projects: [] } as any, "coalition", {});
  const html = coalition(pg).map((s) => s.html).join("");
  const list = html.slice(html.indexOf('class="src-list"'));
  expect(list.match(/<li/g)?.length).toBe(8);
  expect(html).not.toContain("none_from");
  const colours = new Set([...list.matchAll(/class="sw" style="background:([^"]+)"/g)].map((m) => m[1]));
  expect(colours.size).toBe(3);
  expect(colours).toContain("var(--accent-data)"); // the 42 blue, or the coalition's colour when that accent is chosen
  expect(list.match(/<li class="zero"[^>]*><i class="sw"><\/i>/g)?.length).toBe(5); // the ones at nothing: an empty square
});

test("points per month by source come from the awards, TIGs apart, the months with none as zero", () => {
  const awards = [{ at: "2026-01-05T10:00:00Z", key: "evaluations", points: 250 }, { at: "2026-01-20T10:00:00Z", key: "exams", points: 2000 },
    { at: "2026-03-02T10:00:00Z", key: "evaluations", points: 500 }, { at: "2026-03-09T10:00:00Z", key: "other", points: -2100 }];
  const got = monthsBySource({ awards }, ["2026-01", "2026-02", "2026-03"]);
  expect(got).toEqual({ evaluations: [250, 0, 500], exams: [2000, 0, 0], tigs: [0, 0, -2100] });
  expect(monthsBySource({ recent: awards }, ["2026-01"])).toBeNull(); // a report saved before every award was kept
});

test("the Piscine coalition only for whoever had one: the chosen period decides, with All the page's own switch", async () => {
  const { coalitionMode } = await import("./coalition");
  expect(coalitionMode("piscine", false, "piscine")).toBe("student");
  expect(coalitionMode("piscine", true, "student")).toBe("piscine");
  expect(coalitionMode("student", true, "piscine")).toBe("student");
  expect(coalitionMode("all", true, "piscine")).toBe("piscine");
  expect(coalitionMode("all", true, "student")).toBe("student");
});

test("with 42 Madrid on, the Coalition page is yours alone: no Madrid standing; All points sits in Coalition points (owner, 2026-12-01)", () => {
  const pg = new Page(new Fmt("en"), { report: { coalition_points: { awards: [award(1), award(2)], total: 500, count: 2, monthly: [] }, given: [{ id: 3, project: "minishell" }], projects: [], profile: { coalition: { name: "Zefiria" } } },
    coalitions: [{ name: "Zefiria", score: 9, color: "#E39F0B", mine: true }], all_projects: [], derive: {} } as any, "coalition", {});
  const sections = coalition(pg, true);
  expect(sections.map((s) => s.id)).not.toContain("standing");
  const points = sections.find((s) => s.id === "coal-points")!.html;
  expect(points).toContain('data-panel="coal-recent"');
  expect(points).toContain(allPoints(pg));
});

test("without 42 Madrid (main) the standing and All points lead the page, as before 2026-12-01 (owner, 2026-12-03)", () => {
  const pg = new Page(new Fmt("en"), { report: { coalition_points: { awards: [award(1), award(2)], total: 500, count: 2, monthly: [] }, given: [{ id: 3, project: "minishell" }], projects: [], profile: { coalition: { name: "Zefiria" } } },
    coalitions: [{ name: "Zefiria", score: 9, color: "#E39F0B", mine: true }], all_projects: [], derive: {} } as any, "coalition", {});
  const sections = coalition(pg, false);
  expect(sections.map((s) => s.id).slice(0, 2)).toEqual(["standing", "coal-points"]);
  const standing = sections[0].html;
  expect(standing).toContain('class="standings');
  expect(standing).toContain("Zefiria");
  expect(standing).toContain(allPoints(pg));
  expect(sections[1].html).not.toContain('data-panel="coal-recent"');
});

test("the Student/Piscine switch shows even with no coalition points to draw (review, 2026-12-02)", () => {
  const pg = new Page(new Fmt("en"), { period: "all", default_period: "all", report: { piscine_coalition: { name: "Ignisaria" }, given: [], projects: [] }, all_projects: [], derive: {} } as any, "coalition", {});
  expect(coalition(pg).map((s) => s.html).join("")).toContain("coal=piscine");
});

test("the Student/Piscine switch shows with Student as the default period too: only a period you pick hides it (2026-12-10)", () => {
  const pg = (params: Record<string, string>) => new Page(new Fmt("en"), { period: "student", default_period: "student", report: { piscine_coalition: { name: "Ignisaria" }, given: [], projects: [] }, all_projects: [], derive: {} } as any, "coalition", params);
  expect(coalition(pg({})).map((s) => s.html).join("")).toContain("coal=piscine");
  expect(coalition(pg({ period: "student" })).map((s) => s.html).join("")).not.toContain("coal=piscine");
});

test("review: the Piscine coalition's switch points at its own section", () => {
  const pg = new Page(new Fmt("en"), { period: "all", default_period: "all", report: { piscine_coalition: { name: "Ignisaria" }, given: [], projects: [] }, all_projects: [], derive: {} } as any, "coalition", { coal: "piscine" });
  const html = coalition(pg)[0].html;
  expect(html).toContain('#piscine-coalition"');
  expect(html).not.toContain('#coal-points"');
});

test("a Location award that is not a 50h/80h bonus reads Logtime, never a raw key", () => {
  const html = allPoints(pageWith({ awards: [{ ...award(1), key: "logtime" }, { ...award(2), key: "logtime_50" }] }));
  expect(html).not.toContain("coal.why");
  expect(html).toContain("Logtime");
  expect(html).toContain("over 50h in 7 days");
});
