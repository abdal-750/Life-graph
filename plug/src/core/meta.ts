import { parseDocument, stringify, isMap } from "yaml";

export type NoteType = "journal" | "project" | "person" | "decision" | "note";
export const NOTE_TYPES: NoteType[] = ["journal", "project", "person", "decision", "note"];

export interface NoteMeta { type: NoteType; area?: string; suggestedArea?: string; private: boolean }
export interface Area { name: string; color: string }
export interface Settings { areas: Area[]; autoAccept: boolean; nodeCap: number }

export const UNSORTED_COLOR = "#9e9e9e";
export const DEFAULT_AREAS: Area[] = [
  { name: "Health", color: "#2e7d32" },
  { name: "Work", color: "#1565c0" },
  { name: "Money", color: "#f9a825" },
  { name: "Relationships", color: "#c2185b" },
  { name: "Learning", color: "#6a1b9a" },
  { name: "Home", color: "#6d4c41" },
  { name: "Fun", color: "#ef6c00" },
];
export const DEFAULT_SETTINGS: Settings = { areas: DEFAULT_AREAS, autoAccept: false, nodeCap: 500 };

const FM = /^---\r?\n(?:([\s\S]*?)\r?\n)?---(?:\r?\n|$)/;

function str(v: unknown): string | undefined {
  return typeof v === "string" && v.trim() !== "" ? v.trim() : undefined;
}

export function parseNoteMeta(frontmatter: unknown): NoteMeta {
  const f = (frontmatter && typeof frontmatter === "object" ? frontmatter : {}) as Record<string, unknown>;
  const type = NOTE_TYPES.includes(f.type as NoteType) ? (f.type as NoteType) : "note";
  const area = str(f.area);
  const suggestedArea = str(f.suggested_area);
  return { type, ...(area ? { area } : {}), ...(suggestedArea ? { suggestedArea } : {}), private: f.private === true };
}

export function splitFrontmatter(pageText: string): { data: Record<string, unknown>; body: string; ok: boolean } {
  const m = FM.exec(pageText);
  if (!m) return { data: {}, body: pageText, ok: true };
  const doc = parseDocument(m[1] ?? "");
  const body = pageText.slice(m[0].length);
  if (doc.errors.length > 0) return { data: {}, body, ok: false };
  const js = doc.toJS();
  return { data: js && typeof js === "object" && !Array.isArray(js) ? js : {}, body, ok: true };
}

export function parseSettings(lifeAreasPageText: string): Settings {
  const { data } = splitFrontmatter(lifeAreasPageText);
  const lg = (data.lifegraph ?? {}) as Record<string, unknown>;
  const areas = Array.isArray(lg.areas)
    ? (lg.areas as unknown[])
        .map((a) => a as Record<string, unknown>)
        .filter((a) => a && str(a.name))
        .map((a) => ({ name: str(a.name)!, color: str(a.color) ?? UNSORTED_COLOR }))
    : [];
  const cap = Number(lg.node_cap);
  return {
    areas: areas.length > 0 ? areas : DEFAULT_AREAS,
    autoAccept: lg.auto_accept === true,
    nodeCap: Number.isFinite(cap) && cap > 0 ? Math.floor(cap) : DEFAULT_SETTINGS.nodeCap,
  };
}

/** Edits frontmatter keys, keeping key order, comments and the body untouched. */
function editFrontmatter(pageText: string, edit: (doc: ReturnType<typeof parseDocument>) => void): string {
  const m = FM.exec(pageText);
  if (!m) {
    const doc = parseDocument("{}");
    edit(doc);
    const yaml = stringify(doc.toJS()).trimEnd();
    return `---\n${yaml}\n---\n${pageText}`;
  }
  const doc = parseDocument(m[1] ?? "");
  if (doc.errors.length > 0 || (doc.contents && !isMap(doc.contents))) {
    throw new Error("This page's frontmatter can't be read; fix it first.");
  }
  if (!doc.contents) doc.contents = doc.createNode({}) as never;
  edit(doc);
  const yaml = doc.toString().trimEnd();
  return `---\n${yaml}\n---\n${pageText.slice(m[0].length)}`;
}

export function setArea(pageText: string, area: string): string {
  return editFrontmatter(pageText, (doc) => {
    doc.delete("suggested_area");
    doc.set("area", area);
  });
}

export function setSuggestedArea(pageText: string, area: string): string {
  return editFrontmatter(pageText, (doc) => doc.set("suggested_area", area));
}

export function setType(pageText: string, type: NoteType): string {
  return editFrontmatter(pageText, (doc) => doc.set("type", type));
}
