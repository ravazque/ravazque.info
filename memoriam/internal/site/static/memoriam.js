"use strict";
// memoriam: a starfield on every page; on the signed-in page, the opening crawl of who the black hole took.

const still = matchMedia("(prefers-reduced-motion: reduce)").matches;

for (const c of document.querySelectorAll("canvas.stars")) {
  const draw = () => {
    const d = devicePixelRatio || 1;
    c.width = innerWidth * d;
    c.height = innerHeight * d;
    const g = c.getContext("2d");
    let seed = 42; // the same sky on every visit
    const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
    for (let i = 0; i < (innerWidth * innerHeight) / 2600; i++) {
      g.fillStyle = `rgba(255,255,255,${0.25 + rnd() * 0.75})`;
      g.fillRect(rnd() * c.width, rnd() * c.height, (rnd() < 0.08 ? 2 : 1) * d, (rnd() < 0.08 ? 2 : 1) * d);
    }
  };
  draw();
  addEventListener("resize", draw);
}

const crawl = document.getElementById("crawl");
if (crawl) {
  const people = JSON.parse(document.getElementById("data").textContent || "[]") || [];
  const T = JSON.parse(document.getElementById("texts").textContent || "{}");
  const lang = document.documentElement.lang;
  const stage = document.getElementById("stage");
  const pick = document.getElementById("pick");
  const find = document.getElementById("find");
  const speedIn = document.getElementById("speed");
  const count = document.getElementById("count");
  const pause = document.getElementById("pause");
  const fmt = new Intl.DateTimeFormat(lang, { month: "long", year: "numeric", timeZone: "UTC" });
  const short = new Intl.DateTimeFormat(lang, { month: "short", year: "numeric", timeZone: "UTC" });
  const at = (d) => new Date(d + "T12:00:00Z");
  const now = at(document.body.dataset.now);
  const yearAgo = new Date(now);
  yearAgo.setUTCFullYear(now.getUTCFullYear() - 1);
  const since = yearAgo.toISOString().slice(0, 10);
  const fold = (x) => x.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase();
  for (const p of people) p.k = fold(p.name + " " + p.login);

  // the selector: the last 12 months (default), everyone, then each kickoff by month, newest first
  const kicks = new Map();
  for (const p of people) if (p.kickoff) kicks.set(p.kickoff.slice(0, 7), (kicks.get(p.kickoff.slice(0, 7)) || 0) + 1);
  const opt = (value, label) => Object.assign(document.createElement("option"), { value, textContent: label });
  pick.append(opt("last", `${T.last} (${people.filter((p) => p.fell >= since).length})`), opt("all", `${T.all} (${people.length})`));
  const group = Object.assign(document.createElement("optgroup"), { label: T.by });
  for (const m of [...kicks.keys()].sort().reverse()) group.append(opt(m, `${T.kickoff} ${fmt.format(at(m + "-01"))} (${kicks.get(m)})`));
  pick.append(group);

  // a search looks through everyone, whatever the selector says
  const chosen = () => {
    const q = fold(find.value.trim());
    if (q) return people.filter((p) => p.k.includes(q));
    const v = pick.value;
    if (v === "last") return people.filter((p) => p.fell >= since);
    if (v === "all") return people;
    return people.filter((p) => p.kickoff.startsWith(v));
  };

  // motion: y = how far the crawl has gone (px); auto speed from the slider (kept), plus a push from drag and wheel
  // that eases out, so it glides instead of jumping
  let y = 0, push = 0, last = 0, paused = false, drag = null, faces = [], next = 0, endY = 0;
  // the slider (0-100) on a curve: fine steps when slow, up to 600 px a second
  const pxs = (v) => Math.round(600 * (v / 100) ** 2);
  let saved = +(localStorage.getItem("memoriam-speed-v") ?? 26);
  speedIn.value = saved;
  const fill = () => speedIn.style.setProperty("--v", `${speedIn.value}%`); // the track's filled part (Chrome has no ::range-progress)
  fill(); speedIn.addEventListener("input", fill);
  let speed = pxs(saved);
  speedIn.addEventListener("input", () => { speed = pxs(+speedIn.value); try { localStorage.setItem("memoriam-speed-v", speedIn.value); } catch {} });

  const el = (tag, cls, text) => Object.assign(document.createElement(tag), { className: cls, textContent: text ?? "" });
  const build = () => {
    const list = chosen();
    const q = find.value.trim();
    const label = q ? `${T.found}: ${q}` : pick.selectedOptions[0].textContent.replace(/ \(\d+\)$/, "");
    count.textContent = `${list.length} ${list.length === 1 ? T.person : T.people}`;
    const open = el("div", "opening");
    open.append(el("p", "episode", label), el("h2", "title", "In memoriam"));
    if (q) document.body.classList.remove("intro");
    if (!q || !list.length) open.append(el("p", "text", list.length ? T.text : T.none));
    const grid = el("div", "grid");
    for (const p of list) {
      const w = el("div", "who");
      const face = el("span", "face none", "✦");
      face.setAttribute("aria-hidden", "true");
      face.dataset.login = p.login;
      const d = el("span", "d");
      d.append(el("span", "", `${T.kickoff} ${short.format(at(p.kickoff))}`), el("span", "", `${T.fell} ${short.format(at(p.fell))}`));
      w.append(face, el("span", "n", p.name || p.login), el("span", "l", p.login), d);
      grid.append(w);
    }
    crawl.replaceChildren(open, grid, el("p", "end", T.end));
    measure();
    next = 0;
    y = q ? grid.offsetTop + stage.clientHeight * 0.6 : 0; // a search starts with its people already on screen
    push = 0;
  };
  const measure = () => {
    faces = [...crawl.querySelectorAll(".face")].map((f) => ({ f, top: f.parentElement.offsetTop }));
    endY = crawl.offsetHeight + stage.clientHeight * 1.4;
  };

  // photos: the server keeps them all (read with the list); the page asks a little ahead of the crawl
  const load = () => {
    const reach = y + stage.clientHeight * 3;
    while (next < faces.length && faces[next].top < reach) {
      const { f } = faces[next++];
      const img = new Image();
      img.className = "face";
      img.alt = "";
      img.decoding = "async";
      img.width = img.height = 112;
      img.onload = () => f.replaceWith(img);
      img.src = "/photo/" + encodeURIComponent(f.dataset.login);
    }
  };

  const clamp = () => { y = Math.max(-stage.clientHeight * 0.2, Math.min(y, endY)); };
  let shown = NaN;
  const place = () => {
    clamp();
    const r = Math.round(y * 2) / 2; // half pixels: no needless repaints
    if (r !== shown) { crawl.style.transform = `translate3d(0, ${-r}px, 0)`; shown = r; }
    load();
  };
  const tick = (t) => {
    const dt = last ? Math.min((t - last) / 1000, 0.05) : 0;
    last = t;
    if (!drag) {
      y += push * dt;
      push *= Math.exp(-dt * 3.2); // the push fades in about a second
      if (Math.abs(push) < 1) push = 0;
      if (!paused && !still && !document.body.classList.contains("intro")) y += speed * dt;
      if (y >= endY) y = 0; // and again from the top
    }
    place();
    requestAnimationFrame(tick);
  };

  const setPaused = (v) => { paused = v; pause.setAttribute("aria-pressed", v); pause.querySelector("span").textContent = v ? T.continue : T.pause; };
  pause.addEventListener("click", () => setPaused(!paused));
  document.getElementById("again").addEventListener("click", () => { y = 0; push = 0; });
  pick.addEventListener("change", () => { find.value = ""; build(); stage.focus(); });
  let typing;
  find.addEventListener("input", () => { clearTimeout(typing); typing = setTimeout(build, 180); });

  // drag up to go on, down to go back; let go and it glides on with the hand's speed
  const gain = still ? 1 : 1.8;
  stage.addEventListener("pointerdown", (e) => {
    drag = { y: e.clientY, id: e.pointerId, t: performance.now(), v: 0 };
    push = 0;
    stage.setPointerCapture(e.pointerId);
    stage.classList.add("drag");
  });
  stage.addEventListener("pointermove", (e) => {
    if (!drag || e.pointerId !== drag.id) return;
    const t = performance.now(), d = -(e.clientY - drag.y) * gain;
    y += d;
    drag.v = 0.7 * drag.v + 0.3 * (d / Math.max((t - drag.t) / 1000, 0.008));
    drag.y = e.clientY;
    drag.t = t;
  });
  const up = () => { if (drag) push = performance.now() - drag.t < 80 ? drag.v : 0; drag = null; stage.classList.remove("drag"); };
  stage.addEventListener("pointerup", up);
  stage.addEventListener("pointercancel", up);
  stage.addEventListener("wheel", (e) => { e.preventDefault(); push += e.deltaY * (e.deltaMode ? 40 : 1) * 2.4; }, { passive: false });
  addEventListener("keydown", (e) => {
    if (e.target === pick || e.target === find || e.target === speedIn) return;
    if (e.key === "ArrowDown") push += 420;
    else if (e.key === "ArrowUp") push -= 420;
    else if (e.key === "PageDown") push += stage.clientHeight * 3;
    else if (e.key === "PageUp") push -= stage.clientHeight * 3;
    else if (e.key === " " && e.target.tagName !== "BUTTON") setPaused(!paused);
    else return;
    e.preventDefault();
  });
  addEventListener("resize", measure);

  build();
  if (!still) {
    document.body.classList.add("intro");
    setTimeout(() => document.body.classList.remove("intro"), 4600);
  } else {
    y = stage.clientHeight * 0.85; // no crawl: the start already on screen
  }
  requestAnimationFrame(tick);
}
