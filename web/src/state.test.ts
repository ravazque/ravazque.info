import { beforeEach, expect, test, vi } from "vitest";
import { api, hasPin, loadPins, moveWidget, pins, relabelStars, setWidget, togglePin } from "./state";

beforeEach(() => { localStorage.clear(); pins.login = ""; });

/** A profile that has been through the first load: the tests below look at what they add themselves. */
const fresh = (login: string) => { localStorage.setItem(`widgets:${login}:seeded`, "6"); loadPins(login); };

test("stars and widgets are kept per login, in the order they were added, and a second toggle takes one away", () => {
  fresh("peer01");
  togglePin("stars", { page: "campus", id: "seats", label: "Where you sat" });
  togglePin("stars", { page: "people", id: "who", label: "Who evaluated you" });
  togglePin("widgets", { page: "projects", id: "exams", label: "" });
  togglePin("stars", { page: "campus", id: "seats", label: "Where you sat" });
  expect(pins.stars.map((p) => p.id)).toEqual(["who"]);
  expect(hasPin("widgets", "projects", "exams")).toBe(true);
  pins.login = "";
  fresh("peer02");
  expect(pins.stars).toEqual([]);
  loadPins("peer01");
  expect(pins.stars.map((p) => p.id)).toEqual(["who"]);
  expect(pins.widgets.map((p) => p.id)).toEqual(["exams"]);
});

test("a broken saved list reads as empty, and titles follow the language once the page shows", () => {
  localStorage.setItem("stars:peer03", "{not json");
  loadPins("peer03");
  expect(pins.stars).toEqual([]);
  togglePin("stars", { page: "people", id: "who", label: "Who evaluated you" });
  relabelStars("people", new Map([["who", "Quién te evaluó"]]));
  expect(pins.stars[0].label).toBe("Quién te evaluó");
  expect(JSON.parse(localStorage.getItem("stars:peer03")!)[0].label).toBe("Quién te evaluó");
});

test("widgets move to any place, keep their size and column, and read back as saved", () => {
  fresh("peer04");
  for (const id of ["a", "b", "c", "d"]) togglePin("widgets", { page: "people", id, label: "" });
  moveWidget(0, 3); // a before d
  expect(pins.widgets.map((p) => p.id)).toEqual(["b", "c", "a", "d"]);
  moveWidget(3, 0); // d first
  expect(pins.widgets.map((p) => p.id)).toEqual(["d", "b", "c", "a"]);
  moveWidget(1, 4); // b last
  expect(pins.widgets.map((p) => p.id)).toEqual(["d", "c", "a", "b"]);
  setWidget("people", "c", { wide: true });
  setWidget("people", "a", { side: "right" });
  setWidget("people", "a", { side: null });
  setWidget("people", "b", { side: "left" });
  pins.login = "";
  loadPins("peer04");
  expect(pins.widgets).toEqual([
    { page: "people", id: "d", label: "" }, { page: "people", id: "c", label: "", wide: true },
    { page: "people", id: "a", label: "" }, { page: "people", id: "b", label: "", side: "left" }]);
});

test("the next refresh falls on the next quarter of the hour", async () => {
  const { untilQuarter } = await import("./state");
  expect(untilQuarter(new Date(2026, 10, 1, 12, 14, 30))).toBe(30_000);
  expect(untilQuarter(new Date(2026, 10, 1, 12, 15, 0))).toBe(15 * 60_000);
  expect(untilQuarter(new Date(2026, 10, 1, 12, 59, 59, 500))).toBe(500);
});

test("Activity starts taken away; a profile that showed it (open or folded) keeps it once as its last widget", () => {
  loadPins("peer07");
  expect(hasPin("widgets", "home", "activity")).toBe(false);
  localStorage.setItem("activity:peer09", "min");
  loadPins("peer09");
  expect(pins.widgets.at(-1)).toMatchObject({ page: "home", id: "activity" });
  togglePin("widgets", { page: "home", id: "activity", label: "" }); // taken away like any widget: it stays away
  pins.login = "";
  loadPins("peer09");
  expect(hasPin("widgets", "home", "activity")).toBe(false);
  localStorage.setItem("activity:peer10", "off");
  loadPins("peer10");
  expect(hasPin("widgets", "home", "activity")).toBe(false);
});

test("main: a new profile starts with the first widgets, given once, and no stars (owner, 2026-12-03)", () => {
  loadPins("peer20");
  expect(pins.widgets.map((p) => `${p.page}:${p.id}`)).toEqual(["projects:pace", "evaluations:community", "campus:rhythm", "coalition:bonus",
    "evaluations:log", "evaluations:cancelled", "evaluations:feedback", "campus:where"]);
  expect(pins.stars).toEqual([]);
  expect(localStorage.getItem("widgets:peer20:seeded")).toBe("6");
});

test("a profile seeded before keeps its lists as they are", () => {
  localStorage.setItem("widgets:peer21", JSON.stringify([{ page: "evaluations", id: "log", label: "" }]));
  localStorage.setItem("widgets:peer21:seeded", "6");
  localStorage.setItem("stars:peer21", JSON.stringify([{ page: "people", id: "crossed", label: "x" }]));
  loadPins("peer21");
  expect(pins.widgets.map((p) => `${p.page}:${p.id}`)).toEqual(["evaluations:log"]);
  expect(pins.stars.map((p) => `${p.page}:${p.id}`)).toEqual(["people:crossed"]);
});

test("a GET that fails on the network (ERR_NETWORK_CHANGED, a dev restart or wifi to mobile data) is asked again; a POST never", async () => {
  vi.useFakeTimers();
  let calls = 0;
  vi.stubGlobal("fetch", async () => { if (++calls === 1) throw new TypeError("Failed to fetch"); return new Response('{"ok":true}'); });
  const got = api("/api/me/view");
  await vi.runAllTimersAsync();
  expect(await got).toEqual({ ok: true });
  expect(calls).toBe(2);
  calls = 0;
  const posted = api("/api/me/refresh", { method: "POST" }).catch((e) => e);
  await vi.runAllTimersAsync();
  expect(await posted).toBeInstanceOf(TypeError);
  expect(calls).toBe(1);
  vi.unstubAllGlobals();
  vi.useRealTimers();
});
