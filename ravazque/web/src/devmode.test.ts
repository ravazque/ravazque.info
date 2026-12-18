import { beforeEach, expect, test } from "vitest";
import { fakePool, fillMadrid, fillNow, getMode, setMode } from "./devmode";

beforeEach(() => { sessionStorage.clear(); document.cookie = "dev_quiet=; max-age=0; path=/"; });

const counted = { state: "filling", capacity: { median: 800, low: 760, high: 860, cycles: 4 }, net: 120, week: [{ day: "2026-11-24" }], weeks: [], sales: [] };

test("half fills the pool to half its capacity, with a pace and an estimate after today", () => {
  const p = fakePool(counted, "half", "2026-12-01");
  expect(p).toMatchObject({ state: "filling", net: 400, share: 0.5, since: "2026-11-01" });
  expect(p.eta.full > "2026-12-01").toBe(true);
  expect(p.eta.early <= p.eta.full && p.eta.full <= p.eta.late).toBe(true);
  expect(p.week).toEqual(counted.week); // the count's own days stay
  expect(p.sale).toBeUndefined();
});

test("half without a pool in the count uses 760/800/860", () => {
  const p = fakePool(null, "half", "2026-12-01");
  expect(p.capacity).toEqual({ median: 800, low: 760, high: 860, cycles: 4 });
  expect(p.net).toBe(400);
  expect(p.week).toEqual([]);
});

test("sale: started yesterday, ends tomorrow, drains what the capacity holds", () => {
  const p = fakePool(counted, "sale", "2026-12-01");
  expect(p.state).toBe("sale");
  expect(p.sale).toMatchObject({ start: "2026-11-30", end: "2026-12-02", drain: { median: 800, low: 760, high: 860 } });
  expect(p.sale.eta_end.end).toBe("2026-12-02");
  expect(p.net).toBeUndefined();
});

test("none takes the pool away and real leaves it as it is", () => {
  expect(fakePool(counted, "none", "2026-12-01")).toBeNull();
  expect(fakePool(counted, "real", "2026-12-01")).toBe(counted);
});

test("the modes stay in this tab; zero requests is a cookie the server reads", () => {
  expect(getMode()).toEqual({ pool: "real", profile: "full", quiet: false });
  setMode({ pool: "half", profile: "blocked", quiet: true });
  expect(getMode()).toEqual({ pool: "half", profile: "blocked", quiet: true });
  expect(document.cookie).toContain("dev_quiet=1");
  setMode({ quiet: false, pool: "nonsense" as any });
  expect(getMode()).toEqual({ pool: "real", profile: "blocked", quiet: false });
});

test("with no count at all (a fresh make dev), half and sale still bring a pool the pages draw", async () => {
  const { fakeStats } = await import("./devmode");
  const { summaryPage } = await import("./views/madrid");
  const { Page } = await import("./views/page");
  const { Fmt } = await import("./fmt");
  const { lightView } = await import("./views/now");
  expect(fakeStats(null, "real", "2026-12-01")).toBeNull();
  expect(fakeStats(null, "none", "2026-12-01")).toBeNull();
  const S = fakeStats(null, "half", "2026-12-01");
  expect(S.pool.net).toBe(400);
  const html = summaryPage(new Page(new Fmt("en"), lightView(null), "madrid", {}), S).map((s: any) => s.html).join("");
  expect(html).toContain('id="pool"');
  expect(fakeStats({ generated_at: "x", week: {}, pool: counted }, "sale", "2026-12-01").week).toEqual({}); // the rest of a count stays
});

test("make dev fills only the Madrid figures it has not read, with samples, as production would show them", () => {
  expect(fillMadrid({ madrid: null, report: { extras: { cursus: [{ name: "42cursus" }] } } }).madrid).toEqual({ size: 900, rank: 270, top: 30, below: 629 });
  const real = { size: 12, rank: 3, top: 25, below: 9 };
  expect(fillMadrid({ madrid: real }).madrid).toBe(real);
  expect(fillNow({ now: {}, madrid: { students: null, level_median: null, on_campus: 41 } }).madrid).toEqual({ students: 900, level_median: 6.7, on_campus: 41 });
  expect(fillNow(null)).toBeNull();
});

test("review: no sample where production would show nothing (no 42cursus level)", () => {
  const pisciner = { madrid: null, report: { extras: { cursus: [{ name: "C Piscine" }] } } };
  expect(fillMadrid(pisciner)).toBe(pisciner);
});

test("review: hourly figures all there come back as they are (the strip's sample flag goes)", () => {
  const real = { now: {}, madrid: { students: 900, level_median: 6.7, on_campus: 41 } };
  expect(fillNow(real)).toBe(real);
});
