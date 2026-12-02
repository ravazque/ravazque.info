// HTML built as text: every value goes through esc, markup only from these builders.
const ENT: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };

export const esc = (v: unknown): string => (v === null || v === undefined ? "" : String(v).replace(/[&<>"']/g, (c) => ENT[c]));

/** A tooltip and its native fallback (a blocked script still leaves the browser's own). */
export const tipAttr = (tip: string) => ` data-tip="${esc(tip)}" title="${esc(tip)}"`;

export const pct = (v: number, top: number) => (top ? `${((100 * v) / top).toFixed(2)}%` : "0%");

export const SAFE_COLOR = /^#[0-9a-fA-F]{3,8}$/;
export const safeColor = (c: unknown) => (typeof c === "string" && SAFE_COLOR.test(c) ? c : "var(--neutral)");

export const initials = (s: unknown) =>
  String(s || "?").split(/[\s._-]+/).filter(Boolean).map((w) => w[0]).join("").slice(0, 2).toUpperCase();

export const avatar = (p: { name?: string | null; login?: string; image?: string | null } | null | undefined) => {
  const x = p || {};
  const img = x.image ? `<img loading="lazy" src="${esc(x.image)}" alt="">` : "";
  return `<span class="avatar" data-i="${esc(initials(x.name || x.login))}" aria-hidden="true">${img}</span>`;
};

export const badge = (text: unknown, kind = "") => `<span class="badge${kind ? " " + kind : ""}">${esc(text)}</span>`;

export const ARROW = '<span class="arr">➜</span>';

// A title's key word, marked [[like this]] in the texts, shows in the accent so the eye finds the section at a glance
// (from the ui-friendly branch; few and careful, owner 2026-12-02): in the page's text it becomes <span class="kw">; in a
// tag (a tip, a label) the marks just go.
const MARK = /\[\[([^\]]+?)\]\]/g;
export const plain = (s: string) => s.replace(MARK, "$1");
// The text around a key word stays one piece: in a flex title each loose run would lose the spaces at its edges.
export const keywords = (html: string) =>
  html.split(/(<[^>]*>)/).map((part) => (part.startsWith("<") ? plain(part)
    : part.search(MARK) < 0 ? part : `<span class="kwt">${part.replace(MARK, '<span class="kw">$1</span>')}</span>`)).join("");
