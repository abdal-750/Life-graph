import { editor, index, space } from "@silverbulletmd/silverbullet/syscalls";
import { parseNoteMeta, parseSettings } from "../core/meta";
import { findConflicts } from "../core/conflicts";
import type { LinkInfo, PageInfo } from "../core/graph";
import { GRAPH3D_HTML } from "../ui/graph3d.html.ts";
import { GRAPH3D_SCRIPT } from "../ui/generated/graph3d.script.ts";

export const LIFE_AREAS_PAGE = "Life Areas";

export async function loadSettings() {
  try {
    return parseSettings(await space.readPage(LIFE_AREAS_PAGE));
  } catch {
    return parseSettings("");
  }
}

/** Content pages (not Library/) with their frontmatter, and the links between them. */
export async function loadPagesAndLinks(): Promise<{ pages: PageInfo[]; links: LinkInfo[] }> {
  const pageObjs = await index.queryLuaObjects<any>("page", {});
  const pages: PageInfo[] = pageObjs
    .filter((p) => typeof p.name === "string" && !p.name.startsWith("Library/") && findConflicts([`${p.name}.md`]).length === 0)
    .map((p) => ({ name: p.name, meta: parseNoteMeta(p) }));
  const linkObjs = await index.queryLuaObjects<any>("link", {});
  const links: LinkInfo[] = linkObjs
    .filter((l) => typeof l.page === "string" && typeof l.toPage === "string")
    .map((l) => ({ from: l.page, to: l.toPage }));
  return { pages, links };
}

export async function open3DGraph() {
  const [{ pages, links }, settings] = await Promise.all([loadPagesAndLinks(), loadSettings()]);
  console.log(`[lifegraph] 3D graph: ${pages.length} pages, ${links.length} links`);
  const input = JSON.stringify({ pages, links, settings });
  await editor.showPanel("modal", 1, GRAPH3D_HTML, `window.__LG_INPUT = ${input};\n${GRAPH3D_SCRIPT}`);
}
