// The nominee picker's search: hides the cards whose login or name don't hold what is typed, ignoring case and accents.
const fold = (s) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
const q = document.getElementById("q");
if (q) {
  const rows = [...document.querySelectorAll(".picker label")].map((r) => [r, fold(r.dataset.k)]);
  const none = document.getElementById("none");
  q.addEventListener("input", () => {
    const v = fold(q.value.trim());
    let shown = 0;
    for (const [r, k] of rows) {
      const hit = !v || k.includes(v);
      r.hidden = !hit;
      shown += hit;
    }
    if (none) none.hidden = shown > 0;
  });
}

// The phone's menu and a card's "More" panel close on Escape or a tap outside them; one open at a time.
const pops = () => document.querySelectorAll("details.navmenu[open], details.more[open]");
document.addEventListener("click", (e) => { for (const d of pops()) if (!d.contains(e.target)) d.open = false; });
document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape") return;
  for (const d of pops()) { d.open = false; d.querySelector("summary").focus(); }
});

// Your votes on Your data fold away and stay as you left them.
const foldB = document.querySelector(".fold-b");
if (foldB) {
  const body = document.getElementById(foldB.getAttribute("aria-controls"));
  const set = (open) => { foldB.setAttribute("aria-expanded", open); body.hidden = !open; };
  try { if (localStorage.getItem("my-votes") === "0") set(false); } catch {}
  foldB.addEventListener("click", () => {
    const open = foldB.getAttribute("aria-expanded") !== "true";
    set(open);
    try { localStorage.setItem("my-votes", open ? "1" : "0"); } catch {}
  });
}

// A card's description cut at two lines: "More" opens it whole in a panel over the card.
for (const m of document.querySelectorAll(".card > .more")) {
  const d = m.previousElementSibling;
  const fit = () => { m.hidden = d.scrollHeight <= d.clientHeight + 1; if (m.hidden) m.open = false; };
  fit();
  addEventListener("resize", fit);
}

// The vote bar names whoever is picked.
const picked = document.getElementById("picked");
if (picked) {
  document.querySelector(".picker").addEventListener("change", (e) => {
    picked.textContent = e.target.value || picked.dataset.none;
  });
}

// A category's countdown (cards, its page): days, then hours, minutes and seconds in two figures; reloads once at zero.
const lines = document.querySelectorAll("[data-until]");
if (lines.length) {
  const slow = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const all = [...lines].map((el) => ({ end: Date.parse(el.dataset.until), u: Object.fromEntries([...el.querySelectorAll("[data-u]")].map((b) => [b.dataset.u, b])) }));
  const two = (v) => String(v).padStart(2, "0");
  const tick = () => {
    for (const { end, u } of all) {
      const n = Math.max(0, Math.floor((end - Date.now()) / 1000));
      u.d.textContent = Math.floor(n / 86400);
      u.h.textContent = two(Math.floor((n % 86400) / 3600));
      u.m.textContent = two(Math.floor((n % 3600) / 60));
      u.s.textContent = two(n % 60);
      if (n === 0 && end > Date.now() - 5000 && !sessionStorage.getItem("cd-line-" + end)) {
        sessionStorage.setItem("cd-line-" + end, "1"); // the category just opened or closed: its page changes
        location.reload();
      }
    }
  };
  setInterval(tick, slow ? 60000 : 1000);
  tick();
}

// The landing's countdown: ticks once a second (once a minute with reduced motion), reloads once at zero.
const cd = document.querySelector("[data-countdown]");
if (cd) {
  const end = Date.parse(cd.dataset.countdown);
  const slow = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const u = Object.fromEntries([...cd.querySelectorAll("[data-u]")].map((b) => [b.dataset.u, b]));
  if (slow) cd.querySelector(".cd-s").hidden = true;
  const tick = () => {
    const n = Math.max(0, Math.floor((end - Date.now()) / 1000));
    const set = (k, v) => {
      u[k].textContent = v;
      const l = u[k].nextElementSibling; // the unit's name, singular for 1
      l.textContent = v === 1 ? l.dataset.sg : l.dataset.pl;
    };
    set("d", Math.floor(n / 86400));
    set("h", Math.floor((n % 86400) / 3600));
    set("m", Math.floor((n % 3600) / 60));
    set("s", n % 60);
    if (n === 0) {
      clearInterval(timer);
      if (!sessionStorage.getItem("cd-reloaded")) {
        sessionStorage.setItem("cd-reloaded", "1");
        location.reload();
      }
    }
  };
  const timer = setInterval(tick, slow ? 60000 : 1000);
  tick();
}

