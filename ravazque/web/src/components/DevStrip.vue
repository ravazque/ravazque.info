<script setup lang="ts">
// make dev-live only: one line above the band with the test modes that are on, whether sample Madrid figures stand in
// (devmode fillMadrid/fillNow) and the 42 requests the dev server has made since it started (read again every 10 s, a
// local call), opening the dev panel.
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { api, fmt, type SessionInfo } from "../state";
import { getMode } from "../devmode";
import DevPanel from "./DevPanel.vue";

const es = computed(() => fmt.value.lang === "es");
const mode = getMode();
const requests = ref<number | null>(null), sampled = ref(false);
const chips = computed(() => [
  `${es.value ? "hucha" : "pool"}: ${mode.pool}`,
  `${es.value ? "perfil" : "profile"}: ${mode.profile}`,
  ...(mode.quiet ? [es.value ? "cero peticiones" : "zero requests"] : []),
  ...(sampled.value ? [es.value ? "Madrid: muestra" : "Madrid: sample"] : []),
  `42 API: ${requests.value ?? "–"} req`,
]);

let timer = 0;
const read = () => { sampled.value = ["/api/me/view", "/api/me/now"].some((k) => sessionStorage.getItem(`devmode:sampled:${k}`)); api<SessionInfo>("/api/session").then((s) => { requests.value = s.requests ?? null; }).catch(() => {}); };
onMounted(() => { read(); timer = window.setInterval(read, 10_000); });
onBeforeUnmount(() => clearInterval(timer));
</script>

<template>
  <div class="dev-strip">
    <span class="dev-tag">DEV</span>
    <span v-for="c in chips" :key="c" class="dev-chip">{{ c }}</span>
    <details class="dev-pop">
      <summary>{{ es ? "Modos de prueba" : "Test modes" }}</summary>
      <div class="dev-pop-panel"><DevPanel /></div>
    </details>
  </div>
</template>

<style>
/* dev only: these rules ship with the component, never in a production build */
.dev-strip { position: relative; z-index: 31; display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; min-height: 28px; padding: 2px 12px;
  background: var(--surface); color: var(--ink); border-bottom: 1px solid var(--rule); font: 600 12px var(--type-font-text); }
.dev-tag { padding: 0 6px; background: var(--ink); color: var(--ground); font-weight: 700; }
.dev-chip { color: var(--text-2); }
.dev-pop { margin-left: auto; position: relative; }
.dev-pop > summary { list-style: none; cursor: pointer; text-decoration: underline; }
.dev-pop > summary::-webkit-details-marker { display: none; }
.dev-pop > summary::before { content: none; }
.dev-pop-panel { position: absolute; right: 0; top: calc(100% + 6px); width: min(340px, calc(100vw - 24px)); max-height: calc(100dvh - 60px); overflow-y: auto;
  padding: 12px; background: var(--ground); border: 2px solid var(--ink); }
@media print { .dev-strip { display: none; } }
</style>
