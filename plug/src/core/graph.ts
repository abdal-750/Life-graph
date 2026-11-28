import { UNSORTED_COLOR, type NoteMeta, type NoteType, type Settings } from "./meta";

export interface PageInfo { name: string; meta: NoteMeta }
export interface LinkInfo { from: string; to: string }
export interface GraphOptions { areas?: string[]; types?: NoteType[]; cap: number }
export interface GraphNode { id: string; area: string | null; color: string; degree: number; type: NoteType; unknownArea: boolean }
export interface GraphData { nodes: GraphNode[]; links: { source: string; target: string }[]; hidden: number; unknownAreas: number }

export const UNSORTED = "Unsorted";
/** Filter key for notes whose area is not on the Life Areas page (renamed or deleted area). */
export const UNKNOWN_AREA = "Unknown area";

/** Pages + links → graph nodes/edges, filtered by area/type and capped to the most-linked pages. */
export function buildGraph(pages: PageInfo[], links: LinkInfo[], settings: Settings, opts: GraphOptions): GraphData {
  const colors = new Map(settings.areas.map((a) => [a.name, a.color]));
  const areaFilter = opts.areas && opts.areas.length > 0 ? new Set(opts.areas) : null;
  const typeFilter = opts.types && opts.types.length > 0 ? new Set(opts.types) : null;

  const shown = new Map<string, PageInfo>();
  for (const page of pages) {
    const area = page.meta.area;
    const areaKey = area === undefined ? UNSORTED : colors.has(area) ? area : UNKNOWN_AREA;
    if (areaFilter && !areaFilter.has(areaKey)) continue;
    if (typeFilter && !typeFilter.has(page.meta.type)) continue;
    shown.set(page.name, page);
  }

  // Undirected, deduplicated edges between shown pages.
  const edges = new Map<string, [string, string]>();
  const neighbours = new Map<string, Set<string>>();
  for (const { from, to } of links) {
    if (from === to || !shown.has(from) || !shown.has(to)) continue;
    const [a, b] = from < to ? [from, to] : [to, from];
    const key = `${a}\u0000${b}`;
    if (edges.has(key)) continue;
    edges.set(key, [from, to]);
    for (const [x, y] of [[a, b], [b, a]]) {
      if (!neighbours.has(x)) neighbours.set(x, new Set());
      neighbours.get(x)!.add(y);
    }
  }
  const degree = (id: string) => neighbours.get(id)?.size ?? 0;

  const ranked = [...shown.keys()].sort((x, y) => degree(y) - degree(x) || (x < y ? -1 : x > y ? 1 : 0));
  const cap = Math.max(0, opts.cap);
  const kept = new Set(ranked.slice(0, cap));

  const nodes: GraphNode[] = ranked.slice(0, cap).map((id) => {
    const meta = shown.get(id)!.meta;
    const area = meta.area ?? null;
    const known = area !== null && colors.has(area);
    return { id, area, color: known ? colors.get(area!)! : UNSORTED_COLOR, degree: degree(id), type: meta.type, unknownArea: area !== null && !known };
  });
  const graphLinks = [...edges.values()]
    .filter(([s, t]) => kept.has(s) && kept.has(t))
    .map(([source, target]) => ({ source, target }));
  return { nodes, links: graphLinks, hidden: shown.size - kept.size, unknownAreas: nodes.filter((n) => n.unknownArea).length };
}
