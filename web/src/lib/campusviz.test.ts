import { expect, test } from "vitest";
import { donut, ringFunnel } from "./campusviz";

// a whole ring must draw: an arc whose end rounds back onto its start draws nothing (the Piscine's track, a 100% donut)
test("a whole ring is drawn as two half arcs, never one that ends where it starts", () => {
  const whole = (svg: string, cls: string) => svg.match(new RegExp(`class="${cls}" d="([^"]+)"`))![1];
  for (const d of [whole(ringFunnel([{ label: "", reached: 0.55, lost: 0, tip: "" }], "55%", "x"), "rf-track"),
    whole(donut([{ cls: "pass", value: 10, label: "" }], "100%", "p", "", ""), "dn-track")]) {
    expect(d.match(/A/g)?.length).toBe(2);
  }
});
