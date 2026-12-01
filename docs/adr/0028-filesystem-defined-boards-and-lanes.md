# Boards and lanes are defined by the filesystem; a task's board and lane are optional, unvalidated references

Boards and lanes were the only entities still defined in `taipir.toml` (`[boards.<name>]`, `lanes = [...]`), while tasks, users and agent skills were already files and directories. A lane's workflow doc (ADR 0026) was an optional side file, so a lane could exist with nothing describing how it is used. We moved both into the filesystem so that adding a board is adding a directory and adding a lane is adding a file, and so that a lane with no place for its description is unrepresentable. `taipir.toml` keeps only `title`, `db_path` and the locations of the entity directories (`tasks_dir`, `boards_dir`, `users_dir`).

```
<tasks_dir>/<task>.md                  # optional board: and lane: in frontmatter
<boards_dir>/<board>/board.md          # optional: prefix + description
<boards_dir>/<board>/<lane>.md         # flat lane file
<boards_dir>/<board>/<lane>/lane.md    # directory lane file, with room for sibling files
<users_dir>/<name>/user.md             # unchanged
```

Every subdirectory of `boards_dir` is a board; nothing else lives there, so no marker file or reserved-names list is needed to detect one. The default board is abolished. A lane exists if and only if its lane file exists, in either form: a flat `<lane>.md`, or a `<lane>/lane.md` whose directory can also hold scripts and other files specific to that lane. A board subdirectory without `lane.md` is not a lane. When both forms exist for one name the directory form wins silently. `board` is the one reserved lane name, because `board.md` is the board's own file. An empty lane file still defines a lane: the rule guarantees the file, not the prose. The lane file's frontmatter carries `order` (display position only; lanes without it sort last, alphabetically) and `completed` (default false), and its body is the lane workflow. Taipir ignores a lane directory's other files; the workflow command and endpoint return only the lane file's body.

Tasks leave the board directory for a flat `tasks_dir` and name their board in frontmatter. `board` and `lane` are both optional, every combination of set and unset is valid, and taipir never validates either value: not on build, and not on its own CLI or API writes. A task that names a missing board or lane is not reported; it is found through an unassigned filter that returns tasks with no board, no lane, or a dangling reference. An omitted board filter means every task. Board-less and lane-less tasks are a legitimate way to hold backlog or finished work without creating lanes for them, which is why the per-lane `hidden` flag is removed.

`taipir execute` decides a dependency is complete from the `completed` flag on its lane, replacing the previous guess from lane names (`done`, `complete`, `finished`, `shipped`). The flag is read on the dependency's own board, so a finished task with no board, no lane, or a lane that does not exist is not complete as far as blocker checks go; a project that wants richer behaviour writes its own skill. The same flag is the only lane `execute` moves a task to: on success it goes to its board's first `completed` lane in lane order, and stays where it is when it has no board or the board has no such lane. The moves that depended on lane position are gone with the lane list they indexed into: `execute` no longer puts a task in the third lane before running it, nor in the second lane when the script reports it blocked.

The server reads `boards_dir` from disk on demand, so board and lane changes need no restart. `taipir init` scaffolds one board (named by a flag, default `main`) with a single `todo` lane whose workflow explains how to add lanes, plus a seed task to define the project's lanes. This is a clean break: the loader refuses the legacy `lanes` and `[boards]` keys and names `taipir migrate`, which requires a flag naming the board that receives the old default board's tasks, creates empty lane files for lanes that had no workflow doc, turns hidden lanes into ordinary lanes, carries a board's `prefix` override into its `board.md`, and writes `completed: true` into every lane the old heuristic treated as done — a name match or, when the old default lane list had none, its second-to-last lane — so `execute` behaves the same afterwards. `migrate` refuses a project with no legacy keys, and leaves `.md` files in a subdirectory of `tasks_dir` that was never a declared board where they are, unindexed, since the flat scan of `tasks_dir` does not descend.

This supersedes ADR 0001 (directory-per-board membership) and ADR 0014 (per-lane `hidden`), supersedes the default-board `""` sentinel in ADR 0008, and amends ADR 0025 (boards and lanes no longer hot-reload through `taipir.toml`) and ADR 0026 (the workflow doc is now the lane's definition, at a new path).

## Considered Options

- Keep lanes in `taipir.toml` and make the workflow file mandatory — rejected: two places to edit per lane that can drift apart, the same second-source-of-truth problem ADR 0026 rejected in the other direction.
- Keep tasks inside their board's directory (ADR 0001) — rejected: with the default board gone every task was being moved anyway, and frontmatter membership makes a board move an edit instead of a file move and keeps task paths stable. The cost ADR 0001 avoided is accepted: a mistyped `board:` orphans a task, recoverable through the unassigned filter.
- Lanes as directories containing their tasks, with `lane:` dropped from frontmatter — rejected: a lane change is the most frequent mutation, and making it a file move turns each one into a git rename.
- A `lanes/` subdirectory inside each board — rejected in favour of lane files directly in the board directory, at the cost of reserving the lane name `board`.
- Lane order by numeric filename prefix, or by a per-board list file — rejected: a prefix makes reordering a rename and splits the lane name from the filename; a list file is a second source of truth for which lanes exist.
- Validating board and lane on taipir's own writes while leaving hand-edited files alone — rejected: taipir should not assume what the user wants, and unknown values are as legitimate as unset ones.
- Build warnings for dangling references and for empty lane files — rejected: finding these is left to the user, through the unassigned filter.
- A task-level completion marker (tag or `status`) so lane-less tasks can count as complete — rejected: a second completion concept on tasks, left to project-specific skills.
- Reading both the legacy and new layouts — rejected: lanes would have two sources of truth indefinitely.
- Enforcing lane-to-lane transitions (a state machine declared in lane frontmatter) — deferred: the lane file is where transitions would go, but nothing validates lane moves today and `order` is defined as display position so adding them later redefines nothing.

## Status

accepted
