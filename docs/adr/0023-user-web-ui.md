# Web UI gets a directory-style Users view; task assignment becomes an avatar-dropdown picker

With User's file layout, assignment semantics, SQLite store, CLI surface, and HTTP API surface all decided (docs/adr/0018 through 0022), the last piece of this map's design spec was the web UI: how does `web/` expose user/agent management, and does the free-text `assigned-to` field on task forms and board/list filters change now that Users are a real, listable entity?

Three structurally different working prototypes were built via the `/prototype` skill and reviewed side by side (see the `users-web-ui` ticket's resolution comment for how to reconstruct them if needed — the throwaway code itself has been deleted per the skill's cleanup step):

- **A — Directory sidebar**: a persistent sidebar list grouped by kind (Humans / Agents), each row an avatar (initials, colored by kind) + name, with a detail pane alongside showing the selected user's description, metadata, and (for agents) a read-only Skills list. Assignment becomes a field that opens a small grouped dropdown of avatar+name rows — no typing.
- **B — Kanban board**: two fixed columns (Humans/Agents), cards styled like `TaskCard`, opening a centered overlay styled like `TaskPage`'s for editing. Assignment reuses `LinkPicker`'s typeahead-with-chip interaction verbatim, single-select, candidates sourced from users.
- **C — Dense table**: mirrors `ListView`'s table density, with a right-side edit drawer instead of a modal. Assignment is a plain native `<select>` with `<optgroup label="Humans"/"Agents">`.

**Variant A (directory sidebar) is the chosen direction**, for both halves of the question:

- **Users view**: a new top-level view (alongside Board/List) listing users grouped by kind in a persistent sidebar, with a detail pane for viewing/editing the selected user. Creating a user opens the detail pane in create mode from a "+ New" affordance in the sidebar header. For agent-kind users, the detail pane shows skills as a read-only list of names (chips) — skills are not editable from the web UI, consistent with the CLI's stance (docs/adr/0021: `create` writes frontmatter only, skills are hand-edited into the directory afterward).
- **Task assignment**: `TaskPage`'s "Assigned To" row (currently a free-text `<input>`) is replaced outright by a button that opens a grouped (Humans/Agents) dropdown of avatar+name rows; selecting one sets `assigned_to` to that User's `name`, and an explicit "Unassigned" option clears it. The `assigned` filter inputs on `BoardView`/`ListView` get the same dropdown, in a more compact form. Neither surface keeps a free-text fallback — the picker is the only way to set `assigned-to` from the web UI. (The CLI and direct file edits are unaffected and can still write any string, per the soft-reference validation in docs/adr/0019.)
- **Avatar identity**: a colored circle with the user's initials (blue for `human`, purple for `agent`), derived entirely from `name` + `kind` — no new frontmatter field, consistent with the minimal schema fixed in docs/adr/0018.

This ADR fixes the *shape*; it does not implement it. Per this map's Destination, the map stops once the design is locked — turning this (and the other four ADRs) into build tickets is a fast follow-on effort, not further scope for this map.

## Considered Options

- **B — Kanban board + `LinkPicker`-reused typeahead** — reviewed and not chosen. Its assignment picker had the strongest continuity with an existing component (`LinkPicker`), but the board layout was passed over in favor of A's directory feel.
- **C — Dense table + native grouped `<select>`** — reviewed and not chosen. Cheapest to build and fully native, but the table/drawer shape was passed over in favor of A.
- Keeping `assigned-to` as free text with autocomplete-only suggestions (a lighter-touch change than a full picker) — not built as a fourth variant; the three prototyped variants all replace free text outright, and that framing wasn't revisited during review.

## Status

accepted
