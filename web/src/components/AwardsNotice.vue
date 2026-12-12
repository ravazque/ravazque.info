<script setup lang="ts">
// The awards' notice while the owner has it on (the server reads the awards' /announce.json; /api/session carries it
// until the event ends): a card at the top right under the band, with the event's name, its announcement, the time
// left and a link. Minimized it is a small pill in the same corner (the choice kept for this event); phones start with
// the pill, so the page's title stays clear. `inline` (the landing): one wide row above the sign-in, never minimized.
import { computed, onBeforeUnmount, ref } from "vue";
import { fmt, state } from "../state";

const props = defineProps<{ inline?: boolean }>();
const f = computed(() => fmt.value);
const now = ref(Date.now());
const timer = setInterval(() => (now.value = Date.now()), 30_000);
onBeforeUnmount(() => clearInterval(timer));

const a = computed(() => state.session?.awards || null);
const id = computed(() => (a.value ? `${a.value.open_at}|${a.value.close_at}` : ""));
const es = computed(() => f.value.lang === "es");
const name = computed(() => (a.value ? (es.value ? a.value.name_es : a.value.name_en) || a.value.name_en : ""));
const announce = computed(() => (a.value ? (es.value ? a.value.announce_es : a.value.announce_en) || a.value.announce_en || "" : ""));

const key = "awards-min";
const stored = (() => { try { return localStorage.getItem(key); } catch { return null; } })();
const phone = typeof matchMedia === "function" && matchMedia("(max-width: 760px)").matches;
// "<id>" = minimized for this event, "open:<id>" = opened again; none: phones start minimized
const choice = ref(stored);
const min = computed(() => !props.inline && (choice.value === id.value ? true : choice.value === `open:${id.value}` ? false : phone));
// it slides in once, when the page shows it; switching between the card and the pill swaps them at once
const entering = ref(true);
function set(m: boolean) {
  entering.value = false;
  choice.value = m ? id.value : `open:${id.value}`;
  try { localStorage.setItem(key, choice.value); } catch { /* private mode */ }
}

function left(iso: string): string {
  const n = Math.max(0, Math.floor((Date.parse(iso) - now.value) / 60_000));
  const d = Math.floor(n / 1440), h = Math.floor((n % 1440) / 60), m = n % 60;
  return d ? f.value.t("awards.dh", { d, h }) : f.value.t("awards.hm", { h, m });
}
// what comes next and in how long: the label and the time apart, so the time can stand out
const next = computed(() => {
  const x = a.value;
  if (!x) return { label: "", time: "" };
  if (!x.open_at) return { label: f.value.t("awards.tbd"), time: "" };
  if (Date.parse(x.open_at) > now.value) return { label: f.value.t("awards.opens"), time: left(x.open_at) };
  return x.close_at ? { label: f.value.t("awards.closes"), time: left(x.close_at) } : { label: f.value.t("awards.open"), time: "" };
});
</script>

<template>
  <aside v-if="a" class="awards-notice" :class="{ min, enter: entering, inline }" :aria-label="f.t('awards.label')">
    <button v-if="min" type="button" class="awards-pill" :aria-label="f.t('awards.show') + ': ' + name" @click="set(false)">
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0zM7 6H4v2a3 3 0 0 0 3 3M17 6h3v2a3 3 0 0 1-3 3" /></svg>
      <b>{{ name }}</b><span v-if="next.time">{{ next.time }}</span>
    </button>
    <div v-else class="awards-card">
      <div class="awards-head">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0zM7 6H4v2a3 3 0 0 0 3 3M17 6h3v2a3 3 0 0 1-3 3" /></svg>
        <b>{{ name }}</b>
        <button v-if="!inline" type="button" class="awards-x" :aria-label="f.t('awards.hide')" :title="f.t('awards.hide')" @click="set(true)">
          <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10" /></svg></button>
      </div>
      <p v-if="announce" class="awards-text">{{ announce }}</p>
      <p class="awards-when"><span>{{ next.label }}</span><b v-if="next.time">{{ next.time }}</b></p>
      <a class="awards-go" :href="a.url" rel="noopener">{{ f.t("awards.go") }}<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10M9 4l4 4-4 4" /></svg></a>
    </div>
  </aside>
</template>
