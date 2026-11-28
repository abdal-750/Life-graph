import { editor, space } from "@silverbulletmd/silverbullet/syscalls";
import { findConflicts, resolutionOps, type Resolution } from "../core/conflicts";

const decoder = new TextDecoder();
const encoder = new TextEncoder();

function esc(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);
}

async function readText(path: string): Promise<string> {
  try {
    return decoder.decode(await space.readFile(path));
  } catch {
    return "";
  }
}

const STYLE = `<style>
  body { margin: 0; padding: 12px; font: 14px system-ui, sans-serif; color: #1c1c1c; background: #fff; }
  h2 { font-size: 16px; margin: 0 0 8px; }
  .lg-conflict { border: 1px solid #ddd; border-radius: 8px; padding: 10px; margin-bottom: 12px; }
  .lg-sides { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
  @media (max-width: 600px) { .lg-sides { grid-template-columns: 1fr; } }
  .lg-sides h3 { font-size: 13px; margin: 0 0 4px; color: #555; }
  pre { white-space: pre-wrap; word-break: break-word; background: #f6f6f6; padding: 8px; border-radius: 6px; margin: 0; max-height: 40vh; overflow: auto; }
  .lg-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 8px; }
  button { font: inherit; padding: 6px 10px; border-radius: 6px; border: 1px solid #bbb; background: #fafafa; cursor: pointer; }
  @media (prefers-color-scheme: dark) {
    body { color: #e8e8e8; background: #15191e; } .lg-conflict { border-color: #333; }
    pre { background: #1f252c; } button { background: #232a31; border-color: #444; color: inherit; } .lg-sides h3 { color: #aaa; }
  }
</style>`;

export async function openConflicts() {
  const paths = (await space.listFiles()).map((f) => f.name);
  const conflicts = findConflicts(paths);
  console.log(`[lifegraph] conflicts: ${conflicts.length}`);
  if (conflicts.length === 0) {
    await editor.showPanel("modal", 1, `${STYLE}<p id="lg-no-conflicts">No sync conflicts</p>`);
    return;
  }
  const blocks: string[] = [];
  for (const [i, c] of conflicts.entries()) {
    const [mine, other] = await Promise.all([readText(c.original), readText(c.copy)]);
    blocks.push(`<div class="lg-conflict" data-i="${i}">
      <h2>${esc(c.original.slice(0, -3))}</h2>
      <div class="lg-sides">
        <div><h3>This device</h3><pre>${esc(mine)}</pre></div>
        <div><h3>Other device (${esc(c.device)}, ${esc(c.date)})</h3><pre>${esc(other)}</pre></div>
      </div>
      <div class="lg-actions">
        <button data-r="keep-original">Keep this device's</button>
        <button data-r="keep-copy">Keep other device's</button>
        <button data-r="keep-both">Keep both</button>
      </div></div>`);
  }
  const copies = JSON.stringify(conflicts.map((c) => c.copy));
  const script = `
    const copies = ${copies};
    document.querySelectorAll(".lg-conflict button").forEach((b) => b.addEventListener("click", async () => {
      const i = Number(b.closest(".lg-conflict").dataset.i);
      document.querySelectorAll("button").forEach((x) => x.disabled = true);
      await syscall("system.invokeFunction", "lifegraph.resolveConflict", copies[i], b.dataset.r);
    }));`;
  await editor.showPanel("modal", 1, `${STYLE}${blocks.join("")}`, script);
}

/**
 * Applies one resolution; never deletes the original page. The copy is read fresh: if it can't be read
 * (already resolved elsewhere, or a stale list) nothing is written. Re-opens the list afterwards.
 */
export async function resolveConflict(copy: string, resolution: Resolution) {
  const c = findConflicts([copy])[0];
  if (!c) return;
  try {
    const existing = new Set((await space.listFiles()).map((f) => f.name));
    if (!existing.has(c.copy)) throw new Error("That conflict was already resolved.");
    const copyText = decoder.decode(await space.readFile(c.copy));
    const ops = resolutionOps(c, resolution, copyText, existing);
    if (ops.write) await space.writeFile(ops.write.path, encoder.encode(ops.write.text));
    for (const p of ops.delete ?? []) if (p !== c.original) await space.deleteFile(p);
  } catch (e) {
    await editor.flashNotification((e as Error).message, "error");
  }
  await openConflicts();
}
