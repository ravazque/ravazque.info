<script setup lang="ts">
// make dev-live only (Vite's dev server: production builds hold none of it, so its texts live here, not in the language
// files): the test modes (devmode.ts) and, signed in, the owner's dev buttons that were in the account menu before
// 2026-12-01. On the landing (before-login) only the modes: they apply once you enter a profile.
import { computed, ref } from "vue";
import { api, fmt, state } from "../state";
import { HOLD } from "../devsim";
import { MADRID } from "../views/page";
import { replayDrawIn } from "../lib/behave";
import { MAINT_SIM } from "../maintenance";
import { POOLS, PROFILES, getMode, setMode, type DevMode } from "../devmode";

const props = defineProps<{ beforeLogin?: boolean }>();
const es = computed(() => fmt.value.lang === "es");
const t = (en: string, sp: string) => (es.value ? sp : en);
const mode = ref(getMode());
const owner = computed(() => !!state.session?.user?.owner);
const busy = computed(() => ["queued", "running"].includes(state.status?.state || ""));
const holding = ref(!!sessionStorage.getItem(HOLD));

const POOL_T: Record<string, [string, string]> = { real: ["Real", "Real"], half: ["Half full", "A la mitad"], sale: ["On sale", "En venta"], none: ["None", "Sin hucha"] };
const PROFILE_T: Record<string, [string, string]> = { full: ["Full", "Completo"], simple: ["Simple", "Simple"], blocked: ["Simple, blocked", "Simple, bloqueado"] };

// a mode changed: the landing keeps it for the profile you enter; a page signed in loads again with it
function pick(patch: Partial<DevMode>) {
  setMode(patch);
  mode.value = getMode();
  if (!props.beforeLogin) {
    const u = new URL(location.href);
    u.searchParams.delete("pool");
    location.replace(u.href);
  }
}

function toggleHold() {
  if (holding.value) sessionStorage.removeItem(HOLD); else sessionStorage.setItem(HOLD, "1");
  holding.value = !holding.value;
  if (props.beforeLogin) return;
  const u = new URL(location.href);
  u.searchParams.delete("sim");
  location.replace(u.href);
}

// Monday's maintenance notice, as everyone but the owner would see it (until "Leave the simulation" on it)
function showMaintenance() { sessionStorage.setItem(MAINT_SIM, "1"); location.reload(); }

// the server forgets your saved report as after an hour unused and extracts it again from 42 (~110 requests)
async function goLive() {
  await api("/dev/live", { method: "POST" });
  location.reload();
}
</script>

<template>
  <component :is="beforeLogin ? 'details' : 'div'" class="dev-wrap">
  <summary v-if="beforeLogin">{{ t("Test modes", "Modos de prueba") }}</summary>
  <div class="dev-panel">
    <p class="dev-l">{{ t("Evaluation points pool", "Hucha de puntos") }}</p>
    <div class="dev-seg" role="group" :aria-label="t('Evaluation points pool', 'Hucha de puntos')">
      <button v-for="p in POOLS" :key="p" type="button" :aria-pressed="mode.pool === p" @click="pick({ pool: p })">{{ t(...POOL_T[p]) }}</button>
    </div>
    <p class="dev-l">{{ t("Profile", "Perfil") }}</p>
    <div class="dev-seg" role="group" :aria-label="t('Profile', 'Perfil')">
      <button v-for="p in PROFILES" :key="p" type="button" :aria-pressed="mode.profile === p" @click="pick({ profile: p })">{{ t(...PROFILE_T[p]) }}</button>
    </div>
    <p class="dev-n">{{ t("Simple: the saved profile as at a first sign-in; its button fakes the whole read (no request). Blocked: the button does nothing.",
      "Simple: el perfil guardado como al entrar por primera vez; su botón simula la lectura completa (sin peticiones). Bloqueado: el botón no hace nada.") }}</p>
    <p class="dev-l">{{ t("Zero 42 requests", "Cero peticiones a 42") }}</p>
    <div class="dev-seg" role="group" :aria-label="t('Zero 42 requests', 'Cero peticiones a 42')">
      <button type="button" :aria-pressed="!mode.quiet" @click="pick({ quiet: false })">{{ t("Off", "No") }}</button>
      <button type="button" :aria-pressed="mode.quiet" @click="pick({ quiet: true })">{{ t("On", "Sí") }}</button>
    </div>
    <p class="dev-l">{{ t("Screens", "Pantallas") }}</p>
    <div class="dev-btns">
      <button class="btn secondary" type="button" :aria-pressed="holding" @click="toggleHold">{{ holding ? t("Hide loading screen", "Quitar pantalla de carga") : t("Show loading screen", "Ver pantalla de carga") }}</button>
      <template v-if="!beforeLogin">
        <button class="btn secondary" type="button" @click="replayDrawIn">{{ t("Replay animations", "Repetir animaciones") }}</button>
        <button class="btn secondary" type="button" @click="showMaintenance">{{ t("Show maintenance notice", "Ver cartel de mantenimiento") }}</button>
        <a class="btn secondary" href="/app/publish?preview=1">{{ t("Show the publish page", "Ver confirmación de publicar") }}</a>
        <a class="btn secondary" href="/app/delete?preview=1">{{ t("Show the delete page", "Ver confirmación de borrar") }}</a>
        <template v-if="owner">
          <button class="btn secondary" type="button" :disabled="busy || mode.quiet" :title="mode.quiet ? t('Zero 42 requests is on', 'Cero peticiones a 42 está activo') : undefined" @click="goLive">{{ t("Test: back after an hour", "Probar: tras una hora") }}</button>
          <a v-if="MADRID" class="btn secondary" href="/app/holygraph/edit">{{ t("Edit the holy graph", "Editar el holy graph") }}</a>
        </template>
      </template>
    </div>
  </div>
  </component>
</template>

<style>
/* dev only: these rules ship with the component, never in a production build */
details.dev-wrap { flex: 1 1 100%; }
details.dev-wrap > summary { cursor: pointer; font: 600 15px var(--type-font-text); }
details.dev-wrap > .dev-panel { margin-top: 8px; max-width: 420px; }
.dev-panel { display: grid; gap: 8px; color: var(--ink); }
.dev-l { margin: 6px 0 0; color: var(--text-2); font: 700 14px var(--type-font-display); }
.dev-n { margin: 0; color: var(--text-2); font: 400 13px/1.35 var(--type-font-text); }
.dev-seg { display: flex; border: 2px solid var(--ink); }
.dev-seg button { flex: 1; min-height: 40px; padding: 0 8px; border: 0; background: transparent; color: var(--ink); font: 600 14px var(--type-font-text); cursor: pointer; }
.dev-seg button + button { border-left: 2px solid var(--ink); }
.dev-seg button:hover { background: var(--sunken); }
.dev-seg button[aria-pressed="true"] { background: var(--ink); color: var(--ground); }
.dev-seg button:focus-visible { outline: 2px solid var(--focus, var(--ink)); outline-offset: -4px; }
.dev-btns { display: grid; gap: 6px; }
.dev-btns .btn { width: 100%; justify-content: center; }
</style>
