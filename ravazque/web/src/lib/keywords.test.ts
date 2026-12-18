import { readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "vitest";
import en from "@data/i18n/en.json";
import es from "@data/i18n/es.json";
import { keywords, plain } from "./h";

test("a title's key words, marked [[like this]], take the accent in the text and leave no mark in attributes", () => {
  const html = `<section id="s" data-name="Who [[evaluated you]]"><h2>Who [[evaluated you]]</h2><p><b>14</b> [[evaluations]] <i data-tip="Done [[already]]"></i></p></section>`;
  // the text around a key word stays one piece (a flex title would drop the spaces at each loose run's edges: "Whoevaluated")
  expect(keywords(html)).toBe(`<section id="s" data-name="Who evaluated you"><h2><span class="kwt">Who <span class="kw">evaluated you</span></span></h2><p><b>14</b><span class="kwt"> <span class="kw">evaluations</span> </span><i data-tip="Done already"></i></p></section>`);
  expect(plain("Why attempts [[fail]]")).toBe("Why attempts fail");
  expect(keywords("<p>no mark</p>")).toBe("<p>no mark</p>");
});

// few and careful (owner, 2026-12-02): a marked text is a page's own (views/*.ts, drawn through keywords), never a
// component's, a widget's label or an <option>; one mark per text, in both languages
test("marked texts are only the pages' own, one mark each, in both languages", () => {
  const marked = (d: Record<string, unknown>) => Object.entries(d).filter(([, v]) => typeof v === "string" && v.includes("[[")).map(([k]) => k);
  const keysEn = marked(en as any), keysEs = marked(es as any);
  expect(keysEs.sort()).toEqual(keysEn.sort());
  const files = (dir: string): string[] => readdirSync(dir).flatMap((n) => { const p = join(dir, n); return statSync(p).isDirectory() ? files(p) : /\.(ts|vue)$/.test(n) && !n.endsWith(".test.ts") ? [p] : []; });
  const src = files("src").map((p) => [p, readFileSync(p, "utf8")] as const);
  const widgets = readFileSync("src/views/profile.ts", "utf8").split("export const WIDGETS")[1]?.split(";")[0] || "";
  for (const k of keysEn) {
    for (const [p, text] of src) if (text.includes(`"${k}"`)) expect(p, `${k} is used outside the pages`).toMatch(/src\/views\/[a-z]+\.ts$/);
    expect(widgets.includes(`"${k}"`), `${k} is a widget's label`).toBe(false);
    for (const d of [en, es] as any[]) expect((d[k].match(/\[\[/g) || []).length, `${k}: one mark`).toBe(1);
  }
});
