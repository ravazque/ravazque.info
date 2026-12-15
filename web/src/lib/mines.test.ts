import { expect, test } from "vitest";
import { LEVELS, create, flag, reveal } from "./mines";


test("the first open is never a mine nor next to one, and the board holds the level's mines", () => {
  for (let k = 0; k < 20; k++) {
    let b = create("easy");
    b = reveal(b, 40, Math.random);
    expect(b.mines.size).toBe(LEVELS.easy.mines);
    expect(b.over).toBe(false);
    expect(b.open[40]).toBe(true);
    expect(b.count[40]).toBe(0); // its neighbours are clear too, so it floods
  }
});

test("opening a zero floods to the numbers around it; a mine ends the game; flags block opening and count down", () => {
  let b = reveal(create("easy"), 0);
  while (b.over) b = reveal(create("easy"), 0); // a first open that wins at once leaves nothing to test
  expect(b.open.filter(Boolean).length).toBeGreaterThan(1);
  const mine = [...b.mines][0];
  const flagged = flag(b, mine);
  expect(flagged.flags.has(mine)).toBe(true);
  expect(reveal(flagged, mine)).toBe(flagged); // a flagged cell doesn't open
  expect(flag(flagged, mine).flags.has(mine)).toBe(false);
  const lost = reveal(b, mine);
  expect(lost.over).toBe(true);
  expect(lost.won).toBe(false);
  expect(reveal(lost, 1)).toBe(lost);
});

test("opening every safe cell wins", () => {
  let b = reveal(create("easy"), 40, Math.random);
  for (let i = 0; i < b.w * b.h; i++) if (!b.mines.has(i)) b = reveal(b, i);
  expect(b.won).toBe(true);
  expect(b.over).toBe(true);
});
