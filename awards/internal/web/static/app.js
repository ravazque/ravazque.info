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
