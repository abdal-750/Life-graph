---
tags: meta
---
Shows "Suggested area: X  [Accept] [Change]" above a note that has a `suggested_area` (written when Claude sorts the inbox).

```space-lua
view.define {
  name = "lifegraph.suggestion",
  dock = "page-top",
  frame = "minimal",
  content = function()
    local meta = editor.getCurrentPageMeta()
    if not meta or not meta.suggested_area or meta.area then
      return nil
    end
    return widget.new {
      display = "block",
      markdown = "**Suggested area: " .. tostring(meta.suggested_area) .. "** "
        .. widgets.commandButton("Accept", "Life Graph: Accept Suggestion") .. " "
        .. widgets.commandButton("Change", "Life Graph: Set Area"),
    }
  end,
}
```
