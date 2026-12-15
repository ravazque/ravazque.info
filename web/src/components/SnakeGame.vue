<script setup lang="ts">
// A snake to pass the time on the maintenance notice: arrows or WASD, or a swipe; Space or a tap on the board pauses, the
// one button on it starts and resumes; the speed is picked before a game. Colours from ui.json (read off the page), the
// best score kept for this visit only.
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from "vue";
import { fmt } from "../state";
import { type Dir, start, step, turn } from "../lib/snake";

const f = computed(() => fmt.value);
const PACES = { slow: 170, normal: 130, fast: 95 } as const; // ms a step at the start, quicker with each bite
type Pace = keyof typeof PACES;
const pace = ref<Pace>("normal");
const canvas = ref<HTMLCanvasElement | null>(null);
const game = shallowRef(start());
const running = ref(false), best = ref(0);
const fresh = computed(() => !game.value.score && game.value.body.length === 3 && !game.value.over);
let timer = 0;

function draw() {
  const c = canvas.value, s = game.value;
  if (!c) return;
  const ctx = c.getContext("2d")!, css = getComputedStyle(c), cell = c.width / s.size;
  const v = (n: string) => css.getPropertyValue(n).trim();
  ctx.fillStyle = v("--seat-empty"); ctx.fillRect(0, 0, c.width, c.height);
  ctx.fillStyle = v("--critical"); ctx.fillRect(s.food[0] * cell + cell * 0.2, s.food[1] * cell + cell * 0.2, cell * 0.6, cell * 0.6);
  s.body.forEach(([x, y], i) => { ctx.fillStyle = i ? v("--accent-data") : v("--ink"); ctx.fillRect(x * cell + 1, y * cell + 1, cell - 2, cell - 2); });
}
function tick() {
  game.value = step(game.value);
  best.value = Math.max(best.value, game.value.score);
  draw();
  if (game.value.over) stop();
  else schedule();
}
const schedule = () => { clearTimeout(timer); timer = window.setTimeout(tick, Math.max(55, PACES[pace.value] - game.value.score * 3)); };
function play() {
  if (game.value.over) game.value = start();
  running.value = true;
  schedule();
  canvas.value?.focus();
}
function stop() { running.value = false; clearTimeout(timer); }
function pick(p: Pace) { pace.value = p; if (!running.value && !fresh.value) { game.value = start(); draw(); } } // a new speed, a new game
function go(d: Dir) { game.value = turn(game.value, d); if (!running.value) play(); }
const KEYS: Record<string, Dir> = { ArrowUp: "up", ArrowDown: "down", ArrowLeft: "left", ArrowRight: "right", w: "up", s: "down", a: "left", d: "right" };
function key(e: KeyboardEvent) {
  if (e.key === " ") { e.preventDefault(); return running.value ? stop() : play(); }
  const d = KEYS[e.key];
  if (d) { e.preventDefault(); go(d); }
}
let touch: [number, number] | null = null;
function down(e: PointerEvent) { touch = [e.clientX, e.clientY]; }
function up(e: PointerEvent) {
  if (!touch) return;
  const dx = e.clientX - touch[0], dy = e.clientY - touch[1];
  touch = null;
  if (Math.max(Math.abs(dx), Math.abs(dy)) < 24) return running.value ? stop() : play();
  go(Math.abs(dx) > Math.abs(dy) ? (dx > 0 ? "right" : "left") : dy > 0 ? "down" : "up");
}
const hidden = () => document.hidden && stop();
onMounted(() => { draw(); document.addEventListener("visibilitychange", hidden); });
onBeforeUnmount(() => { clearTimeout(timer); document.removeEventListener("visibilitychange", hidden); }); // games swap: no listener left behind
</script>

<template>
  <div class="game">
    <div class="game-bar">
      <div class="game-opts" role="group" :aria-label="f.t('maint.speed')">
        <span>{{ f.t("maint.speed") }}</span>
        <button v-for="(_, p) in PACES" :key="p" type="button" :aria-pressed="pace === p" :disabled="running" @click="pick(p)">{{ f.t(`maint.pace.${p}`) }}</button>
      </div>
      <p class="game-score" aria-live="off"><b>{{ game.score }}</b><span>{{ f.t("maint.best", { n: best }) }}</span></p>
    </div>
    <div class="game-board square">
      <canvas ref="canvas" width="720" height="720" tabindex="0" role="img" :aria-label="f.t('maint.score', { n: game.score, best })"
        @keydown="key" @pointerdown="down" @pointerup="up"></canvas>
      <div v-if="!running" class="game-start">
        <p v-if="game.over" class="game-over" role="status">{{ f.t("maint.over", { n: game.score }) }}</p>
        <button class="game-go" type="button" @click="play">{{ game.over ? f.t("maint.again") : fresh ? f.t("maint.play") : f.t("maint.resume") }}</button>
      </div>
    </div>
    <p class="game-how">{{ f.t("maint.how") }}</p>
  </div>
</template>
