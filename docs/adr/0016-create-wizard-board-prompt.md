# `taipir create`'s interactive wizard prompts for board only when more than one exists

`taipir create` already accepted `--board` as a flag, resolved via `Config.ResolveBoard`, but had no interactive equivalent — omitting the flag silently fell through to the unnamed default board. Every other field the wizard needs (name, description, lane) has a prompt when its flag is empty; board didn't, which meant the only way to create a task under a named board was to already know its name and pass it as a flag.

A numbered "Board:" prompt was added, matching the existing `promptLane` style (`Default` listed first, then each configured named board), and using the same `Default` label the web UI's `boardLabel()` already uses for the empty-string board — one naming convention across CLI and web. It runs first, before name/description/lane, because the resolved board determines both the lane list (`bc.Lanes.Names()`) and whether a name gets auto-suggested.

The prompt only appears when a project has more than one board configured (`len(cfg.Boards) > 0`, since the default board always implicitly exists). Most projects — including this repo's own tasks — have zero named boards, just the implicit default; asking a question with only one possible answer would be pure friction on the common path. The prompt appears automatically once a project adds a second board, with no config flag needed to opt in.

Separately, `SuggestName`'s prefix-based auto-naming (e.g. `gh-42`) was previously gated on `board != ""` coming specifically from the `--board` flag, evaluated before the interactive prompts ran. That meant picking a named board interactively (impossible before this change) would have skipped name suggestion even though the flag path got it. The gate now runs after board is resolved from either source, so suggestion behaves identically regardless of how the board was specified. The default board still never gets a suggested name, since only `BoardConfig` (named boards) carries a `Prefix`.

## Considered Options

- Always show the board prompt, even with only the default board — rejected: an extra keystroke on every `taipir create` run for a question with a single, foregone answer.
- Free-text board name entry instead of a numbered menu — rejected: no discoverability of what boards actually exist; a typo just fails `ResolveBoard`'s validation instead of being preventable up front.
- Leaving name-suggestion flag-only, not extending it to the interactive path — rejected: would make the wizard path a strictly worse experience than the flag path for no reason tied to any actual constraint.

## Status

accepted
