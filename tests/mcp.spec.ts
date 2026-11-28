import { test, expect } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync, symlinkSync, rmSync } from "node:fs";
import { createHash, randomBytes } from "node:crypto";
import { tmpdir } from "node:os";
import { join, resolve, dirname } from "node:path";

// A phone set up with scripts/claude-account.sh: Claude signs in over OAuth on http://127.0.0.1 and can use the
// MCP tools, including reading the Life Graph skills.
const ROOT = resolve(dirname(new URL(import.meta.url).pathname), "..");
const PORT = 3291;
const BASE = `http://127.0.0.1:${PORT}`;
let home: string;
let sb: ChildProcess;

test.beforeAll(async () => {
  home = mkdtempSync(join(tmpdir(), "lg-mcp-"));
  const bin = execFileSync("bash", [join(ROOT, "scripts/get-silverbullet.sh")]).toString().trim();
  mkdirSync(join(home, "bin"));
  symlinkSync(bin, join(home, "bin/silverbullet"));
  execFileSync("bash", [join(ROOT, "scripts/new-space.sh"), join(home, "space")]);
  writeFileSync(join(home, "device.env"), "LG_SB_PROOT=0\n");
  execFileSync("bash", [join(ROOT, "scripts/claude-account.sh")], { env: { ...process.env, LG_HOME: home, LG_ADMIN: "me:pass-word-123" } });
  sb = spawn(bin, ["-L", "127.0.0.1", "-p", String(PORT), join(home, "sbdata")], { stdio: "ignore" });
  for (let i = 0; i < 60; i++) {
    if (await fetch(`${BASE}/.ping`).then((r) => r.ok).catch(() => false)) return;
    await new Promise((r) => setTimeout(r, 500));
  }
  throw new Error("SilverBullet did not start");
});
test.afterAll(() => { sb?.kill(); rmSync(home, { recursive: true, force: true }); });

test("Claude can sign in over http://127.0.0.1 and use the MCP tools", async ({ page }) => {
  const meta = await (await fetch(`${BASE}/.well-known/oauth-authorization-server`)).json();
  const redirect = "http://127.0.0.1:53682/callback";
  const reg = await (await fetch(meta.registration_endpoint, {
    method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ client_name: "test", redirect_uris: [redirect], token_endpoint_auth_method: "none", grant_types: ["authorization_code", "refresh_token"], response_types: ["code"] }),
  })).json();
  const verifier = randomBytes(32).toString("base64url");
  const challenge = createHash("sha256").update(verifier).digest("base64url");
  const auth = new URL(meta.authorization_endpoint);
  for (const [k, v] of Object.entries({ response_type: "code", client_id: reg.client_id, redirect_uri: redirect, code_challenge: challenge, code_challenge_method: "S256", state: "s1", resource: `${BASE}/.mcp` })) auth.searchParams.set(k, v);

  let code = "";
  await page.route("http://127.0.0.1:53682/**", (route) => { code = new URL(route.request().url()).searchParams.get("code") ?? ""; return route.fulfill({ body: "ok" }); });
  await page.goto(auth.toString());
  await page.locator("input[name=username], input[type=text]").first().fill("me");
  await page.locator("input[type=password]").first().fill("pass-word-123");
  await page.keyboard.press("Enter");
  await page.getByRole("button", { name: /allow/i }).click({ timeout: 20_000 });
  await expect.poll(() => code, { timeout: 20_000 }).not.toBe("");

  const tok = await (await fetch(meta.token_endpoint, {
    method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({ grant_type: "authorization_code", code, redirect_uri: redirect, client_id: reg.client_id, code_verifier: verifier, resource: `${BASE}/.mcp` }),
  })).json();
  expect(tok.access_token).toBeTruthy();

  const call = async (id: number, method: string, params: unknown = {}) => {
    const r = await fetch(`${BASE}/.mcp`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json, text/event-stream", Authorization: `Bearer ${tok.access_token}` },
      body: JSON.stringify({ jsonrpc: "2.0", id, method, params }),
    });
    const text = await r.text();
    const json = text.trim().startsWith("{") ? text : (text.split("\n").find((l) => l.startsWith("data:")) ?? "").slice(5);
    return JSON.parse(json);
  };
  await call(1, "initialize", { protocolVersion: "2025-06-18", capabilities: {}, clientInfo: { name: "test", version: "1" } });
  const tools = await call(2, "tools/list");
  const names = tools.result.tools.map((t: { name: string }) => t.name);
  expect(names).toEqual(expect.arrayContaining(["help", "read", "write", "search"]));
  const help = await call(3, "tools/call", { name: "help", arguments: {} });
  expect(JSON.stringify(help)).toContain("Sort the Inbox");
});
