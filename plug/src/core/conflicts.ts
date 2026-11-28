export interface Conflict { original: string; copy: string; date: string; device: string }
export type Resolution = "keep-original" | "keep-copy" | "keep-both";

// Syncthing names a conflicting copy <name>.sync-conflict-<YYYYMMDD>-<HHMMSS>-<first 7 chars of device id>.<ext>
const CONFLICT = /^(.*)\.sync-conflict-(\d{8})-(\d{6})-([A-Z0-9]{7})\.md$/;

export function findConflicts(paths: string[]): Conflict[] {
  const out: Conflict[] = [];
  for (const copy of paths) {
    const m = CONFLICT.exec(copy);
    if (m && m[1] !== "") out.push({ original: `${m[1]}.md`, copy, date: m[2], device: m[4] });
  }
  return out;
}

export function conflictCount(paths: string[]): number {
  return findConflicts(paths).length;
}

export function resolutionOps(c: Conflict, r: Resolution, copyText: string): { write?: { path: string; text: string }; delete?: string[] } {
  switch (r) {
    case "keep-original":
      return { delete: [c.copy] };
    case "keep-copy":
      return { write: { path: c.original, text: copyText }, delete: [c.copy] };
    case "keep-both":
      return { write: { path: `${c.original.slice(0, -3)} (conflict ${c.date} ${c.device}).md`, text: copyText }, delete: [c.copy] };
  }
}
