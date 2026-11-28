import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import type { Page } from "@playwright/test";

const ROOT = resolve(dirname(new URL(import.meta.url).pathname), "..");
let nextPort = 3300;

export interface DevSpace {
  url: string;
  dir: string;
  stop(): void;
}

/** Starts SilverBullet on a fresh temp space holding `files` (path → text) plus the Life Graph library. */
export function startSpace(files: Record<string, string> = {}, opts: { newSpace?: boolean } = {}): DevSpace {
  const base = mkdtempSync(join(tmpdir(), "lg-"));
  const dir = join(base, "space");
  mkdirSync(dir, { recursive: true });
  if (opts.newSpace) execFileSync("bash", [join(ROOT, "scripts/new-space.sh"), dir]);
  for (const [p, text] of Object.entries(files)) {
    mkdirSync(dirname(join(dir, p)), { recursive: true });
    writeFileSync(join(dir, p), text);
  }
  const port = nextPort++ + (process.pid % 200) * 3;
  execFileSync("bash", [join(ROOT, "scripts/dev-space.sh"), dir, String(port)], { stdio: "pipe" });
  const pid = Number(readFileSync(join(base, ".space-sbdata", "pid"), "utf8"));
  return {
    url: `http://127.0.0.1:${port}`,
    dir,
    stop() {
      try { process.kill(pid); } catch { /* already gone */ }
      rmSync(base, { recursive: true, force: true });
    },
  };
}

/** Opens the space and waits until the editor is ready. */
export async function openSpace(page: Page, url: string, pageName = "index") {
  await page.goto(`${url}/${encodeURI(pageName)}`);
  await page.locator(".cm-editor").first().waitFor({ timeout: 60_000 });
  await page.waitForTimeout(1500);
}

/** Runs a command through the command palette. */
export async function runCommand(page: Page, name: string) {
  await page.getByRole("button", { name: /^Run command/ }).click();
  await page.waitForTimeout(400);
  await page.keyboard.type(name);
  await page.waitForTimeout(500);
  await page.keyboard.press("Enter");
}
