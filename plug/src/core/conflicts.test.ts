import { describe, it, expect } from "vitest";
import { findConflicts, resolutionOps, conflictCount } from "./conflicts";

describe("conflicts", () => {
  it("finds a syncthing conflict", () => {
    expect(findConflicts(["Note.md", "Note.sync-conflict-20261128-101500-ABCDEFG.md"])).toEqual([
      { original: "Note.md", copy: "Note.sync-conflict-20261128-101500-ABCDEFG.md", date: "20261128", time: "101500", device: "ABCDEFG" },
    ]);
  });
  it("ignores normal files that contain sync-conflict elsewhere in the name", () => {
    expect(findConflicts(["sync-conflict notes.md", "About sync-conflict-x.md", "Note.sync-conflict-2026-ABC.md", "pic.sync-conflict-20261128-101500-ABCDEFG.png"])).toEqual([]);
  });
  it("parses arabic conflict name", () => {
    expect(findConflicts(["مذكرة.sync-conflict-20261128-101500-ABCDEFG.md"])[0]).toMatchObject({ original: "مذكرة.md", device: "ABCDEFG" });
  });
  it("parses names in folders", () => {
    expect(findConflicts(["Journal/2026-11-28.sync-conflict-20261128-101500-ZZZZZZZ.md"])[0])
      .toMatchObject({ original: "Journal/2026-11-28.md", date: "20261128", device: "ZZZZZZZ" });
  });
  const c = { original: "Note.md", copy: "Note.sync-conflict-20261128-101500-ABCDEFG.md", date: "20261128", time: "101500", device: "ABCDEFG" };
  const both = new Set(["Note.md", c.copy]);
  it("keep-original deletes only the copy", () => {
    expect(resolutionOps(c, "keep-original", "other", both)).toEqual({ delete: [c.copy] });
  });
  it("keep-copy writes the copy over the original and deletes the copy", () => {
    expect(resolutionOps(c, "keep-copy", "other", both)).toEqual({ write: { path: "Note.md", text: "other" }, delete: [c.copy] });
  });
  it("keep-both keeps the copy under a readable name", () => {
    expect(resolutionOps(c, "keep-both", "other", both)).toEqual({ write: { path: "Note (conflict 20261128-101500 ABCDEFG).md", text: "other" }, delete: [c.copy] });
  });
  it("keep-both never overwrites an existing page", () => {
    const taken = new Set([...both, "Note (conflict 20261128-101500 ABCDEFG).md", "Note (conflict 20261128-101500 ABCDEFG) 2.md"]);
    expect(resolutionOps(c, "keep-both", "other", taken).write!.path).toBe("Note (conflict 20261128-101500 ABCDEFG) 3.md");
  });
  it("keep-original refuses when the original is gone (would delete the only version)", () => {
    expect(() => resolutionOps(c, "keep-original", "other", new Set([c.copy]))).toThrow();
  });
  it("never deletes the original", () => {
    for (const r of ["keep-original", "keep-copy", "keep-both"] as const) expect(resolutionOps(c, r, "x", both).delete ?? []).not.toContain("Note.md");
  });
  it("conflictCount counts conflicts", () => {
    expect(conflictCount(["a.md", "a.sync-conflict-20261128-101500-ABCDEFG.md", "b.sync-conflict-20261129-101500-ABCDEFG.md"])).toBe(2);
  });
});
