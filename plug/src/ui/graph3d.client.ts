// Runs inside SilverBullet's panel iframe. Bundled (with 3d-force-graph) into one script string.
import ForceGraph3D from "3d-force-graph";
import { buildGraph, UNSORTED, UNKNOWN_AREA, type PageInfo, type LinkInfo, type GraphData } from "../core/graph";
import { NOTE_TYPES, type Settings, type NoteType } from "../core/meta";

declare const syscall: (name: string, ...args: unknown[]) => Promise<unknown>;
interface Input { pages: PageInfo[]; links: LinkInfo[]; settings: Settings }

const w = window as unknown as {
  __LG_INPUT: Input; __lgGraph: GraphData; __lgFocused: string | null; __lgOpen: (id: string) => Promise<void>;
};

function el<K extends keyof HTMLElementTagNameMap>(id: string): HTMLElementTagNameMap[K] {
  return document.getElementById(id) as HTMLElementTagNameMap[K];
}

function start() {
  const input = w.__LG_INPUT;
  const areaSel = el<"select">("lg-filter-area");
  const typeSel = el<"select">("lg-filter-type");
  const search = el<"input">("lg-search");
  const hidden = el<"span">("lg-hidden");
  const container = el<"div">("lg-graph");

  for (const name of [...input.settings.areas.map((a) => a.name), UNSORTED, UNKNOWN_AREA]) areaSel.add(new Option(name, name));
  for (const t of NOTE_TYPES) typeSel.add(new Option(t[0].toUpperCase() + t.slice(1), t));

  w.__lgFocused = null;
  w.__lgOpen = async (id: string) => {
    await syscall("editor.navigate", id);
    await syscall("editor.hidePanel", "modal");
  };

  const graph = new ForceGraph3D(container)
    .backgroundColor("#101418")
    .nodeId("id")
    .nodeLabel((n: any) => `${n.id}${n.area ? ` · ${n.area}` : ""}`)
    .nodeColor((n: any) => n.color)
    .nodeVal((n: any) => 1 + Math.log2(1 + n.degree))
    .linkColor(() => "rgba(200,200,200,0.35)")
    .onNodeClick((n: any) => w.__lgOpen(n.id));

  const resize = () => graph.width(container.clientWidth).height(container.clientHeight);
  new ResizeObserver(resize).observe(container);

  function render() {
    const areas = areaSel.value ? [areaSel.value] : undefined;
    const types = typeSel.value ? [typeSel.value as NoteType] : undefined;
    const data = buildGraph(input.pages, input.links, input.settings, { areas, types, cap: input.settings.nodeCap });
    w.__lgGraph = data;
    hidden.textContent = `${data.hidden} hidden (cap ${input.settings.nodeCap})` + (data.unknownAreas ? ` · ${data.unknownAreas} with unknown area` : "");
    // 3d-force-graph mutates the objects it gets, so give it copies.
    graph.graphData({ nodes: data.nodes.map((n) => ({ ...n })), links: data.links.map((l) => ({ ...l })) });
  }

  function focus(query: string) {
    const q = query.trim().toLowerCase();
    if (!q) return;
    const nodes = graph.graphData().nodes as any[];
    const hit = nodes.find((n) => n.id.toLowerCase() === q) ?? nodes.find((n) => n.id.toLowerCase().includes(q));
    if (!hit) return;
    w.__lgFocused = hit.id;
    const d = 80;
    const r = 1 + d / Math.hypot(hit.x || 1, hit.y || 1, hit.z || 1);
    graph.cameraPosition({ x: (hit.x || 1) * r, y: (hit.y || 1) * r, z: (hit.z || 1) * r }, hit, 1000);
  }

  areaSel.addEventListener("change", render);
  typeSel.addEventListener("change", render);
  search.addEventListener("keydown", (e) => { if (e.key === "Enter") focus(search.value); });
  resize();
  render();
}

start();
