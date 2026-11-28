---
lifegraph:
  auto_accept: false
  node_cap: 500
  areas:
    - {name: Health, color: "#2e7d32"}
    - {name: Work, color: "#1565c0"}
    - {name: Money, color: "#f9a825"}
    - {name: Relationships, color: "#c2185b"}
    - {name: Learning, color: "#6a1b9a"}
    - {name: Home, color: "#6d4c41"}
    - {name: Fun, color: "#ef6c00"}
---
# Life Areas

Every note can belong to one life area. Edit the list above to add, rename or recolor areas
(colors are used in the 3D graph). Notes without an area appear on [[Unsorted]].

* `auto_accept`: when Claude sorts the inbox, set the area directly instead of suggesting it.
* `node_cap`: the most notes the 3D graph shows at once (keeps phones fast).

${lifegraph.byArea()}
