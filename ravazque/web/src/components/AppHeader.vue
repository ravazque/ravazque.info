<script setup lang="ts">
// The band on top of every app page: brand, pages, the sync state, the sections you starred, and your settings and
// account.
import { computed, defineAsyncComponent, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { api, fmt, pins, setLang, settings, state } from "../state";
import { applyAccentChoice, applyTheme, commitAccent, setTheme, type Theme } from "../lib/look";
import { closePops } from "../lib/behave";
import { MADRID, PATHS, bandPages, onCampus, testFlags, type PageKey } from "../views/page";
import BrandMark from "./BrandMark.vue";
import AccentPicker from "./AccentPicker.vue";
import AwardsNotice from "./AwardsNotice.vue";
import { offline } from "../offline";

// nav: the pages and the star menu without a page of them being the current one (Server stats); simple: before your
// whole history is read, only the pages the light summary draws (no locked ones), the band's progress only while it reads
const props = defineProps<{ page?: PageKey; period?: string; who?: string; periods?: string[]; nav?: boolean; simple?: boolean }>();
const pages = computed(() => bandPages(!!props.simple));
const emit = defineEmits<{ refreshed: [] }>();
const router = useRouter();
const f = computed(() => fmt.value);
const awards = computed(() => state.session?.awards || null); // the event's name and link while the notice is on
const user = computed(() => state.session?.user);
const status = computed(() => state.status);
const theme = ref<Theme>(applyTheme(settings.get("theme")));
// the accent: 42's blue, one of 42 Madrid's four coalitions (their colours from the API) or a colour of your own
const coalitions = computed(() => state.session?.coalitions || []);
const custom = ref(settings.get("accent_custom") || "#7a5cff");
const accentNow = (choice = settings.get("accent")) => applyAccentChoice(choice, user.value?.coalition_color, coalitions.value, custom.value);
const accent = ref(accentNow());
watch([() => user.value?.coalition_color, coalitions], () => { accent.value = accentNow(); });
const yours = (color: string) => accent.value === "coalition" && color.toLowerCase() === (user.value?.coalition_color || "").toLowerCase();

// a section starred on Stats (before 2026-11-26) is on Campus · Projects now
const was = (p: string) => (p === "statistics" ? "cc" : p) as PageKey;
// main: its one 42 Madrid page (the Cursus' projects) keeps the band's 42 Madrid name
const label = (k: PageKey) => f.value.t(!MADRID && k === "cc" ? "pages.madrid" : `pages.${was(k)}`);
// 42 Madrid is one page of the band, current on any of its tabs
const current = (k: PageKey) => k === props.page || (k === "madrid" && onCampus(props.page));
const starHref = (s: { page: string; id: string }) => `${PATHS[was(s.page)] || "/app"}#${s.id}`;
// SPIKE ?test=… (views/page.ts testFlags): proposals follow you from page to page
const tests = computed(() => testFlags(router.currentRoute.value.query.test));
const href = (k: PageKey) => {
  const q = new URLSearchParams(props.period ? { period: props.period } : {});
  if (tests.value.size) q.set("test", String(router.currentRoute.value.query.test));
  return PATHS[k] + (q.size ? `?${q}` : "");
};

const busy = computed(() => ["queued", "running"].includes(status.value?.state || ""));
const waitText = (s: number) => (s < 60 ? f.value.t("refresh.wait_s", { count: Math.max(1, s) }) : f.value.t("refresh.wait", { count: Math.ceil(s / 60) }));
const syncWait = computed(() => {
  const s = status.value;
  if (!s) return "";
  if (busy.value) return f.value.t(s.message || `status.${s.state}`);
  if (s.state === "failed") return f.value.t("status.failed");
  return s.next_refresh_in > 0 ? f.value.t("refresh.next_in", { time: waitText(s.next_refresh_in) }) : "";
});
// the refresh button tells its state by itself: filled when it can go, the time left (dashed) while it can't, the
// reading's progress inside it while it runs
const pct = computed(() => Math.round(100 * (status.value?.progress || 0)));
const refreshState = computed(() => (busy.value ? "busy" : status.value?.frozen ? "off" : (status.value?.next_refresh_in || 0) > 0 ? "wait" : "ready"));
const fresh = computed(() => !!status.value?.last && Date.now() - new Date(status.value.last).getTime() < 3600e3);

async function refresh() {
  try { state.status = { ...state.status!, ...(await api("/api/me/refresh", { method: "POST" })) }; } catch (e: any) { if (e.body?.state) state.status = { ...state.status!, ...e.body }; }
  emit("refreshed");
}

// make dev-live only (production builds drop it): the test modes and the owner's dev buttons, in a strip above the band
const DevStrip = import.meta.env.DEV ? defineAsyncComponent(() => import("./DevStrip.vue")) : null;

function pickPeriod(p: string) { closePops(); router.push({ query: { ...router.currentRoute.value.query, period: p } }); }
function pickTheme(t: Theme) { theme.value = t; setTheme(t); accent.value = accentNow(); }
function pickAccent(a: string) { settings.set("accent", a); accent.value = accentNow(a); }
function pickCustom(color: string) { custom.value = color; accent.value = "custom"; settings.set("accent_custom", color); settings.set("accent", "custom"); commitAccent(color); }

async function signOut() {
  await api("/auth/logout", { method: "POST" }).catch(() => {});
  // a full load, not a route change: nothing of this account stays in memory for Back to show
  location.replace("/");
}

const tour = ref(false);
onMounted(() => { tour.value = !offline && !settings.get("tour:star") && props.page !== undefined; });
function tourDone() { tour.value = false; settings.set("tour:star", "1"); }
function go(path: string) { closePops(); router.push(path); }
// the page you are on, again (or the brand on Profile): back to its top, sliding unless the system asks for less motion
function toTop() { window.scrollTo({ top: 0, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" }); }
</script>

<template>
  <a class="skip" href="#main">{{ f.t("a11y.skip") }}</a>
  <component :is="DevStrip" v-if="DevStrip && state.session?.dev" />
  <header class="topbar">
    <RouterLink class="brand" to="/app" :aria-label="f.t('brand.name')" @click="page === 'home' && toTop()"><BrandMark /><span>{{ f.t("brand.name") }}</span></RouterLink>
    <nav v-if="page || nav" class="pages" :aria-label="f.t('pages.label')">
      <RouterLink v-for="k in pages" :key="k" :to="href(k)" :class="{ campus: k === 'cc' || k === 'madrid' }" :aria-current="current(k) ? 'page' : undefined" @click="k === page && toTop()">{{ label(k) }}</RouterLink>
    </nav>
    <div class="topbar-end">
      <div v-if="status && !offline && (!simple || busy || status.state === 'failed')" class="sync" aria-live="polite">
        <template v-if="simple">
          <span v-if="syncWait" :class="busy ? 'visually-hidden' : 'wait'">{{ syncWait }}</span>
          <div v-if="busy" class="progress"><i :style="{ width: pct + '%' }"></i></div>
        </template>
        <template v-else>
          <span v-if="busy || status.state === 'failed'" class="visually-hidden">{{ syncWait }}</span>
          <button class="btn on-band refresh" :class="refreshState" type="button" :disabled="refreshState !== 'ready'" :title="syncWait || undefined" :style="busy ? { '--p': pct + '%' } : undefined" @click="refresh">
            <i v-if="busy" class="fill" aria-hidden="true"></i>
            <svg v-if="refreshState === 'wait'" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 7.5V12l3 2" /></svg>
            <svg v-else viewBox="0 0 24 24" aria-hidden="true" :class="{ spin: busy }"><path d="M4 11a8 8 0 0 1 14.3-4.9L20 8M20 4v4h-4M20 13a8 8 0 0 1-14.3 4.9L4 16M4 20v-4h4" /><!-- arrows clockwise, as it spins --></svg>
            <span v-if="refreshState === 'wait'" class="t">{{ waitText(status.next_refresh_in) }}<span class="visually-hidden"> · {{ syncWait }}</span></span>
            <span v-else-if="busy" class="t">{{ pct }}%</span>
            <span v-else class="t">{{ f.t("refresh.button") }}</span>
          </button>
        </template>
      </div>
      <div v-if="page || nav" class="best-anchor">
        <details class="pop best-wrap" @toggle="($event.target as HTMLDetailsElement).open && tourDone()">
          <summary class="best" :aria-label="f.t('best.label')" :title="f.t('best.label')">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path class="star" d="M12 2.6l2.9 6 6.5.8-4.8 4.5 1.2 6.5L12 17.2l-5.8 3.2 1.2-6.5-4.8-4.5 6.5-.8z" /></svg>
            <svg class="caret" viewBox="0 0 10 6" aria-hidden="true"><path d="M1 1l4 4 4-4" /></svg>
          </summary>
          <nav class="best-menu" :aria-label="f.t('best.label')">
            <a v-for="s in pins.stars" :key="s.page + s.id" :href="starHref(s)" @click.prevent="go(starHref(s))">
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" /></svg>
              <span>{{ s.label }}<small>{{ label(s.page as PageKey) }}</small></span>
            </a>
            <p v-if="!pins.stars.length" class="best-empty">{{ f.t("best.empty") }}</p>
          </nav>
        </details>
        <template v-if="tour">
          <div class="tour-shade" @click="tourDone"></div>
          <div class="tour" role="dialog" aria-labelledby="tour-t">
            <p id="tour-t"><b>{{ f.t("tour.star_title") }}</b></p><p>{{ f.t("tour.star") }}</p>
            <button class="btn secondary" type="button" @click="tourDone">{{ f.t("tour.ok") }}</button>
          </div>
        </template>
      </div>
      <details class="pop settings-wrap">
        <summary class="gear" :aria-label="f.t('settings.label')" :title="f.t('settings.label')">
          <i v-if="period && period !== 'all'" :class="`period-dot pd-${period === 'student' ? who || 'cc' : period}`" :title="`${f.t('rail.period')}: ${f.t(`period.${period}`)}`"></i>
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" /><circle cx="12" cy="12" r="3" /></svg>
        </summary>
        <div class="settings" role="group" :aria-label="f.t('settings.label')">
          <p class="s-label">{{ f.t("settings.accent") }}</p>
          <AccentPicker :accent="accent" :custom="custom" :coalitions="coalitions" :yours="yours" @pick="pickAccent" @custom="pickCustom" />
          <p class="s-label">{{ f.t("theme.label") }}</p>
          <div class="theme" role="group" :aria-label="f.t('theme.label')">
            <button v-for="t in (['auto', 'light', 'dark'] as Theme[])" :key="t" type="button" :aria-pressed="theme === t" @click="pickTheme(t)">{{ f.t(`theme.${t}`) }}</button>
          </div>
          <template v-if="periods?.length">
          <p class="s-label">{{ f.t("rail.period") }}</p>
          <div class="theme" role="group" :aria-label="f.t('rail.period')">
            <button v-for="p in periods" :key="p" type="button" :aria-pressed="p === period" @click="pickPeriod(p)">{{ f.t(`period.${p}`) }}</button>
          </div>
          </template>
          <p class="s-label">{{ f.t("settings.language") }}</p>
          <div class="theme" role="group" :aria-label="f.t('settings.language')">
            <button type="button" :aria-pressed="f.lang === 'en'" @click="setLang('en')">EN</button><button type="button" :aria-pressed="f.lang === 'es'" @click="setLang('es')">ES</button>
          </div>
          <template v-if="!offline">
          <p class="s-label">{{ f.t("settings.sites") }}</p>
          <div class="row-links">
            <a class="btn secondary" href="https://memoriam.ravazque.info" rel="noopener">{{ f.t("settings.memoriam") }}</a>
          </div>
          <div class="row-links">
            <a class="btn secondary" :href="awards?.url || 'https://awards.ravazque.info'" rel="noopener">{{ awards ? (f.lang === "es" && awards.name_es) || awards.name_en : f.t("settings.awards") }}</a>
          </div>
          <p class="s-label">{{ f.t("settings.account") }}</p>
          <div v-if="user?.can_publish" class="publish">
            <a class="btn secondary accented" href="/app/publish" :aria-disabled="!fresh || busy" :title="!fresh && !busy ? f.t('publish.stale') : undefined"
              @click.prevent="fresh && !busy && go('/app/publish')">{{ f.t("publish.button") }}</a>
          </div>
          <div class="row-links">
            <a v-if="user?.owner" class="btn secondary go" href="/app/stats" @click.prevent="go('/app/stats')">{{ f.t("stats.button") }}</a>
            <button class="btn secondary" type="button" @click="signOut">{{ f.t("signout.button") }}</button>
            <a class="btn secondary danger" href="/app/delete" @click.prevent="go('/app/delete')">{{ f.t("delete.button") }}</a>
          </div>
          </template>
        </div>
      </details>
      <details v-if="page || nav" class="pop menu-wrap">
        <summary class="gear menu-btn" :aria-label="f.t('pages.label')" :title="f.t('pages.label')">
          <svg class="open" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16" /></svg>
          <svg class="shut" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
        </summary>
        <nav class="menu" :aria-label="f.t('pages.label')">
          <a v-for="k in pages" :key="k" :href="href(k)" :class="{ campus: k === 'cc' || k === 'madrid' }" :aria-current="current(k) ? 'page' : undefined" @click.prevent="go(href(k)); k === page && toTop()">{{ label(k) }}</a>
        </nav>
      </details>
    </div>
  </header>
  <AwardsNotice v-if="page !== 'holygraph'" /><!-- the holy graph fills the window: nothing over it (owner, 2026-12-12) -->
</template>

