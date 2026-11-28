---
tags: meta
---
Live lists used by the Life Graph pages (Unsorted, journal, reviews).

```space-lua
lifegraph = lifegraph or {}

local SYSTEM = { ["index"] = true, ["Unsorted"] = true, ["Life Areas"] = true }

-- A Syncthing conflict copy: "<name>.sync-conflict-YYYYMMDD-HHMMSS-DEVICE7"
function lifegraph.isConflictCopy(name)
  return string.match(name, "%.sync%-conflict%-%d%d%d%d%d%d%d%d%-%d%d%d%d%d%d%-%w%w%w%w%w%w%w$") ~= nil
end

local function isNote(p)
  return not SYSTEM[p.name] and not lifegraph.isConflictCopy(p.name)
end

-- index.contentPages() is a query collection: iterate it through a query, not ipairs.
function lifegraph.notes()
  return query[[from p = index.contentPages() where isNote(p)]]
end

function lifegraph.unsortedPages()
  return query[[
    from p = lifegraph.notes()
    where not p.area and not string.startsWith(p.name, "Journal/")
    order by p.lastModified desc
  ]]
end

function lifegraph.unsorted()
  local rows = lifegraph.unsortedPages()
  if #rows == 0 then return "Nothing unsorted. 🎉" end
  local lines = {}
  for _, p in ipairs(rows) do
    local s = "* [[" .. p.name .. "]]"
    if p.suggested_area then s = s .. " · suggested: **" .. p.suggested_area .. "**" end
    table.insert(lines, s)
  end
  return table.concat(lines, "\n")
end

function lifegraph.conflictCount()
  return #query[[from p = index.contentPages() where lifegraph.isConflictCopy(p.name)]]
end

function lifegraph.inboxLine()
  return "Inbox: **" .. #lifegraph.unsortedPages() .. "** unsorted · **" .. lifegraph.conflictCount() .. "** sync conflicts"
end

function lifegraph.changedSince(days)
  local since = os.date("!%Y-%m-%dT%H:%M:%S", os.time() - days * 86400)
  return query[[
    from p = lifegraph.notes()
    where p.lastModified >= since
    order by p.lastModified desc
  ]]
end

-- Markdown: notes changed in the last `days` days, grouped by area, plus counts.
function lifegraph.review(days)
  local groups, order = {}, {}
  for _, p in ipairs(lifegraph.changedSince(days)) do
    local area = p.area or "Unsorted"
    if not groups[area] then groups[area] = {}; table.insert(order, area) end
    table.insert(groups[area], p.name)
  end
  table.sort(order)
  local out = { "Changed in the last " .. days .. " days:" }
  if #order == 0 then table.insert(out, "\n_Nothing changed._") end
  for _, area in ipairs(order) do
    table.insert(out, "\n### " .. area .. " (" .. #groups[area] .. ")")
    for _, name in ipairs(groups[area]) do table.insert(out, "* [[" .. name .. "]]") end
  end
  table.insert(out, "\n" .. lifegraph.inboxLine())
  return table.concat(out, "\n")
end

function lifegraph.byArea()
  local counts, order = {}, {}
  for _, p in ipairs(lifegraph.notes()) do
    local area = p.area or "Unsorted"
    if not counts[area] then counts[area] = 0; table.insert(order, area) end
    counts[area] = counts[area] + 1
  end
  table.sort(order)
  local out = {}
  for _, area in ipairs(order) do table.insert(out, "* " .. area .. ": " .. counts[area]) end
  return table.concat(out, "\n")
end

function lifegraph.openTasks()
  return query[[
    from t = index.tasks()
    where not t.done and not string.startsWith(t.page, "Library/")
    select templates.taskItem(t)
  ]]
end
```
