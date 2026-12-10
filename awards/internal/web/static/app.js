// The nominee picker's search: hides the rows whose login or name don't hold what is typed, ignoring case and accents.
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

// The landing's countdown: ticks once a second (once a minute with reduced motion), reloads once at zero.
const cd = document.querySelector("[data-countdown]");
if (cd) {
  const end = Date.parse(cd.dataset.countdown);
  const slow = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const u = Object.fromEntries([...cd.querySelectorAll("[data-u]")].map((b) => [b.dataset.u, b]));
  if (slow) cd.querySelector(".cd-s").hidden = true;
  const tick = () => {
    const n = Math.max(0, Math.floor((end - Date.now()) / 1000));
    u.d.textContent = Math.floor(n / 86400);
    u.h.textContent = Math.floor((n % 86400) / 3600);
    u.m.textContent = Math.floor((n % 3600) / 60);
    u.s.textContent = n % 60;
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
