export interface Conflict { original: string; copy: string; date: string; time: string; device: string }
export type Resolution = "keep-original" | "keep-copy" | "keep-both";

// Syncthing names a conflicting copy <name>.sync-conflict-<YYYYMMDD>-<HHMMSS>-<first 7 chars of device id>.<ext>
const CONFLICT = /^(.*)\.sync-conflict-(\d{8})-(\d{6})-([A-Z0-9]{7})\.md$/;

export function findConflicts(paths: string[]): Conflict[] {
  const out: Conflict[] = [];
  for (const copy of paths) {
    const m = CONFLICT.exec(copy);
    if (m && m[1] !== "") out.push({ original: `${m[1]}.md`, copy, date: m[2], time: m[3], device: m[4] });
  }
  return out;
}

export function conflictCount(paths: string[]): number {
  return findConflicts(paths).length;
}

/**
 * The file operations for one resolution. `existing` is every path in the space right now.
 * Never deletes the original; never overwrites a page other than the original; refuses to delete the copy
 * when the original is gone (it would be the only version left).
 */
export function resolutionOps(c: Conflict, r: Resolution, copyText: string, existing: Set<string>): { write?: { path: string; text: string }; delete?: string[] } {
  switch (r) {
    case "keep-original":
      if (!existing.has(c.original)) throw new Error("The original note is gone; keep the other version instead.");
      return { delete: [c.copy] };
    case "keep-copy":
      return { write: { path: c.original, text: copyText }, delete: [c.copy] };
    case "keep-both": {
      const base = `${c.original.slice(0, -3)} (conflict ${c.date}-${c.time} ${c.device})`;
      let path = `${base}.md`;
      for (let n = 2; existing.has(path); n++) path = `${base} ${n}.md`;
      return { write: { path, text: copyText }, delete: [c.copy] };
    }
  }
}
