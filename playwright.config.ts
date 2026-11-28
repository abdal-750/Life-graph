import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "tests",
  testMatch: "*.spec.ts",
  timeout: 90_000,
  workers: 1,
  reporter: [["list"]],
  use: {
    launchOptions: { executablePath: "/opt/pw-browsers/chromium" },
    viewport: { width: 1280, height: 800 },
  },
});
