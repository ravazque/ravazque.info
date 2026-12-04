import { expect, test } from "vitest";
import { donut, ringFunnel, spoken } from "./campusviz";

// a whole ring must draw: an arc whose end rounds back onto its start draws nothing (the Piscine's track, a 100% donut)
test("a whole ring is drawn as two half arcs, never one that ends where it starts", () => {
  const whole = (svg: string, cls: string) => svg.match(new RegExp(`class="${cls}" d="([^"]+)"`))![1];
  for (const d of [whole(ringFunnel([{ label: "", reached: 0.55, lost: 0, tip: "" }], "55%", "x"), "rf-track"),
    whole(donut([{ cls: "pass", value: 10, label: "" }], "100%", "p", "", ""), "dn-pass")]) {
    expect(d.match(/A/g)?.length).toBe(2);
  }
});

test("a donut's aria-label reads its tip without the rules and heading marks", () => {
  expect(spoken("B\nSigned up: 3\n---\n# Failed attempts: 2\nNorme: 2")).toBe("B. Signed up: 3. Failed attempts: 2. Norme: 2");
});

test("a donut's slices have no track behind them, so the page shows between two greys", () => {
  const svg = donut([{ cls: "open", value: 1, label: "" }, { cls: "none", value: 1, label: "" }], "0%", "p", "", "");
  expect(svg).not.toContain("dn-track");
  expect([...svg.matchAll(/<path class="dn-([a-z]+)"/g)].map((m) => m[1])).toEqual(["open", "none"]);
});
