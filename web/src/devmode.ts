// make dev-live only (owner, 2026-12-01): test modes chosen on the landing or in the dev strip, kept in this tab, faked in
// the browser like devsim.ts (main.ts installs it under import.meta.env.DEV: production builds hold none of it).
//   pool     real | half | sale | none: the weekly count's evaluation points pool, as the 42 Madrid page and the
//            timetable get it (also ?pool= on any address)
//   profile  full | simple | blocked: a saved profile shown as at a first sign-in (the simple profile from the saved
//            report, no request); "Read the whole history" fakes a short read and then shows the saved report, or does
//            nothing when blocked
//   quiet    Zero 42 requests: cookie dev_quiet=1, which the dev server reads (no background reads, no back after an hour)

export type PoolMode = "real" | "half" | "sale" | "none";
export type ProfileMode = "full" | "simple" | "blocked";
export type DevMode = { pool: PoolMode; profile: ProfileMode; quiet: boolean };

export const POOLS: PoolMode[] = ["real", "half", "sale", "none"];
export const PROFILES: ProfileMode[] = ["full", "simple", "blocked"];
const READ_S = 5; // the fake read of the whole history

export function getMode(): DevMode {
  const pool = sessionStorage.getItem("devmode:pool") as PoolMode, profile = sessionStorage.getItem("devmode:profile") as ProfileMode;
  return { pool: POOLS.includes(pool) ? pool : "real", profile: PROFILES.includes(profile) ? profile : "full", quiet: /(?:^|;\s*)dev_quiet=1(?:;|$)/.test(document.cookie) };
}

export function setMode(patch: Partial<DevMode>) {
  if (patch.pool !== undefined) { if (POOLS.includes(patch.pool) && patch.pool !== "real") sessionStorage.setItem("devmode:pool", patch.pool); else sessionStorage.removeItem("devmode:pool"); }
  if (patch.profile !== undefined) { if (PROFILES.includes(patch.profile) && patch.profile !== "full") sessionStorage.setItem("devmode:profile", patch.profile); else sessionStorage.removeItem("devmode:profile"); }
  if (patch.quiet !== undefined) document.cookie = patch.quiet ? "dev_quiet=1; path=/; SameSite=Strict" : "dev_quiet=; max-age=0; path=/";
}

const day = (d: string, add: number) => new Date(Date.parse(`${d}T12:00:00Z`) + add * 864e5).toISOString().slice(0, 10);

/** The count's pool as the mode asks: half full (filling), on sale, none, or the real one. */
export function fakePool(pool: any, mode: PoolMode, today: string): any {
  if (mode === "real") return pool;
  if (mode === "none") return null;
  const cap = pool?.capacity || { median: 800, low: 760, high: 860, cycles: 4 };
  const kept = { ...(pool || { week: [], weeks: [], sales: [] }) }; // the count's days, weeks and past sales stay
  for (const k of ["state", "sale", "net", "share", "since", "rate", "eta"]) delete kept[k];
  if (mode === "sale") {
    return { ...kept, capacity: cap, state: "sale", sale: { start: day(today, -1), end: day(today, 1), full: day(today, -3), refunded: Math.round(cap.median * 0.4),
      drain: { median: cap.median, low: cap.low, high: cap.high }, eta_end: { early: today, end: day(today, 1), late: day(today, 2) } } };
  }
  const have = cap.median / 2, pace = have / 30, at = (c: number) => day(today, Math.ceil((c - have) / pace));
  return { ...kept, capacity: cap, state: "filling", net: have, share: 0.5, since: day(today, -30), rate: pace, eta: { early: at(cap.low), full: at(cap.median), late: at(cap.high) } };
}

/** The weekly count as the pool mode asks; with no count at all (a fresh make dev), one that holds only the pool. */
export function fakeStats(stats: any, mode: PoolMode, today: string): any {
  if (mode === "real" || (!stats && mode === "none")) return stats;
  return { ...(stats || { generated_at: `${today}T03:00:00Z` }), pool: fakePool(stats?.pool ?? null, mode, today) };
}

