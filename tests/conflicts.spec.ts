import { test, expect, type Page, type Frame } from "@playwright/test";
import { startSpace, openSpace, runCommand, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => {
  space = startSpace({
    "index.md": "# Home\n",
    "Note.md": "this device's text\n",
    "Note.sync-conflict-20261128-101500-ABCDEFG.md": "other device's text\n",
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
  await expect(f.locator(".lg-conflict")).toHaveCount(1);
  await expect(f.getByText("this device's text")).toBeVisible();
  await expect(f.getByText("other device's text")).toBeVisible();
  await f.getByRole("button", { name: "Keep both" }).click();
  await expect.poll(files, { timeout: 30_000 }).toContain("Note (conflict 20261128 ABCDEFG).md");
  await expect.poll(files, { timeout: 30_000 }).not.toContain("Note.sync-conflict-20261128-101500-ABCDEFG.md");
  expect(await files()).toContain("Note.md");
  const kept = await (await fetch(`${space.url}/.fs/Note.md`, { headers: { "X-Sync-Mode": "true" } })).text();
  expect(kept).toBe("this device's text\n");
  const g = await panel(page, "#lg-no-conflicts");
  await expect(g.locator("#lg-no-conflicts")).toHaveText("No sync conflicts");
});
