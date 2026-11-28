import { test, expect, type Frame } from "@playwright/test";
import { startSpace, openSpace, runCommand, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => {
  space = startSpace({
    "index.md": "# Home\n",
    "A.md": "---\narea: Work\n---\nlinks to [[B]]\n",
    "B.md": "---\narea: Health\n---\nB\n",
    "C.md": "no area\n",
  });
});
test.afterAll(() => space.stop());

async function graphFrame(page: import("@playwright/test").Page): Promise<Frame> {
  for (let i = 0; i < 60; i++) {
    for (const f of page.frames()) {
      if (await f.locator("#lg-graph").count().catch(() => 0)) return f;
    }
    await page.waitForTimeout(500);
  }
  throw new Error("graph panel not found");
}

test("3D graph shows notes, filters, searches and opens a note", async ({ page }) => {
  await openSpace(page, space.url);
  await page.waitForTimeout(3000); // let the client index the pages
  await runCommand(page, "Life Graph: 3D Graph");
  const f = await graphFrame(page);
  await expect(f.locator("#lg-graph canvas")).toBeVisible({ timeout: 20_000 });
  await expect(f.locator("#lg-hidden")).toHaveText("0 hidden (cap 500)");
  const ids = await f.evaluate(() => (window as any).__lgGraph.nodes.map((n: any) => n.id).sort());
  expect(ids).toEqual(expect.arrayContaining(["A", "B", "C"]));
  expect(ids).not.toContain("Library/LifeGraph/PLUG");
  expect(await f.evaluate(() => (window as any).__lgGraph.links.length)).toBeGreaterThanOrEqual(1);
  await page.screenshot({ path: "tmp/graph3d.png" });

  await f.locator("#lg-filter-area").selectOption("Work");
  await expect.poll(() => f.evaluate(() => (window as any).__lgGraph.nodes.length)).toBe(1);
  await f.locator("#lg-filter-area").selectOption("");

  await f.locator("#lg-filter-type").selectOption("project");
  await expect.poll(() => f.evaluate(() => (window as any).__lgGraph.nodes.length)).toBe(0);
  await f.locator("#lg-filter-type").selectOption("");

  await f.locator("#lg-search").fill("B");
  await f.locator("#lg-search").press("Enter");
  await expect.poll(() => f.evaluate(() => (window as any).__lgFocused)).toBe("B");

  // the panel closes as the note opens, which detaches the frame
  await f.evaluate(() => (window as any).__lgOpen("B")).catch(() => {});
  await expect(page).toHaveURL(/\/B$/, { timeout: 15_000 });
});
