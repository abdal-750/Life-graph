import { editor, space } from "@silverbulletmd/silverbullet/syscalls";
import { NOTE_TYPES, parseNoteMeta, setArea, setType, splitFrontmatter, type NoteType } from "../core/meta";
import { loadSettings } from "./graph3d";

export const UNSORTED_PAGE = "Unsorted";
export const TEMPLATE_FOLDER = "Library/LifeGraph/Templates";

async function applyArea(area: string) {
  try {
    await editor.setText(setArea(await editor.getText(), area));
    await editor.save();
    await editor.flashNotification(`Area: ${area}`);
  } catch (e) {
    await editor.flashNotification((e as Error).message, "error");
  }
}

export async function setAreaCommand() {
  const settings = await loadSettings();
  const choice = await editor.filterBox("Area", settings.areas.map((a) => ({ name: a.name })), "Pick this note's life area", "Area");
  if (choice) await applyArea(choice.name);
}

export async function acceptSuggestion() {
  const { data } = splitFrontmatter(await editor.getText());
  const suggested = parseNoteMeta(data).suggestedArea;
  if (!suggested) {
    await editor.flashNotification("This note has no suggested area");
    return;
  }
  await applyArea(suggested);
}

export async function openUnsorted() {
  await editor.navigate(UNSORTED_PAGE);
}

const label = (t: NoteType) => t[0].toUpperCase() + t.slice(1);

export async function newNote() {
  const typeChoice = await editor.filterBox("Type", NOTE_TYPES.map((t) => ({ name: label(t) })), "What kind of note?", "Type");
  if (!typeChoice) return;
  const type = typeChoice.name.toLowerCase() as NoteType;
  const title = (await editor.prompt("Title"))?.trim();
  if (!title) return;
  if (await space.pageExists(title)) {
    await editor.flashNotification(`"${title}" already exists`, "error");
    await editor.navigate(title);
    return;
  }
  let template = "";
  try {
    template = await space.readPage(`${TEMPLATE_FOLDER}/${label(type)}`);
  } catch { /* no template: start empty */ }
  await space.writePage(title, setType(template, type));
  await editor.navigate(title);
}
