import { describe, it, expect } from "vitest";
import { buildGraph, UNKNOWN_AREA, type PageInfo, type LinkInfo } from "./graph";
import { DEFAULT_SETTINGS, type NoteMeta } from "./meta";

const m = (area?: string, type: NoteMeta["type"] = "note"): NoteMeta => ({ type, private: false, ...(area ? { area } : {}) });
const p = (name: string, area?: string, type?: NoteMeta["type"]): PageInfo => ({ name, meta: m(area, type) });
const S = DEFAULT_SETTINGS;
const node = (g: ReturnType<typeof buildGraph>, id: string) => g.nodes.find((n) => n.id === id)!;

describe("buildGraph", () => {
  it("colors by area", () => {
    const g = buildGraph([p("A", "Work")], [], S, { cap: 500 });
    expect(node(g, "A")).toMatchObject({ area: "Work", color: "#1565c0", unknownArea: false, degree: 0, type: "note" });
  });
  it("unsorted is grey", () => {
    expect(node(buildGraph([p("A")], [], S, { cap: 500 }), "A")).toMatchObject({ area: null, color: "#9e9e9e", unknownArea: false });
  });
  it("unknown area is grey and kept", () => {
    const g = buildGraph([p("A", "Gardening")], [], S, { cap: 500 });
    expect(node(g, "A")).toMatchObject({ area: "Gardening", color: "#9e9e9e", unknownArea: true });
  });
  it("drops dangling self and duplicate links", () => {
    const links: LinkInfo[] = [
      { from: "A", to: "Missing" }, { from: "A", to: "A" },
      { from: "A", to: "B" }, { from: "A", to: "B" }, { from: "B", to: "A" },
    ];
    const g = buildGraph([p("A"), p("B")], links, S, { cap: 500 });
    expect(g.links).toEqual([{ source: "A", target: "B" }]);
    expect(g.nodes.map((n) => n.id).sort()).toEqual(["A", "B"]);
  });
  it("degree counts unique neighbours", () => {
    const g = buildGraph([p("A"), p("B"), p("C")], [{ from: "A", to: "B" }, { from: "B", to: "A" }, { from: "C", to: "A" }], S, { cap: 500 });
    expect(node(g, "A").degree).toBe(2);
    expect(node(g, "B").degree).toBe(1);
  });
  it("filters by area including Unsorted", () => {
    const pages = [p("A", "Work"), p("B", "Health"), p("C")];
    expect(buildGraph(pages, [], S, { cap: 500, areas: ["Work"] }).nodes.map((n) => n.id)).toEqual(["A"]);
    expect(buildGraph(pages, [], S, { cap: 500, areas: ["Work", "Unsorted"] }).nodes.map((n) => n.id).sort()).toEqual(["A", "C"]);
  });
  it("filters by type", () => {
    const g = buildGraph([p("A", undefined, "project"), p("B")], [], S, { cap: 500, types: ["project"] });
    expect(g.nodes.map((n) => n.id)).toEqual(["A"]);
  });
  it("cap keeps most linked", () => {
    const pages = Array.from({ length: 600 }, (_, i) => p(`P${String(i).padStart(3, "0")}`));
    const links: LinkInfo[] = [];
    for (let i = 0; i < 100; i++) links.push({ from: `P${String(i).padStart(3, "0")}`, to: "P599" });
    const g = buildGraph(pages, links, S, { cap: 500 });
    expect(g.nodes.length).toBe(500);
    expect(g.hidden).toBe(100);
    const ids = new Set(g.nodes.map((n) => n.id));
    expect(ids.has("P599")).toBe(true);
    for (let i = 0; i < 100; i++) expect(ids.has(`P${String(i).padStart(3, "0")}`)).toBe(true);
    // ties broken by name: of the 499 unlinked pages, the alphabetically first 399 are kept
    expect(ids.has("P100")).toBe(true);
    expect(ids.has("P498")).toBe(true);
    expect(ids.has("P499")).toBe(false);
  });
  it("links to hidden nodes are removed", () => {
    const g = buildGraph([p("A"), p("B"), p("C")], [{ from: "A", to: "B" }, { from: "A", to: "C" }, { from: "B", to: "C" }], S, { cap: 500, areas: ["Work"] });
    expect(g.links).toEqual([]);
    const capped = buildGraph([p("A"), p("B"), p("Z")], [{ from: "A", to: "B" }, { from: "B", to: "Z" }, { from: "A", to: "Z" }], S, { cap: 2 });
    for (const l of capped.links) expect(capped.nodes.some((n) => n.id === l.source) && capped.nodes.some((n) => n.id === l.target)).toBe(true);
    expect(capped.hidden).toBe(1);
  });
  it("arabic page names", () => {
    const g = buildGraph([p("مشروع/خطة", "Work"), p("ملاحظة")], [{ from: "ملاحظة", to: "مشروع/خطة" }], S, { cap: 500 });
    expect(g.links).toEqual([{ source: "ملاحظة", target: "مشروع/خطة" }]);
  });
  it("unknown areas can be filtered to and are counted", () => {
    const g = buildGraph([p("A", "Gardening"), p("B", "Work"), p("C")], [], S, { cap: 500, areas: [UNKNOWN_AREA] });
    expect(g.nodes.map((n) => n.id)).toEqual(["A"]);
    expect(buildGraph([p("A", "Gardening"), p("B", "Old")], [], S, { cap: 500 }).unknownAreas).toBe(2);
  });
});
