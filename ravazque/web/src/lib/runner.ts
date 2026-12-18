// The maintenance notice's second game: a square runs along the ground and jumps the blocks coming at it, faster the
// further it gets, from the speed picked to start with. Pure (world units, seconds), so it is tested without a screen.
export type Block = { x: number; w: number; h: number };
export type Pace = "slow" | "normal" | "fast";
export type Run = { w: number; y: number; vy: number; buffer: number; blocks: Block[]; gap: number; base: number; speed: number; dist: number; score: number; over: boolean };

export const W = 600, H = 200, SIZE = 22, X = 40; // the world (W wide by default, narrower on a phone), the runner's side and its left edge
export const PACES: Record<Pace, number> = { slow: 240, normal: 300, fast: 380 };
export const TOP = 760;
const G = 2400, JUMP = 760, BUFFER = 0.12;

export const start = (pace: Pace = "normal", w = W): Run =>
  ({ w, y: 0, vy: 0, buffer: 0, blocks: [], gap: 360, base: PACES[pace], speed: PACES[pace], dist: 0, score: 0, over: false });

/** Jump from the ground; pressed in the air just before landing, it jumps on landing. */
export const jump = (r: Run): Run => (r.over ? r : r.y > 0 ? { ...r, buffer: BUFFER } : { ...r, vy: JUMP, buffer: 0 });

/** How much faster than its start the run goes now (1 = the start). */
export const pace = (r: Run) => r.speed / r.base;

/** dt seconds: the runner rises or falls, the blocks come closer, a new one when the gap is run, a touch ends it. */
export function step(r: Run, dt: number, rand = Math.random): Run {
  if (r.over) return r;
  let y = r.y + r.vy * dt, vy = r.vy - G * dt, buffer = Math.max(0, r.buffer - dt);
  if (y <= 0) {
    y = 0;
    vy = r.buffer > 0 ? JUMP : 0;
    if (r.buffer > 0) buffer = 0;
  }
  const dx = r.speed * dt, blocks = r.blocks.map((b) => ({ ...b, x: b.x - dx })).filter((b) => b.x + b.w > 0);
  let gap = r.gap - dx;
  if (gap <= 0) {
    blocks.push({ x: r.w, w: 14 + Math.floor(rand() * 3) * 10, h: 24 + rand() * 22 });
    gap = r.speed * (0.9 + rand() * 0.9); // at least 0.9 s apart at any speed: a jump lasts 0.63 s
  }
  const over = blocks.some((b) => b.x < X + SIZE - 3 && b.x + b.w > X + 3 && y < b.h - 2); // a few pixels of mercy
  const dist = r.dist + dx;
  return { ...r, y, vy, buffer, blocks, gap, dist, speed: Math.min(TOP, r.base + dist / 40), score: Math.floor(dist / 40), over };
}