// what production shows that make dev has not read (the hourly figures after a restart, or never under Zero 42
// requests): sample values, never in place of a real one; the strip says when they are on
const SAMPLE_STANDING = { size: 900, rank: 270, top: 30, below: 629 }, SAMPLE_NOW = { students: 900, level_median: 6.7, on_campus: 40 };

/** /api/me/view: your place by level in Madrid, a sample when the server has none. */
export function fillMadrid(view: any): any {
  const cursus = view?.all_cursus || view?.report?.extras?.cursus || [];
  // production shows a place only with a 42cursus level: none to sample without one
  return view && view.madrid == null && cursus.some((c: any) => c.name === "42cursus") ? { ...view, madrid: SAMPLE_STANDING } : view;
}

/** /api/me/now: 42 Madrid's hourly figures, each a sample when missing. */
export function fillNow(body: any): any {
  if (!body?.madrid || Object.keys(SAMPLE_NOW).every((k) => body.madrid[k] != null)) return body;
  const m = { ...body.madrid };
  for (const [k, v] of Object.entries(SAMPLE_NOW)) if (m[k] == null) m[k] = v;
  return { ...body, madrid: m };
}

/** The fetch hooks: the count's pool, and the status and refresh of a saved profile shown as simple. */
export function installDevMode() {
  const q = new URLSearchParams(location.search).get("pool") as PoolMode | null;
  if (q && POOLS.includes(q)) setMode({ pool: q });
  const mode = getMode();
  const real = window.fetch.bind(window);
  const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
  let readFrom = 0, read = false; // the fake read: when it began, whether it ended (this page load)

  window.fetch = async (input, init) => {
    const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url, location.href), path = url.pathname;
    const method = (init?.method || "GET").toUpperCase();
    if (path === "/api/campus-stats" && method === "GET" && mode.pool !== "real") {
      const r = await real(input, init), body = await r.json().catch(() => null);
      if (body) body.stats = fakeStats(body.stats, mode.pool, new Date().toISOString().slice(0, 10));
      return json(body, r.status);
    }
    if ((path === "/api/me/view" || path === "/api/me/now") && method === "GET") {
      const r = await real(input, init);
      if (!r.ok) return r;
      const body = await r.json(), filled = path === "/api/me/view" ? fillMadrid(body) : fillNow(body);
      // the strip says so while a sample stands in; real figures take the flag away
      if (filled !== body) sessionStorage.setItem(`devmode:sampled:${path}`, "1"); else sessionStorage.removeItem(`devmode:sampled:${path}`);
      return json(filled, r.status);
    }
    if (mode.profile === "full" || read) return real(input, init);
    if (path === "/api/me/status") {
      const r = await real(input, init), s = await r.json();
      if (!s.has_report) return json(s, r.status); // nothing saved: as it is
      const p = readFrom ? (Date.now() - readFrom) / 1000 / READ_S : 0;
      if (p >= 1) { read = true; return json(s, r.status); }
      return json({ ...s, has_report: false, frozen: false, state: readFrom ? "running" : "done", progress: readFrom ? Math.round(p * 1000) / 1000 : 1 }, r.status);
    }
    if (path === "/api/me/refresh" && method === "POST") {
      if (mode.profile === "blocked") { console.info("[devmode] whole history blocked"); return json({ state: "done", progress: 1, has_report: false, next_refresh_in: 0 }); }
      readFrom ||= Date.now();
      return json({ state: "queued", progress: 0, has_report: false, next_refresh_in: 0 }, 202);
    }
    return real(input, init);
  };
  console.info(`[devmode] pool ${mode.pool} · profile ${mode.profile}${mode.quiet ? " · zero 42 requests" : ""}`);
}
