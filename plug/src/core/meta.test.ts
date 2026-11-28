import { describe, it, expect } from "vitest";
import { parseNoteMeta, splitFrontmatter, parseSettings, setArea, setSuggestedArea, setType, UNSORTED_COLOR } from "./meta";

describe("meta", () => {
  it("parseNoteMeta reads all fields", () => {
    expect(parseNoteMeta({ type: "project", area: "Work", suggested_area: "Money", private: true }))
      .toEqual({ type: "project", area: "Work", suggestedArea: "Money", private: true });
  });
  it("parseNoteMeta tolerates broken yaml", () => {
    const r = splitFrontmatter("---\na: [\n---\nbody");
    expect(r.ok).toBe(false);
    expect(r.body).toContain("body");
    expect(parseNoteMeta({})).toEqual({ type: "note", private: false });
    expect(parseNoteMeta(null)).toEqual({ type: "note", private: false });
    expect(parseNoteMeta({ type: "banana", area: 5 })).toEqual({ type: "note", private: false });
  });
  it("splitFrontmatter on a page without frontmatter", () => {
    expect(splitFrontmatter("just text")).toEqual({ data: {}, body: "just text", ok: true });
  });
  it("parseSettings defaults", () => {
    const s = parseSettings("");
    expect(s.areas.map((a) => a.name)).toEqual(["Health", "Work", "Money", "Relationships", "Learning", "Home", "Fun"]);
    expect(s.areas[0].color).toBe("#2e7d32");
    expect(s.autoAccept).toBe(false);
    expect(s.nodeCap).toBe(500);
    expect(UNSORTED_COLOR).toBe("#9e9e9e");
  });
  it("parseSettings reads the Life Areas page", () => {
    const s = parseSettings("---\nlifegraph:\n  auto_accept: true\n  node_cap: 50\n  areas:\n    - {name: Faith, color: \"#000000\"}\n---\n# Life Areas\n");
    expect(s).toEqual({ areas: [{ name: "Faith", color: "#000000" }], autoAccept: true, nodeCap: 50 });
  });
  it("setArea adds frontmatter to a page without it", () => {
    expect(setArea("hello\n", "Work")).toBe("---\narea: Work\n---\nhello\n");
  });
  it("setArea removes suggested_area and keeps other keys and body", () => {
    const out = setArea("---\ntype: project\nsuggested_area: Money\ntags: x\n---\n# Body\n\ntext", "Work");
    expect(out).toBe("---\ntype: project\ntags: x\narea: Work\n---\n# Body\n\ntext");
  });
  it("setArea replaces an existing area in place", () => {
    expect(setArea("---\narea: Fun\ntype: note\n---\nx", "Home")).toBe("---\narea: Home\ntype: note\n---\nx");
  });
  it("setArea keeps arabic body intact", () => {
    const body = "# خطة\nمرحبا [[صفحة أخرى]]\n";
    expect(setArea(body, "Work")).toBe("---\narea: Work\n---\n" + body);
  });
  it("setSuggestedArea writes suggested_area", () => {
    expect(setSuggestedArea("---\ntype: note\n---\nx", "Fun")).toBe("---\ntype: note\nsuggested_area: Fun\n---\nx");
  });
  it("setType sets type and keeps the template body", () => {
    expect(setType("---\ntags: x\n---\n## Goal\n", "project")).toBe("---\ntags: x\ntype: project\n---\n## Goal\n");
    expect(setType("", "person")).toBe("---\ntype: person\n---\n");
  });
  it("setArea fills an empty frontmatter block instead of adding a second one", () => {
    expect(setArea("---\n---\nbody\n", "Work")).toBe("---\narea: Work\n---\nbody\n");
    expect(splitFrontmatter("---\n---\nbody")).toEqual({ data: {}, body: "body", ok: true });
  });
});
