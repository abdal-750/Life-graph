import { test, expect, type Page } from "@playwright/test";
import { startSpace, openSpace, runCommand, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => {
  space = startSpace({
    "index.md": "# Home\n",
    "Idea.md": "---\nsuggested_area: Work\n---\nan idea\n",
    "Plain.md": "plain note\n",
  });
});
test.afterAll(() => space.stop());

const read = async (name: string) =>
  (await fetch(`${space.url}/.fs/${encodeURIComponent(name)}.md`, { headers: { "X-Sync-Mode": "true" } })).text();

async function pick(page: Page, text: string) {
  await page.waitForTimeout(400);
  await page.keyboard.type(text);
  await page.waitForTimeout(400);
  await page.keyboard.press("Enter");
}

test("suggestion bar accepts a suggested area", async ({ page }) => {
  await openSpace(page, space.url, "Idea");
  await expect(page.getByText("Suggested area: Work")).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("button", { name: "Change" })).toBeVisible();
  await page.getByRole("button", { name: "Accept" }).click();
  await expect.poll(() => read("Idea"), { timeout: 20_000 }).toBe("---\narea: Work\n---\nan idea\n");
  await expect(page.getByText("Suggested area: Work")).toHaveCount(0, { timeout: 20_000 });
});

test("Set Area picks from the area list", async ({ page }) => {
  await openSpace(page, space.url, "Plain");
  await runCommand(page, "Life Graph: Set Area");
  for (const a of ["Health", "Work", "Money", "Relationships", "Learning", "Home", "Fun"]) {
    await expect(page.locator(".sb-option, [role=option]").filter({ hasText: a }).first()).toBeVisible();
  }
  await pick(page, "Health");
  await expect.poll(() => read("Plain"), { timeout: 20_000 }).toBe("---\narea: Health\n---\nplain note\n");
});

test("New Note creates a typed note", async ({ page }) => {
  await openSpace(page, space.url);
  await runCommand(page, "Life Graph: New Note");
  await pick(page, "Project");
  await page.waitForTimeout(500);
  await page.keyboard.type("Garden");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/Garden$/, { timeout: 15_000 });
  await expect.poll(() => read("Garden"), { timeout: 20_000 }).toMatch(/^---\ntype: project\n/);
});

test("Open Unsorted goes to the Unsorted page", async ({ page }) => {
  await openSpace(page, space.url);
  await runCommand(page, "Life Graph: Open Unsorted");
  await expect(page).toHaveURL(/\/Unsorted$/, { timeout: 15_000 });
});