// The ticker: repeats the phrases until one copy is wider than the window, adds a second copy for a seamless loop and
// runs at ~60 px/s. Left still (the CSS wraps it) for reduced motion. Measured only after load (stylesheet and font in):
// Safari can run this deferred script before site.css applies, when the list is a column, never wider: it cloned 50 times
// and ran 70-170 times too fast.
// shortcut: filled once for the window's width at load; a much wider window later shows a gap until a reload.
const track = document.querySelector(".ticker-track");
const startTicker = () => {
  const ul = track.querySelector("ul");
  const items = [...ul.children];
  for (let n = 0; ul.scrollWidth < innerWidth && n < 50; n++) {
    for (const li of items) {
      const c = li.cloneNode(true);
      c.setAttribute("aria-hidden", "true");
      ul.append(c);
    }
  }
  const copy = ul.cloneNode(true);
  copy.setAttribute("aria-hidden", "true");
  track.append(copy);
  track.style.setProperty("--dur", Math.max(10, ul.scrollWidth / 60) + "s");
  track.classList.add("run");
};
if (track && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
  const go = () => (document.fonts ? document.fonts.ready : Promise.resolve()).then(startTicker);
  if (document.readyState === "complete") go(); else addEventListener("load", go, { once: true });
}

// A form sends once: a second click while the first request is under way does nothing (no double vote, no double
// category). The browser's back cache restores a page as it was, so pageshow clears the mark.
document.addEventListener("submit", (e) => {
  const f = e.target;
  if (f.dataset.sent) {
    e.preventDefault();
    return;
  }
  f.dataset.sent = "1";
  const b = e.submitter;
  if (b) setTimeout(() => { b.disabled = true; b.setAttribute("aria-busy", "true"); });
});
addEventListener("pageshow", (e) => {
  if (!e.persisted) return;
  for (const f of document.querySelectorAll("form[data-sent]")) delete f.dataset.sent;
  for (const b of document.querySelectorAll("button[aria-busy]")) { b.disabled = false; b.removeAttribute("aria-busy"); }
});

// The landing fits one desktop screen (the footer apart): what the CSS can't tighten is scaled down, never under 70 %.
const hero = document.querySelector(".hero");
if (hero) {
  const main = hero.closest("main");
  const root = document.documentElement;
  const fit = () => {
    root.style.zoom = "";
    if (innerWidth < 1024) return;
    const end = () => Math.max(...[...main.children].map((e) => e.getBoundingClientRect().bottom)) + scrollY + 12;
    const z = Math.max(0.7, Math.min(1, innerHeight / end()));
    if (z < 1) root.style.zoom = z.toFixed(3);
  };
  fit();
  addEventListener("resize", fit);
  document.fonts?.ready.then(fit);
}

// A title's two lines (each language) shrink together until both fit (never under 40 %), never wrap, so they keep one
// size (owner, 2026-12-14).
const fitEls = document.querySelectorAll("[data-fit]");
if (fitEls.length) {
  const titles = new Set([...fitEls].map((el) => el.parentElement));
  const fitLines = () => {
    for (const t of titles) {
      const lines = t.querySelectorAll(":scope > [data-fit]");
      lines.forEach((el) => { el.style.fontSize = ""; });
      const size = parseFloat(getComputedStyle(lines[0]).fontSize);
      const ratio = Math.min(...[...lines].map((el) => el.clientWidth / el.scrollWidth));
      if (ratio >= 1) continue;
      const px = `${Math.max(size * 0.4, Math.floor(size * ratio * 10) / 10)}px`;
      lines.forEach((el) => { el.style.fontSize = px; });
    }
  };
  fitLines();
  addEventListener("resize", fitLines);
  document.fonts?.ready.then(fitLines);
}
