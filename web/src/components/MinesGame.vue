<script setup lang="ts">
// A minesweeper on the maintenance notice: a click or tap opens, a right click, a long press or the flag switch flags;
// the arrows move between cells, Enter or Space opens, F flags. The level is picked before a game; the clock starts at the
// first open.
import { computed, onBeforeUnmount, ref, shallowRef } from "vue";
import { fmt } from "../state";
import { LEVELS, create, flag, reveal, type Level } from "../lib/mines";

const f = computed(() => fmt.value);
const level = ref<Level>("easy");
const board = shallowRef(create("easy"));
const flagging = ref(false), focus = ref(0), seconds = ref(0);
const left = computed(() => board.value.mines.size ? board.value.mines.size - board.value.flags.size : LEVELS[level.value].mines - board.value.flags.size);
let clock = 0, press = 0, pressed = false;

function pick(l: Level) { level.value = l; reset(); }
function reset() { clearInterval(clock); board.value = create(level.value); seconds.value = 0; focus.value = 0; }
function open(i: number) {
  const was = board.value.started;
  board.value = flagging.value ? flag(board.value, i) : reveal(board.value, i);
  if (!was && board.value.started) clock = window.setInterval(() => seconds.value++, 1000);
  if (board.value.over) clearInterval(clock);
}
function mark(i: number) { board.value = flag(board.value, i); }
// a long press flags (touch has no right click); the click that follows it is dropped
function down(i: number, e: PointerEvent) {
  if (e.button) return;
  pressed = false;
  clearTimeout(press);
  press = window.setTimeout(() => { pressed = true; mark(i); navigator.vibrate?.(15); }, 420);
}
function up() { clearTimeout(press); }
function click(i: number) { if (pressed) { pressed = false; return; } open(i); }
function key(e: KeyboardEvent, i: number) {
  const { w, h } = board.value, x = i % w, y = Math.floor(i / w);
  const to: Record<string, number> = { ArrowLeft: y * w + Math.max(0, x - 1), ArrowRight: y * w + Math.min(w - 1, x + 1),
    ArrowUp: Math.max(0, y - 1) * w + x, ArrowDown: Math.min(h - 1, y + 1) * w + x };
  if (e.key in to) {
    e.preventDefault();
    focus.value = to[e.key];
    (e.currentTarget as HTMLElement).closest(".mines")?.children[focus.value]?.querySelector("button")?.focus();
  } else if (e.key === "f" || e.key === "F") { e.preventDefault(); mark(i); }
}
const label = (i: number) => {
  const b = board.value;
  if (b.flags.has(i) && !b.open[i]) return f.value.t("maint.cell_flag");
  if (!b.open[i]) return f.value.t("maint.cell_closed");
  return b.mines.has(i) ? f.value.t("maint.cell_mine") : String(b.count[i] || f.value.t("maint.cell_empty"));
};
onBeforeUnmount(() => { clearInterval(clock); clearTimeout(press); });
</script>

<template>
  <div class="game">
    <div class="game-bar">
      <div class="game-opts" role="group" :aria-label="f.t('maint.level')">
        <span>{{ f.t("maint.level") }}</span>
        <button v-for="(_, l) in LEVELS" :key="l" type="button" :aria-pressed="level === l" @click="pick(l)">{{ f.t(`maint.lv.${l}`) }}</button>
      </div>
      <p class="game-score"><b>{{ left }}</b><span>{{ f.t("maint.mines_left") }} · {{ seconds }} s</span></p>
    </div>
    <div class="game-board square">
      <div class="mines" :class="{ over: board.over, flagging }" :style="{ '--w': board.w }" role="grid" :aria-label="f.t('maint.mines')">
        <div v-for="(_, i) in board.open" :key="board.level + i" role="gridcell">
          <button type="button" :tabindex="i === focus ? 0 : -1" :aria-label="label(i)"
            :class="{ open: board.open[i], mine: board.open[i] && board.mines.has(i), flag: board.flags.has(i) && !board.open[i], [`n${board.count[i]}`]: board.open[i] && !board.mines.has(i) }"
            @click="click(i)" @contextmenu.prevent="mark(i)" @pointerdown="down(i, $event)" @pointerup="up" @pointerleave="up" @keydown="key($event, i)" @focus="focus = i">
            <template v-if="board.open[i] && !board.mines.has(i) && board.count[i]">{{ board.count[i] }}</template>
            <svg v-else-if="board.flags.has(i) && !board.open[i]" viewBox="0 0 16 16" aria-hidden="true"><path d="M5 2v12M5 2l7 3-7 3" /></svg>
          </button>
        </div>
      </div>
      <div v-if="board.over" class="game-start">
        <p class="game-over" role="status">{{ board.won ? f.t("maint.won", { n: seconds }) : f.t("maint.boom") }}</p>
        <button class="game-go" type="button" @click="reset">{{ f.t("maint.again") }}</button>
      </div>
    </div>
    <div class="game-foot">
      <button type="button" class="game-flag" :aria-pressed="flagging" @click="flagging = !flagging">
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M5 2v12M5 2l7 3-7 3" /></svg>{{ f.t("maint.flag_mode") }}
      </button>
      <p class="game-how">{{ f.t("maint.mines_how") }}</p>
    </div>
  </div>
</template>
