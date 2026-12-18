import { expect, test } from "vitest";
import { floatAt } from "./behave";

const overlaps = (r: DOMRect, p: { left: number; top: number }, w: number, h: number) =>
  p.left < r.right && p.left + w > r.left && p.top < r.bottom && p.top + h > r.top;

test("a floating panel never covers what it is about: below, above, else beside it (owner, 2026-12-14: gnl's panel flickered)", () => {
  const node = new DOMRect(600, 400, 40, 40); // the middle of a 1440×900 window, a 380×560 panel
  const p = floatAt(node, 380, 560, 1440, 900);
  expect(overlaps(node, p, 380, 560)).toBe(false);
  expect(p.top).toBeGreaterThanOrEqual(8);
  expect(p.top + 560).toBeLessThanOrEqual(892);
  const right = floatAt(new DOMRect(1300, 400, 40, 40), 380, 560, 1440, 900); // no room on the right: on the left
  expect(right.left + 380).toBeLessThanOrEqual(1300);
  expect(floatAt(new DOMRect(600, 100, 40, 40), 380, 300, 1440, 900).top).toBe(146); // room below: below, as before
});
