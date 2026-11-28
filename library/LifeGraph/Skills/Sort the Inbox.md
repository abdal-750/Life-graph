---
tags: meta/skill
description: Suggest a life area for each unsorted Life Graph note.
---
# Sort the inbox

1. Read `Life Areas`: the allowed areas are the names under `lifegraph.areas`; `lifegraph.auto_accept` says whether to
   set the area directly.
2. Unsorted notes are content pages (not under `Library/` or `Journal/`, not `index`, `Unsorted` or `Life Areas`, not
   names containing `.sync-conflict-`) whose frontmatter has no `area`. The `Unsorted` page lists them.
3. Skip any note with `private: true` in its frontmatter: don't read its body.
4. Also look at notes whose `area` is not one of the allowed names (an area that was renamed or removed): suggest
   the closest allowed area the same way.
5. For each other note, pick the best area **from the allowed list only**. If none fits, leave it.
6. Write only frontmatter: `suggested_area: <Area>` (or `area: <Area>` when `auto_accept` is true, removing
   `suggested_area`). Never change the body.
7. Report what you did: how many notes got which area and which you left alone.
