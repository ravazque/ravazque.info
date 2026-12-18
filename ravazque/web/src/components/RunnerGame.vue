<script setup lang="ts">
// The runner on the maintenance notice: Space, ↑, W or a tap jumps (and starts); it speeds up as it goes, from the speed
// picked; it stops when the tab is hidden. Colours from ui.json (read off the page), the best score for this visit only.
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from "vue";
import { fmt } from "../state";
import { H, PACES, SIZE, X, jump, pace as paceOf, start, step, type Pace } from "../lib/runner";

const f = computed(() => fmt.value);
const canvas = ref<HTMLCanvasElement | null>(null);
const pace = ref<Pace>("normal");
// a phone gets a narrower world (2:1) rather than a squashed one: the same blocks come in sooner
const width = matchMedia("(max-width: 599.98px)").matches ? 400 : 600;
const run = shallowRef(start("normal", width));
const running = ref(false), best = ref(0);
const now = computed(() => paceOf(run.value).toFixed(1));
let frame = 0, last = 0;

function draw() {
  const c = canvas.value, r = run.value;
  if (!c) return;
  const ctx = c.getContext("2d")!, css = getComputedStyle(c), k = c.width / r.w, ground = H - 14;
  const v = (n: string) => css.getPropertyValue(n).trim();
  ctx.fillStyle = v("--seat-empty"); ctx.fillRect(0, 0, c.width, c.height);
  ctx.fillStyle = v("--ink"); ctx.fillRect(0, ground * k, c.width, 2 * k);
  ctx.fillStyle = v("--text-2");
  for (const b of r.blocks) ctx.fillRect(b.x * k, (ground - b.h) * k, b.w * k, b.h * k);
  ctx.fillStyle = r.over ? v("--critical") : v("--accent-data");
  ctx.fillRect(X * k, (ground - SIZE - r.y) * k, SIZE * k, SIZE * k);
}
function tick(t: number) {
  const dt = Math.min(0.05, (t - last) / 1000); // a slow frame never jumps the runner through a block
  last = t;
  run.value = step(run.value, dt);
  best.value = Math.max(best.value, run.value.score);
  draw();
  if (run.value.over) stop();
  else frame = requestAnimationFrame(tick);
}
function play() {
  if (run.value.over) run.value = start(pace.value, width);
  running.value = true;
  cancelAnimationFrame(frame);
  last = performance.now();
  frame = requestAnimationFrame(tick);
  canvas.value?.focus();
}
function stop() { running.value = false; cancelAnimationFrame(frame); }
function pick(p: Pace) { pace.value = p; if (!running.value) { run.value = start(p, width); draw(); } }
function hop() { if (!running.value) play(); run.value = jump(run.value); }
function key(e: KeyboardEvent) {
  if ([" ", "ArrowUp", "w"].includes(e.key)) { e.preventDefault(); if (!e.repeat) hop(); }
}
const hidden = () => document.hidden && stop();
onMounted(() => { draw(); document.addEventListener("visibilitychange", hidden); });
onBeforeUnmount(() => { cancelAnimationFrame(frame); document.removeEventListener("visibilitychange", hidden); });
</script>

<template>
  <div class="game">
    <div class="game-bar">
      <div class="game-opts" role="group" :aria-label="f.t('maint.start_speed')">
        <span>{{ f.t("maint.start_speed") }}</span>
        <button v-for="(_, p) in PACES" :key="p" type="button" :aria-pressed="pace === p" :disabled="running" @click="pick(p)">{{ f.t(`maint.pace.${p}`) }}</button>
      </div>
      <p class="game-score"><b>{{ run.score }}</b><span>×{{ now }} · {{ f.t("maint.best", { n: best }) }}</span></p>
    </div>
    <div class="game-board wide">
      <canvas ref="canvas" :width="width * 2" height="400" :style="{ aspectRatio: width / H }" tabindex="0" role="img" :aria-label="f.t('maint.score', { n: run.score, best })"
        @keydown="key" @pointerdown.prevent="hop"></canvas>
      <div v-if="!running" class="game-start">
        <p v-if="run.over" class="game-over" role="status">{{ f.t("maint.over", { n: run.score }) }}</p>
        <button class="game-go" type="button" @click="hop">{{ run.over ? f.t("maint.again") : run.dist ? f.t("maint.resume") : f.t("maint.play") }}</button>
      </div>
    </div>
    <p class="game-how">{{ f.t("maint.runner_how") }}</p>
  </div>
</template>
