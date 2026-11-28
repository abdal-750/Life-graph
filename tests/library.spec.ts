import { test, expect } from "@playwright/test";
import { readdirSync, existsSync } from "node:fs";
import { join } from "node:path";
import { startSpace, openSpace, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => {
  space = startSpace({
    "Loose Idea.md": "no area here\n",
    "Sorted.md": "---\narea: Work\n---\nsorted\n",
    "Journal/2026-11-27.md": "---\ntype: journal\n---\nday\n",
    "Loose Idea.sync-conflict-20261128-101500-ABCDEFG.md": "copy\n",
    "Todo.md": "- [ ] water the plants\n",
  }, { newSpace: true });
});
test.afterAll(() => space.stop());

test("new space has starter pages and .stignore", () => {
  for (const f of ["index.md", "Unsorted.md", "Life Areas.md", ".stignore"]) expect(existsSync(join(space.dir, f))).toBe(true);
  expect(readdirSync(join(space.dir, "Library/LifeGraph/Skills")).sort())
    .toEqual(["Add a Note.md", "Journal.md", "Sort the Inbox.md", "Weekly Review.md"]);
});

test("Unsorted lists only unsorted notes", async ({ page }) => {
  await openSpace(page, space.url, "Unsorted");
  const body = page.locator("#sb-main");
  await expect(body.getByText("Loose Idea", { exact: true })).toBeVisible({ timeout: 30_000 });
  await expect(body.getByText("Sorted", { exact: true })).toHaveCount(0);
  await expect(body.getByText("Journal/2026-11-27")).toHaveCount(0);
  await expect(body.getByText(/sync-conflict/)).toHaveCount(0);
});

test("index shows inbox counts and open tasks", async ({ page }) => {
  await openSpace(page, space.url, "index");
  await expect(page.getByText(/Inbox:\s*2\s*unsorted\s*·\s*1\s*sync conflicts/)).toBeVisible({ timeout: 30_000 });
  await expect(page.getByText("water the plants")).toBeVisible();
});

test("weekly review groups today's changes by area", async ({ page }) => {
  await openSpace(page, space.url, "Library/LifeGraph/Templates/Weekly Review");
  const main = page.locator("#sb-main");
  await expect(main.getByText("Work (1)")).toBeVisible({ timeout: 30_000 });
  await expect(main.getByText("Sorted", { exact: true })).toBeVisible();
});

test("skills are tagged for Claude", async ({ page }) => {
  await openSpace(page, space.url, "index");
  const names = await page.evaluate(async () => {
    const r = await (window as any).client.clientSystem.localSyscall("lua.evalExpression", ["query[[from p = index.pages('meta/skill') where string.startsWith(p.name, 'Library/LifeGraph/') select p.name]]"]);
    return r;
  }).catch((e) => String(e));
  expect(JSON.stringify(names)).toContain("Sort the Inbox");
});
