// The nominee picker's search: hides the rows whose login or name don't hold what is typed.
const q = document.getElementById("q");
if (q) {
  const rows = [...document.querySelectorAll(".picker label")];
  const none = document.getElementById("none");
  q.addEventListener("input", () => {
    const v = q.value.trim().toLowerCase();
    let shown = 0;
    for (const r of rows) {
      const hit = !v || r.dataset.k.includes(v);
      r.hidden = !hit;
      shown += hit;
    }
    if (none) none.hidden = shown > 0;
  });
}
