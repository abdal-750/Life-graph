---
tags: meta/skill
description: Create a Life Graph note with the right type, area and template.
---
# Add a note

1. Pick the type: `journal`, `project`, `person`, `decision` or `note`. When unsure, use `note`.
2. Read the template `Library/LifeGraph/Templates/<Type>` (capitalised, e.g. `Templates/Project`) and start the page from it.
3. Frontmatter: keep `type`. Set `area` only if the owner said which life area it belongs to; the allowed areas are the
   names under `lifegraph.areas` on the page `Life Areas`. Otherwise leave `area` out: the note goes to `Unsorted`.
4. Never overwrite an existing page: check first, and if the title exists, append to it or ask.
5. Link related notes with `[[Page Name]]` when the owner mentions them; that is what the graph draws.
