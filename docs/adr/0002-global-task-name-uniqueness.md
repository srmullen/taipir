# Task names stay globally unique across all boards

With multiple boards, task names could have been namespaced per board (allowing the same name to repeat in different boards, resolved via a qualified `board/name` reference for cross-board links) or kept globally unique as they already are today. We chose global uniqueness: it requires no change to link validation, `depends-on`/`parent`/`related` resolution, or the SQLite `name` primary key, and it lets cross-board links work with the existing unqualified name syntax. The expected mitigation is the `<prefix>-<n>` naming convention (see board `prefix` config), which makes collisions across boards unlikely in practice. The trade-off: two boards can never each have a task literally named the same thing.

## Status

accepted
