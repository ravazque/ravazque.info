<script setup lang="ts">
// The notice shown while Monday's campus count runs (the server closes the site to all but the owner): when it should end,
// why, and the page comes back by itself. In make dev the owner can show it on request (DevPanel.vue).
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { fmt, loadSession, setLang, settings, state } from "../state";
import { MAINT_SIM } from "../maintenance";
import { applyTheme, setTheme, type Theme } from "../lib/look";
import BrandMark from "./BrandMark.vue";
import SnakeGame from "./SnakeGame.vue";
import RunnerGame from "./RunnerGame.vue";
import MinesGame from "./MinesGame.vue";

const f = computed(() => fmt.value);
const sim = import.meta.env.DEV && !!sessionStorage.getItem(MAINT_SIM);
const until = computed(() => state.session?.maintenance?.until || (sim ? new Date(Date.now() + 85 * 60_000).toISOString() : ""));
const time = computed(() => {
  const t = Date.parse(until.value);
  return Number.isFinite(t) ? new Intl.DateTimeFormat(f.value.lang === "es" ? "es-ES" : "en-US", { hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: "Europe/Madrid" }).format(t) : "";
});
// how long until then, rounded to the minute, kept current
const now = ref(Date.now());
const togo = computed(() => {
  const m = Math.round((Date.parse(until.value) - now.value) / 60_000);
  if (!Number.isFinite(m) || m <= 0) return "";
  return f.value.t("maint.left", { t: m >= 60 ? `${Math.floor(m / 60)} h ${String(m % 60).padStart(2, "0")} min` : `${m} min` });
});
let timer = 0, clock = 0;
onMounted(() => {
  document.title = `${f.value.t("maint.title")} · ${f.value.t("site.name")}`;
  document.body.classList.remove("site"); // the app's band, whatever page it closed (router.ts sets it on the public ones)
  clock = window.setInterval(() => (now.value = Date.now()), 30_000);
  if (sim) return;
  timer = window.setInterval(async () => { const s = await loadSession().catch(() => null); if (s && !s.maintenance) location.reload(); }, 60_000);
});
onBeforeUnmount(() => { clearInterval(timer); clearInterval(clock); });
// the band as on every page, its settings only what needs no account: theme and language
const theme = ref<Theme>(applyTheme(settings.get("theme")));
function pickTheme(t: Theme) { theme.value = t; setTheme(t); }
const GAMES = { snake: SnakeGame, runner: RunnerGame, mines: MinesGame } as const;
const NAMES = { snake: "maint.game", runner: "maint.runner", mines: "maint.mines" } as const;
const game = ref<keyof typeof GAMES>("snake");
function leave() { sessionStorage.removeItem(MAINT_SIM); location.reload(); }
</script>

<template>
  <div class="maint" role="status">
    <header class="topbar">
      <span class="brand"><BrandMark /><span>{{ f.t("brand.name") }}</span></span>
      <div class="topbar-end">
        <details class="pop settings-wrap">
          <summary class="gear" :aria-label="f.t('settings.label')" :title="f.t('settings.label')">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" /><circle cx="12" cy="12" r="3" /></svg>
          </summary>
          <div class="settings" role="group" :aria-label="f.t('settings.label')">
            <p class="s-label">{{ f.t("theme.label") }}</p>
            <div class="theme" role="group" :aria-label="f.t('theme.label')">
              <button v-for="t in (['auto', 'light', 'dark'] as Theme[])" :key="t" type="button" :aria-pressed="theme === t" @click="pickTheme(t)">{{ f.t(`theme.${t}`) }}</button>
            </div>
            <p class="s-label">{{ f.t("settings.language") }}</p>
            <div class="theme" role="group" :aria-label="f.t('settings.language')">
              <button type="button" :aria-pressed="f.lang === 'en'" @click="setLang('en')">EN</button><button type="button" :aria-pressed="f.lang === 'es'" @click="setLang('es')">ES</button>
            </div>
          </div>
        </details>
      </div>
    </header>
    <main class="maint-main">
      <h1>{{ f.t("maint.title") }}</h1>
      <div class="maint-cols">
        <div class="maint-text">
          <p class="maint-lead">{{ f.t("maint.body") }}</p>
          <div v-if="time" class="maint-until">
            <span>{{ f.t("maint.until_label") }}</span>
            <b>{{ time }}</b>
            <span>{{ [f.t("maint.tz"), togo].filter(Boolean).join(" · ") }}</span>
          </div>
          <p class="maint-auto">{{ f.t("maint.auto") }}</p>
          <button v-if="sim" class="btn secondary" type="button" @click="leave">{{ f.t("maint.sim_leave") }}</button>
        </div>
        <section class="maint-games" :aria-label="f.t('maint.games')">
          <nav class="maint-tabs" :aria-label="f.t('maint.games')">
            <button v-for="(_, k) in GAMES" :key="k" type="button" :aria-pressed="game === k" @click="game = k">{{ f.t(NAMES[k]) }}</button>
          </nav>
          <component :is="GAMES[game]" :key="game" />
        </section>
      </div>
    </main>
  </div>
</template>
