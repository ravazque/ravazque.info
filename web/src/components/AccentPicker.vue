<script setup lang="ts">
// The accent in Settings (owner, 2026-12-01): one row of swatches (42's blue, 42 Madrid's four coalitions, your own) and,
// for your own, a hue strip, a lightness strip and its hex code. Dragging recolours the page once a frame (previewAccent);
// letting go, a key or a typed code keeps it (the `custom` event).
import { computed, ref, watch } from "vue";
import { fmt } from "../state";
import { INTRA } from "../legacy/accent.js";
import { hexHsl, hslHex, parseHex, previewAccent, stripValue, type Coalition } from "../lib/look";

const props = defineProps<{ accent: string; custom: string; coalitions: Coalition[]; yours: (color: string) => boolean }>();
const emit = defineEmits<{ pick: [slug: string]; custom: [hex: string] }>();
const f = computed(() => fmt.value);

// the colour's own saturation is kept (no jump on the first drag), at least 40 so the hue strip still means something
const h = ref(0), s = ref(80), l = ref(50), hex = ref(props.custom);
function fromHex(c: string) { const x = hexHsl(c); h.value = x.h; s.value = Math.max(40, x.s); l.value = Math.min(90, Math.max(10, x.l)); hex.value = c; }
fromHex(props.custom);
watch(() => props.custom, (c) => { if (c !== hex.value) fromHex(c); });

const name = computed(() => props.accent === "intra" ? f.value.t("settings.accent_intra") : props.accent === "custom" ? f.value.t("settings.accent_custom")
  : props.coalitions.find((c) => c.slug === props.accent || props.yours(c.color))?.name || f.value.t("settings.accent_intra"));
const color = () => hslHex(h.value, s.value, l.value);
const hueBg = computed(() => `linear-gradient(to right, ${[0, 60, 120, 180, 240, 300, 360].map((d) => hslHex(d, s.value, l.value)).join(", ")})`);
const lightBg = computed(() => `linear-gradient(to right, ${[10, 30, 50, 70, 90].map((x) => hslHex(h.value, s.value, x)).join(", ")})`);

// a strip: pointer captured on press, so a drag past its ends or out of the window keeps it; let go = kept
type Strip = "hue" | "light";
const set = (which: Strip, v: number) => { if (which === "hue") h.value = v; else l.value = v; hex.value = color(); };
const at = (which: Strip, e: PointerEvent) => {
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
  return which === "hue" ? stripValue(e.clientX, r.left, r.width, 360) : 10 + stripValue(e.clientX, r.left, r.width, 80);
};
function down(which: Strip, e: PointerEvent) {
  (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  set(which, at(which, e));
  previewAccent(hex.value);
}
function move(which: Strip, e: PointerEvent) {
  if (!(e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) return;
  set(which, at(which, e));
  previewAccent(hex.value);
}
function up(e: PointerEvent) {
  if (!(e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) return;
  emit("custom", hex.value);
}
function key(which: Strip, e: KeyboardEvent) {
  const [lo, hi] = which === "hue" ? [0, 360] : [10, 90], now = which === "hue" ? h.value : l.value, step = e.shiftKey ? 10 : 1;
  const next = { ArrowLeft: now - step, ArrowDown: now - step, ArrowRight: now + step, ArrowUp: now + step, Home: lo, End: hi }[e.key];
  if (next === undefined) return;
  e.preventDefault();
  set(which, Math.max(lo, Math.min(hi, next)));
  emit("custom", hex.value);
}
function typed(e: Event) {
  const input = e.target as HTMLInputElement, c = parseHex(input.value);
  if (!c) { input.value = hex.value; return; }
  if (c === props.custom) return;
  fromHex(c);
  hex.value = c;
  emit("custom", c);
}
</script>

<template>
  <div class="accent-pick">
    <div class="accent-row" role="group" :aria-label="f.t('settings.accent')">
      <button type="button" class="accent-sw" :style="{ '--sw': INTRA }" :aria-pressed="accent === 'intra'" :aria-label="f.t('settings.accent_intra')" :title="f.t('settings.accent_intra')" @click="emit('pick', 'intra')"></button>
      <button v-for="c in coalitions" :key="c.slug" type="button" class="accent-sw" :style="{ '--sw': c.color }" :aria-pressed="accent === c.slug || yours(c.color)" :aria-label="c.name" :title="c.name" @click="emit('pick', c.slug)"></button>
      <button type="button" class="accent-sw own" :style="{ '--sw': hex }" :aria-pressed="accent === 'custom'" :aria-label="f.t('settings.accent_custom')" :title="f.t('settings.accent_custom')" @click="emit('pick', 'custom')"></button>
    </div>
    <p class="accent-name">{{ name }}</p>
    <div v-if="accent === 'custom'" class="accent-own">
      <div class="strip" role="slider" tabindex="0" :aria-label="f.t('settings.accent_hue')" aria-valuemin="0" aria-valuemax="360" :aria-valuenow="h" :aria-valuetext="`${h}°`"
        :style="{ background: hueBg }" @pointerdown="down('hue', $event)" @pointermove="move('hue', $event)" @pointerup="up" @keydown="key('hue', $event)">
        <i class="strip-thumb" :style="{ left: `${(h / 360) * 100}%` }"></i></div>
      <div class="strip" role="slider" tabindex="0" :aria-label="f.t('settings.accent_light')" aria-valuemin="10" aria-valuemax="90" :aria-valuenow="l" :aria-valuetext="`${l} %`"
        :style="{ background: lightBg }" @pointerdown="down('light', $event)" @pointermove="move('light', $event)" @pointerup="up" @keydown="key('light', $event)">
        <i class="strip-thumb" :style="{ left: `${((l - 10) / 80) * 100}%` }"></i></div>
      <label class="accent-hex"><span>{{ f.t("settings.accent_hex") }}</span>
        <input type="text" :value="hex" maxlength="7" spellcheck="false" autocomplete="off" @change="typed" @keydown.enter.prevent="typed" /></label>
    </div>
  </div>
</template>
