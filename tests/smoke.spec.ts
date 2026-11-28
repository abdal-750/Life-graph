import { test, expect } from "@playwright/test";
import { startSpace, openSpace, runCommand, type DevSpace } from "./helpers";

let space: DevSpace;
test.beforeAll(() => { space = startSpace({ "index.md": "# Home\n" }); });
test.afterAll(() => space.stop());

test("Life Graph: About flashes a message", async ({ page }) => {
  await openSpace(page, space.url);
  await runCommand(page, "Life Graph: About");
  await expect(page.getByText("Life Graph loaded")).toBeVisible({ timeout: 15_000 });
});
