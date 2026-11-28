import { editor } from "@silverbulletmd/silverbullet/syscalls";

export async function about() {
  await editor.flashNotification("Life Graph loaded");
}
