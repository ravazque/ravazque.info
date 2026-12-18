// The maintenance notice's third game: a minesweeper. The mines go down on the first open, away from it and its
// neighbours, so the first move always opens an area. Pure, so it is tested without a screen.
export type Level = "easy" | "medium" | "hard";
export const LEVELS: Record<Level, { w: number; h: number; mines: number }> = {
  easy: { w: 9, h: 9, mines: 10 }, medium: { w: 12, h: 12, mines: 24 }, hard: { w: 16, h: 16, mines: 44 },
};
export type Board = { level: Level; w: number; h: number; mines: Set<number>; count: number[]; open: boolean[]; flags: Set<number>; over: boolean; won: boolean; started: boolean };

export function create(level: Level): Board {
  const { w, h } = LEVELS[level];
  return { level, w, h, mines: new Set(), count: Array(w * h).fill(0), open: Array(w * h).fill(false), flags: new Set(), over: false, won: false, started: false };
}

export function around(b: { w: number; h: number }, i: number): number[] {
  const x = i % b.w, y = Math.floor(i / b.w), out: number[] = [];
  for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) {
    const nx = x + dx, ny = y + dy;
    if ((dx || dy) && nx >= 0 && ny >= 0 && nx < b.w && ny < b.h) out.push(ny * b.w + nx);
  }
  return out;
}

function lay(b: Board, first: number, rand: () => number): Board {
  const keep = new Set([first, ...around(b, first)]);
  const free = [...Array(b.w * b.h).keys()].filter((i) => !keep.has(i));
  const mines = new Set<number>();
  for (let n = Math.min(LEVELS[b.level].mines, free.length); n > 0; n--) mines.add(free.splice(Math.floor(rand() * free.length), 1)[0]);
  const count = b.count.map((_, i) => around(b, i).filter((j) => mines.has(j)).length);
  return { ...b, mines, count, started: true };
}

/** Open a cell: a mine ends it, a zero opens its neighbours, every safe cell open wins. */
export function reveal(b: Board, i: number, rand = Math.random): Board {
  if (b.over || b.open[i] || b.flags.has(i)) return b;
  const s = b.started ? b : lay(b, i, rand);
  if (s.mines.has(i)) return { ...s, open: s.open.map((o, j) => o || s.mines.has(j)), over: true, won: false };
  const open = [...s.open], todo = [i];
  while (todo.length) {
    const c = todo.pop()!;
    if (open[c] || s.flags.has(c)) continue;
    open[c] = true;
    if (s.count[c] === 0) todo.push(...around(s, c));
  }
  const won = open.filter(Boolean).length === s.w * s.h - s.mines.size;
  return { ...s, open, over: won, won };
}

/** Flag or unflag a closed cell. */
export const flag = (b: Board, i: number): Board => {
  if (b.over || b.open[i]) return b;
  const flags = new Set(b.flags);
  if (!flags.delete(i)) flags.add(i);
  return { ...b, flags };
};
