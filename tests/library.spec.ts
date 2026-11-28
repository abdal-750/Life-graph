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
    "Odd List.md": "---\nsuggested_area: [Work, Fun]\n---\nx\n",
    "Odd Number.md": "---\narea: 2024\n---\nx\n",
    "Odd Empty.md": "---\narea: \"\"\n---\nx\n",
    "Old Area.md": "---\narea: Gardening\n---\nx\n",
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
  await expect(page.getByText(/Inbox:\s*5\s*unsorted\s*·\s*1\s*sync conflicts/)).toBeVisible({ timeout: 30_000 });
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

test("odd frontmatter never breaks the lists", async ({ page }) => {
  await openSpace(page, space.url, "Unsorted");
  const main = page.locator("#sb-main");
  for (const n of ["Odd List", "Odd Number", "Odd Empty"]) await expect(main.getByText(n, { exact: true })).toBeVisible({ timeout: 30_000 });
  await expect(main.getByText(/Lua error/)).toHaveCount(0);
  await openSpace(page, space.url, "Life Areas");
  await expect(page.locator("#sb-main").getByText(/Unknown area: 1/)).toBeVisible({ timeout: 30_000 });
  await expect(page.locator("#sb-main").getByText(/Lua error/)).toHaveCount(0);
  await openSpace(page, space.url, "Library/LifeGraph/Templates/Weekly Review");
  await expect(page.locator("#sb-main").getByText("Work (1)")).toBeVisible({ timeout: 30_000 });
  await expect(page.locator("#sb-main").getByText(/Lua error/)).toHaveCount(0);
});
