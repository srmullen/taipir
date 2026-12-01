# Board membership is directory-based, not a frontmatter field

A board could have been a `board:` field on each task's frontmatter (flat storage, explicit per-file) or a subdirectory of `tasks_dir` (positional, implicit from location). We chose directory-per-board: no schema change to the task parser, natural git/filesystem boundaries when browsing a shared tasks repo, and no risk of a mistyped field silently orphaning a task from its board. The trade-off is that moving a task between boards is a file move rather than an edit, and a board's identity is coupled to its directory name.

## Status

superseded by ADR-0028
