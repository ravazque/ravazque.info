// The look the reader picks: theme (system, light, dark) and accent (42's blue, one of 42 Madrid's four coalitions or a
// colour of their own; owner 2026-11-29). accent.js makes every token from it pass contrast, bars and slices included.
import { INTRA, applyAccent } from "../legacy/accent.js";
import { settings } from "../state";

export type Theme = "auto" | "light" | "dark";

export function applyTheme(v: string | null): Theme {
  const t: Theme = v === "light" || v === "dark" ? v : "auto";
  if (t === "auto") delete document.documentElement.dataset.theme;
  else document.documentElement.dataset.theme = t;
  return t;
}

export function setTheme(t: Theme) {
  settings.set("theme", t);
  applyTheme(t);
  recolorFavicon();
}

export type Coalition = { slug: string; name: string; color: string };
const HEX = /^#(?:[0-9a-f]{3}){1,2}$/i;

/** Which accent applies, and its colour: 42's blue unless a coalition of 42 Madrid ("coalition": yours, as chosen before
 * 2026-11-29) or a colour of your own is chosen and known; plain hex only, it reaches CSS. */
export function accentOf(choice: string | null, mine: string | null | undefined, coalitions: Coalition[] = [], custom: string | null = null) {
  const c = choice === "coalition" ? mine : choice === "custom" ? custom : coalitions.find((x) => x.slug === choice)?.color;
  return c && HEX.test(c) ? { pick: choice as string, color: c } : { pick: "intra", color: INTRA };
}

export function applyAccentChoice(choice: string | null, mine: string | null | undefined, coalitions: Coalition[] = [], custom: string | null = null): string {
  const { pick, color } = accentOf(choice, mine, coalitions, custom);
  applyAccent(color);
  recolorFavicon();
  return pick;
}

/** The custom colour's strips: hue 0–360, saturation and lightness 0–100, to lowercase #rrggbb and back. */
export function hslHex(h: number, s: number, l: number): string {
  const S = s / 100, L = l / 100, k = (n: number) => (n + h / 30) % 12, a = S * Math.min(L, 1 - L);
  const f = (n: number) => Math.round(255 * (L - a * Math.max(-1, Math.min(k(n) - 3, 9 - k(n), 1))));
  return "#" + [0, 8, 4].map((n) => f(n).toString(16).padStart(2, "0")).join("");
}

export function hexHsl(hex: string): { h: number; s: number; l: number } {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
  const hi = Math.max(r, g, b), lo = Math.min(r, g, b), d = hi - lo, l = (hi + lo) / 2;
  const s = d === 0 ? 0 : d / (1 - Math.abs(2 * l - 1));
  const h = d === 0 ? 0 : hi === r ? ((g - b) / d + 6) % 6 : hi === g ? (b - r) / d + 2 : (r - g) / d + 4;
  return { h: Math.round(h * 60), s: Math.round(s * 100), l: Math.round(l * 100) };
}

/** A typed colour: #rgb or #rrggbb, with or without #; anything else is null. */
export function parseHex(text: string): string | null {
  const m = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(text.trim());
  if (!m) return null;
  const h = m[1].length === 3 ? [...m[1]].map((c) => c + c).join("") : m[1];
  return "#" + h.toLowerCase();
}

/** Where a pointer at x falls on a strip (left edge, width), as 0..max. */
export const stripValue = (x: number, left: number, width: number, max: number) => Math.round(Math.max(0, Math.min(1, (x - left) / width)) * max);

/** A colour being dragged: one recolouring per frame, no favicon, nothing stored (commitAccent on release). */
let pending: string | null = null;
export function previewAccent(color: string) {
  if (pending === null) requestAnimationFrame(() => { if (pending !== null && HEX.test(pending)) applyAccent(pending); pending = null; });
  pending = color;
}

/** The colour let go of: the page and the favicon take it (the caller stores the choice). */
export function commitAccent(color: string) {
  pending = null;
  if (!HEX.test(color)) return;
  applyAccent(color);
  recolorFavicon();
}

/** a·w + b·(1 − w), plain hex: the band logo's seats are 38 % of the lit seat into the tile. */
export function mixHex(a: string, b: string, w: number): string {
  const p = (h: string) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16));
  const [x, y] = [p(a), p(b)];
  return "#" + x.map((v, i) => Math.round(v * w + y[i] * (1 - w)).toString(16).padStart(2, "0")).join("");
}

/** The favicon's tile, seats and lit seat in the given colours (ids in public/favicon.svg). */
export function faviconSvg(svg: string, tile: string, seats: string, lit: string): string {
  const paint = (s: string, id: string, c: string) => s.replace(new RegExp(`(id="${id}"[^>]*fill=")#[0-9a-f]+`, "i"), `$1${c}`);
  return paint(paint(paint(svg, "tile", tile), "seats", seats), "lit", lit);
}

// The favicon follows the band's logo (owner, 2026-12-01): the accent tokens of the theme shown, again when the theme or,
// under "auto", the system's scheme changes
let favicon: Promise<string> | null = null, watching = false;
function recolorFavicon() {
  if (!watching && typeof matchMedia === "function") { watching = true; matchMedia("(prefers-color-scheme: dark)").addEventListener("change", recolorFavicon); }
  const cs = getComputedStyle(document.documentElement), tok = (k: string) => cs.getPropertyValue(k).trim();
  const tile = tok("--band-pick") || tok("--on-accent"), lit = tok("--band-pick-ink") || tok("--accent");
  if (!HEX6.test(tile) || !HEX6.test(lit)) return;
  (favicon ||= fetch("/favicon.svg").then((r) => r.text())).then((svg) => {
    const url = "data:image/svg+xml," + encodeURIComponent(faviconSvg(svg, tile, mixHex(lit, tile, 0.38), lit));
    document.querySelectorAll<HTMLLinkElement>('link[rel="icon"][type="image/svg+xml"]').forEach((l) => { l.href = url; });
  }).catch(() => { favicon = null; }); // asked again next time
}
const HEX6 = /^#[0-9a-f]{6}$/i;
