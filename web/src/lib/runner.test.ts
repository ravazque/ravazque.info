import { expect, test } from "vitest";
import { TOP, W, jump, pace, start, step } from "./runner";

test("the runner jumps, comes back to the ground and only jumps from it", () => {
  let r = jump(start());
  expect(r.vy).toBeGreaterThan(0);
  r = step(r, 0.1, () => 0.99);
  expect(r.y).toBeGreaterThan(0);
  expect(jump(r).vy).toBe(r.vy); // in the air: no second jump
  for (let i = 0; i < 20; i++) r = step(r, 0.05, () => 0.99);
  expect(r.y).toBe(0);
});

test("a block reaching the runner on the ground ends the run; jumping clears it; the score grows with the distance", () => {
  const block = { ...start(), blocks: [{ x: 60, w: 20, h: 30 }], gap: 1e9 };
  expect(step(block, 0.05).over).toBe(true);
  let r = jump({ ...block, blocks: [{ x: 120, w: 20, h: 30 }] });
  for (let i = 0; i < 40 && !r.over; i++) r = step(r, 0.02);
  expect(r.over).toBe(false);
  expect(r.score).toBeGreaterThan(0);
});

test("new blocks come in from the right edge", () => {
  const r = step({ ...start(), gap: 1 }, 0.02, () => 0.5);
  expect(r.blocks.length).toBe(1);
  expect(r.blocks[0].x).toBeLessThanOrEqual(W);
});

test("the start speed is picked and the run speeds up from it, never past the top", () => {
  const slow = start("slow"), fast = start("fast");
  expect(fast.speed).toBeGreaterThan(slow.speed);
  let r = { ...slow, gap: 1e12 };
  for (let i = 0; i < 4000; i++) r = step(r, 0.05);
  expect(pace(r)).toBeGreaterThan(1);
  expect(r.speed).toBe(TOP);
});

test("a jump pressed just before landing jumps on landing", () => {
  let r = jump({ ...start(), gap: 1e12 });
  while (r.vy > -600) r = step(r, 0.01);
  while (r.y > 15) r = step(r, 0.01);
  r = jump(r);
  expect(r.buffer).toBeGreaterThan(0);
  for (let i = 0; i < 10 && r.vy < 0; i++) r = step(r, 0.01);
  expect(r.vy).toBeGreaterThan(0);
});
