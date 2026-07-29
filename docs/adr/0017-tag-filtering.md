# Tag filtering matches ANY selected tag (OR), extending the existing single-tag API to multi-value

Tasks already carried a free-form comma-separated `tags` field, and the Go filter layer (`pkg/task/filter.go`'s `ContainsValue`) and HTTP API (`GET /api/tasks?tags=`) already supported filtering by exactly one tag. Neither the board view nor the list view exposed any UI for it, though, and tags weren't displayed anywhere in either view — a task's tags were only visible on its own detail page.

Filtering was extended from single-tag exact match to OR-match against a comma-separated list of selected tags: a task matches if it has *any* of the selected tags. The wire format is unchanged — `?tags=a,b` was already a plausible-looking query string — so only the Go-side matching logic in `pkg/task/filter.go` changed; no new query parameter shape, no API type changes.

OR was chosen over AND (a task must have *every* selected tag) because OR is the common default for tag/label filters elsewhere (e.g. GitHub issue label filtering within a single filter group) and because AND has a surprising property: selecting more tags *shrinks* the result set, which cuts against the intuition that picking more of something in a filter UI broadens what you see.

Both `ListView` and `BoardView` get a tag filter control built on the existing `TagInput` component — the same multi-chip autocomplete already used for editing a task's tags on `TaskPage` — rather than a plain text box. This was a direct consequence of going multi-tag: a single free-text input can't represent "several selected tags" cleanly, whereas `TagInput`'s chip list already is that shape. Tag candidates for autocomplete reuse the pattern `TaskPage` already established: fetch all tasks unfiltered and derive the distinct tag set client-side (`Array.from(new Set(tasks.flatMap(t => splitCSV(t.tags))))`) — no new "list known tags" endpoint needed.

`BoardView` gains a filter bar for the first time (it previously had none at all), covering priority, status, assigned, and tags — deliberately *not* lane, since a board's columns already partition tasks by lane and a redundant lane filter on top of that would be confusing rather than useful.

`TaskCard` and the list table both gain visible tag badges (reusing the existing `Badge` component). Filtering by tag with no visual confirmation of *why* a result matched would feel incomplete, and this repo's cards/rows already show priority and status the same way.

## Considered Options

- Keeping tag filtering single-value, matching the pre-existing API exactly — rejected: directly conflicts with reusing `TagInput`, which is inherently a multi-chip control; a single-value filter next to a multi-chip input would either silently ignore extra chips or need to hide the component's own core behavior.
- AND-match across selected tags — rejected: narrows results as more tags are added, which is the less common and more surprising default relative to OR.
- A new `GET /api/tags`-style endpoint to enumerate known tags for a dropdown — rejected: the client-side "distinct tags from loaded tasks" derivation already exists and works for `TaskPage`'s own candidate list; reusing it avoids new server surface for no added benefit.
- Full filter parity for `BoardView` including a lane filter — rejected: a board's columns are already its lanes; a lane filter on top would duplicate that partitioning.
- Shipping tag filtering without displaying tags on cards/rows — rejected: makes filtered results illegible — no way to see which of a card's tags caused it to match.

## Status

accepted
