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

// The phone's menu closes on Escape or a tap outside it.
const menu = document.querySelector(".navmenu");
if (menu) {
  document.addEventListener("click", (e) => { if (menu.open && !menu.contains(e.target)) menu.open = false; });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && menu.open) { menu.open = false; menu.querySelector("summary").focus(); } });
}

// A card's description cut at two lines: its button shows it whole and back.
for (const b of document.querySelectorAll(".card > .more")) {
  const d = b.previousElementSibling;
  const fit = () => { b.hidden = !d.classList.contains("open") && d.scrollHeight <= d.clientHeight + 1; };
  b.addEventListener("click", () => {
    b.setAttribute("aria-expanded", d.classList.toggle("open"));
    [b.textContent, b.dataset.alt] = [b.dataset.alt, b.textContent];
  });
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
// runs at ~60 px/s. Left still (the CSS wraps it) for reduced motion.
// shortcut: filled once for the window's width at load; a much wider window later shows a gap until a reload.
const track = document.querySelector(".ticker-track");
if (track && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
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
