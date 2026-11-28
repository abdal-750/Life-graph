import { test, expect, type Page, type Frame } from "@playwright/test";
import { startSpace, openSpace, runCommand, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => {
  space = startSpace({
    "index.md": "# Home\n",
    "Note.md": "this device's text\n",
    "Note.sync-conflict-20261128-101500-ABCDEFG.md": "other device's text\n",
    "Stale.md": "stale original\n",
    "Stale.sync-conflict-20261128-101500-ABCDEFG.md": "stale copy\n",
  });
});
test.afterAll(() => space.stop());

async function panel(page: Page, sel: string): Promise<Frame> {
  for (let i = 0; i < 60; i++) {
    for (const f of page.frames()) if (await f.locator(sel).count().catch(() => 0)) return f;
    await page.waitForTimeout(500);
  }
  throw new Error(`panel with ${sel} not found`);
}

async function files(): Promise<string[]> {
  const r = await fetch(`${space.url}/.fs`, { headers: { "X-Sync-Mode": "true" } });
  return (await r.json()).map((f: { name: string }) => f.name);
}

test("conflicts page shows both versions and keeps both", async ({ page }) => {
  await openSpace(page, space.url);
  await runCommand(page, "Life Graph: Conflicts");
  const f = await panel(page, ".lg-conflict");
  await expect(f.getByText("this device's text")).toBeVisible();
  await expect(f.getByText("other device's text")).toBeVisible();
  await expect(f.locator(".lg-conflict")).toHaveCount(2);
  await f.locator(".lg-conflict", { hasText: "Note" }).first().getByRole("button", { name: "Keep both" }).click();
  await expect.poll(files, { timeout: 30_000 }).toContain("Note (conflict 20261128-101500 ABCDEFG).md");
  await expect.poll(files, { timeout: 30_000 }).not.toContain("Note.sync-conflict-20261128-101500-ABCDEFG.md");
  expect(await files()).toContain("Note.md");
  const kept = await (await fetch(`${space.url}/.fs/Note.md`, { headers: { "X-Sync-Mode": "true" } })).text();
  expect(kept).toBe("this device's text\n");
  // A stale list: the other version was already removed (e.g. resolved on another device).
  const f2 = await panel(page, ".lg-conflict");
  await fetch(`${space.url}/.fs/${encodeURIComponent("Stale.sync-conflict-20261128-101500-ABCDEFG.md")}`, { method: "DELETE", headers: { "X-Sync-Mode": "true" } });
  // wait until this browser's offline copy has synced the delete
  await expect.poll(() => page.evaluate(async () => (await (window as any).client.clientSystem.localSyscall("space.listFiles", [])).some((f: any) => f.name.startsWith("Stale.sync-conflict"))), { timeout: 60_000 }).toBe(false);
  await f2.locator(".lg-conflict", { hasText: "Stale" }).getByRole("button", { name: "Keep other device's" }).click();
  await page.waitForTimeout(3000);
  const stale = await (await fetch(`${space.url}/.fs/Stale.md`, { headers: { "X-Sync-Mode": "true" } })).text();
  expect(stale).toBe("stale original\n");
  const g = await panel(page, "#lg-no-conflicts");
  await expect(g.locator("#lg-no-conflicts")).toHaveText("No sync conflicts");
});
