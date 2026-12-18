import { expect, test, vi } from "vitest";
import { accentOf, faviconSvg, hexHsl, hslHex, mixHex, parseHex, stripValue } from "./look";

const coals = [{ slug: "zefiria", name: "Zefiria", color: "#E39F0B" }, { slug: "marventis", name: "Marventis", color: "#1E88E5" }];

test("the accent: 42's blue unless a coalition of 42 Madrid, yours or a colour of your own is chosen and plain hex", () => {
  expect(accentOf(null, null, coals)).toEqual({ pick: "intra", color: "#00babc" });
  expect(accentOf("marventis", null, coals)).toEqual({ pick: "marventis", color: "#1E88E5" });
  expect(accentOf("tiamant", null, coals)).toEqual({ pick: "intra", color: "#00babc" }); // not in the bloc yet
  expect(accentOf("coalition", "#E39F0B", coals)).toEqual({ pick: "coalition", color: "#E39F0B" }); // chosen before 2026-11-29
  expect(accentOf("custom", null, coals, "#7a3cff")).toEqual({ pick: "custom", color: "#7a3cff" });
  expect(accentOf("custom", null, coals, "red;x:url(a)")).toEqual({ pick: "intra", color: "#00babc" });
});

test("page backgrounds are read once until reset", async () => {
  const { applyAccent, resetBackgrounds } = await import("../legacy/accent.js");
  resetBackgrounds();
  const spy = vi.spyOn(window, "getComputedStyle");
  applyAccent("#123456");
  applyAccent("#654321");
  expect(spy).toHaveBeenCalledTimes(2); // light and dark, the first time only
  resetBackgrounds();
  applyAccent("#123456");
  expect(spy).toHaveBeenCalledTimes(4);
  spy.mockRestore();
});

test("hsl and hex round-trip", () => {
  expect(hslHex(0, 100, 50)).toBe("#ff0000");
  expect(hslHex(240, 80, 60)).toBe("#4747eb");
  const { h, s, l } = hexHsl("#4747eb");
  expect(Math.abs(h - 240)).toBeLessThanOrEqual(1);
  expect(Math.abs(s - 80)).toBeLessThanOrEqual(1);
  expect(Math.abs(l - 60)).toBeLessThanOrEqual(1);
  expect(hexHsl("#808080")).toEqual({ h: 0, s: 0, l: 50 }); // a grey has no hue
});

test("parseHex takes #rgb or #rrggbb, with or without #, and nothing else", () => {
  expect(parseHex("7a5cff")).toBe("#7a5cff");
  expect(parseHex(" #ABC ")).toBe("#aabbcc");
  for (const bad of ["#12", "red", "#12345g", "", "#1234567"]) expect(parseHex(bad)).toBeNull();
});

test("stripValue clamps to the strip and rounds", () => {
  expect(stripValue(-50, 0, 200, 360)).toBe(0);
  expect(stripValue(250, 0, 200, 360)).toBe(360);
  expect(stripValue(100, 0, 200, 360)).toBe(180);
  expect(stripValue(110, 10, 200, 100)).toBe(50);
});

test("the favicon is painted like the band's logo: tile, seats and the lit seat", () => {
  const svg = `<svg><rect id="tile" width="32" height="32" rx="6" fill="#111417"/><g id="seats" fill="#0b5356"><rect/></g><rect id="lit" x="1" fill="#00babc"/></svg>`;
  const out = faviconSvg(svg, "#ffffff", "#9ce3e4", "#00babc");
  expect(out).toContain('id="tile" width="32" height="32" rx="6" fill="#ffffff"');
  expect(out).toContain('id="seats" fill="#9ce3e4"');
  expect(out).toContain('id="lit" x="1" fill="#00babc"');
  expect(mixHex("#00babc", "#ffffff", 0.38)).toBe("#9ee5e6"); // 38 % of the lit seat into the tile, as .brand-mark's seats
});
