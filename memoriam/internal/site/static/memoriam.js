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
  const stage = document.getElementById("stage");
  const pick = document.getElementById("pick");
  const count = document.getElementById("count");
  const pause = document.getElementById("pause");
  const fmt = new Intl.DateTimeFormat("es", { month: "long", year: "numeric", timeZone: "UTC" });
  const short = new Intl.DateTimeFormat("es", { month: "short", year: "numeric", timeZone: "UTC" });
  const month = (d) => fmt.format(new Date(d + "T12:00:00Z"));
  const now = new Date(document.body.dataset.now + "T12:00:00Z");
  const yearAgo = new Date(now);
  yearAgo.setUTCFullYear(now.getUTCFullYear() - 1);
  const since = yearAgo.toISOString().slice(0, 10);

  // the selector: the last 12 months (default), everyone, then each kickoff by month, newest first
  const kicks = new Map();
  for (const p of people) if (p.kickoff) kicks.set(p.kickoff.slice(0, 7), (kicks.get(p.kickoff.slice(0, 7)) || 0) + 1);
  const opt = (value, label) => Object.assign(document.createElement("option"), { value, textContent: label });
  const lastN = people.filter((p) => p.fell >= since).length;
  pick.append(opt("last", `Últimos 12 meses (${lastN})`), opt("all", `Desde el inicio (${people.length})`));
  const group = Object.assign(document.createElement("optgroup"), { label: "Por kickoff" });
  for (const m of [...kicks.keys()].sort().reverse()) group.append(opt(m, `Kickoff ${month(m + "-01")} (${kicks.get(m)})`));
  pick.append(group);

  const chosen = () => {
    const v = pick.value;
    if (v === "last") return people.filter((p) => p.fell >= since);
    if (v === "all") return people;
    return people.filter((p) => p.kickoff.startsWith(v));
  };

  let y = 0, last = 0, paused = false, drag = null, faces = [], next = 0;
  const speed = 34; // px a second along the crawl

  const el = (tag, cls, text) => Object.assign(document.createElement(tag), { className: cls, textContent: text ?? "" });
  const build = () => {
    const list = chosen();
    const label = pick.selectedOptions[0].textContent.replace(/ \(\d+\)$/, "");
    count.textContent = `${list.length} ${list.length === 1 ? "persona" : "personas"}`;
    const open = el("div", "opening");
    open.append(el("p", "episode", label), el("h2", "title", "In memoriam"),
      el("p", "text", list.length
        ? "Cruzaron el horizonte de sucesos de 42 Madrid. Entre exámenes, evaluaciones y noches de Norminette, el blackhole se los llevó antes de acabar el Common Core. Estos créditos son para ellos."
        : "Nadie en esta selección. El blackhole no se ha llevado a nadie aquí… todavía."));
    const rows = list.map((p) => {
      const w = el("div", "who");
      const face = el("span", "face none", "✦");
      face.setAttribute("aria-hidden", "true");
      face.dataset.login = p.login;
      w.append(face, el("span", "n", p.name || p.login), el("span", "l", p.login),
        el("span", "d", `Kickoff ${short.format(new Date(p.kickoff + "T12:00:00Z"))} · cayó ${short.format(new Date(p.fell + "T12:00:00Z"))}`));
      return w;
    });
    crawl.replaceChildren(open, ...rows, el("p", "end", "Que la Norminette os acompañe."));
    faces = [...crawl.querySelectorAll(".face")].map((f) => ({ f, top: f.parentElement.offsetTop }));
    next = 0;
    y = 0;
  };

  // photos load as the crawl reaches them, in order (the server reads each from 42 once, two a second at most)
  const load = () => {
    const reach = y + stage.clientHeight * 2.5;
    while (next < faces.length && faces[next].top < reach) {
      const { f } = faces[next++];
      const img = new Image();
      img.className = "face";
      img.alt = "";
      img.decoding = "async";
      img.onload = () => f.replaceWith(img);
      img.src = "/photo/" + encodeURIComponent(f.dataset.login);
    }
  };

  const end = () => crawl.offsetHeight + stage.clientHeight * 1.6;
  const place = () => {
    y = Math.max(-stage.clientHeight * 0.2, Math.min(y, end()));
    crawl.style.transform = `translateY(${-y}px)`;
    load();
  };
  const tick = (t) => {
    const dt = last ? Math.min((t - last) / 1000, 0.1) : 0;
    last = t;
    if (!paused && !drag && !still && !document.body.classList.contains("intro")) {
      y += speed * dt;
      if (y >= end()) y = 0; // and again from the top
    }
    place();
    requestAnimationFrame(tick);
  };

  const setPaused = (v) => { paused = v; pause.setAttribute("aria-pressed", v); pause.textContent = v ? "Seguir" : "Pausa"; };
  pause.addEventListener("click", () => setPaused(!paused));
  document.getElementById("again").addEventListener("click", () => { y = 0; place(); });
  pick.addEventListener("change", () => { build(); place(); stage.focus(); });

  // drag up to go on, down to go back (the tilt makes a pixel on screen worth more along the crawl)
  stage.addEventListener("pointerdown", (e) => { drag = { y: e.clientY, id: e.pointerId }; stage.setPointerCapture(e.pointerId); stage.classList.add("drag"); });
  stage.addEventListener("pointermove", (e) => {
    if (!drag || e.pointerId !== drag.id) return;
    y -= (e.clientY - drag.y) * (still ? 1 : 2.2);
    drag.y = e.clientY;
    place();
  });
  const up = () => { drag = null; stage.classList.remove("drag"); };
  stage.addEventListener("pointerup", up);
  stage.addEventListener("pointercancel", up);
  stage.addEventListener("wheel", (e) => { e.preventDefault(); y += e.deltaY * (still ? 1 : 1.6); place(); }, { passive: false });
  addEventListener("keydown", (e) => {
    if (e.target === pick) return;
    if (e.key === "ArrowDown" || e.key === "PageDown") y += e.key === "PageDown" ? stage.clientHeight : 80;
    else if (e.key === "ArrowUp" || e.key === "PageUp") y -= e.key === "PageUp" ? stage.clientHeight : 80;
    else if (e.key === " " && e.target.tagName !== "BUTTON") setPaused(!paused);
    else return;
    e.preventDefault();
    place();
  });
  addEventListener("resize", () => { faces.forEach((x) => (x.top = x.f.parentElement.offsetTop)); place(); });

  build();
  if (!still) {
    document.body.classList.add("intro");
    setTimeout(() => document.body.classList.remove("intro"), 4600);
  } else {
    y = stage.clientHeight * 0.85; // no crawl: the start already on screen
  }
  requestAnimationFrame(tick);
}
