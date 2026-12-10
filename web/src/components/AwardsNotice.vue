<script setup lang="ts">
// The awards' notice: one line with a link and a countdown while the owner has it on (the server reads the awards'
// /announce.json; /api/session carries it until the event ends). Hidden for this event once closed by the visitor.
import { computed, onBeforeUnmount, ref } from "vue";
import { fmt, state } from "../state";

const f = computed(() => fmt.value);
const now = ref(Date.now());
const timer = setInterval(() => (now.value = Date.now()), 30_000);
onBeforeUnmount(() => clearInterval(timer));

const key = "awards-hidden";
const hidden = ref((() => { try { return localStorage.getItem(key); } catch { return null; } })());
const a = computed(() => state.session?.awards || null);
const id = computed(() => (a.value ? `${a.value.open_at}|${a.value.close_at}` : ""));
const name = computed(() => (a.value ? (f.value.lang === "es" ? a.value.name_es : a.value.name_en) || a.value.name_en : ""));

function left(iso: string): string {
  const n = Math.max(0, Math.floor((Date.parse(iso) - now.value) / 60_000));
  const d = Math.floor(n / 1440), h = Math.floor((n % 1440) / 60), m = n % 60;
  return d ? f.value.t("awards.dh", { d, h }) : f.value.t("awards.hm", { h, m });
}
const when = computed(() => {
  const x = a.value;
  if (!x) return "";
  if (!x.open_at) return f.value.t("awards.tbd");
  if (Date.parse(x.open_at) > now.value) return f.value.t("awards.opens_in", { t: left(x.open_at) });
  return x.close_at ? f.value.t("awards.closes_in", { t: left(x.close_at) }) : f.value.t("awards.open");
});
function hide() {
  hidden.value = id.value;
  try { localStorage.setItem(key, id.value); } catch { /* private mode */ }
}
</script>

<template>
  <aside v-if="a && hidden !== id" class="awards-notice" :aria-label="f.t('awards.label')">
    <a :href="a.url" rel="noopener"><b>{{ name }}</b><span>{{ when }}</span></a>
    <button type="button" class="awards-x" :aria-label="f.t('awards.hide')" :title="f.t('awards.hide')" @click="hide">
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8" /></svg></button>
  </aside>
</template>
