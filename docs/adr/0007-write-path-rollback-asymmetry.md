# Create rolls back a failed sync; Update does not

`pkg/writepath` centralizes the "write the task file, then sync to the DB" invariant (see the "Write path" glossary entry in GLOSSARY.md) that was previously duplicated across `handleCreateTask`, `handleUpdateTask`, `handlePatchTask`, and `cmd/create.go`. `Create` and `Update` handle a failed `store.Upsert` differently, and the difference is deliberate rather than an inconsistency to fix.

`Create` writes a brand-new file and then syncs it. If the sync fails, nothing about the file existed before this call — there is no prior state to preserve — so `Create` deletes the file it just wrote and returns the `Upsert` error. Leaving an unsynced file behind would mean a file exists on disk with no matching DB row, silently invisible to every query path until the next `taipir build`.

`Update` writes new content over an existing file (whose path came from the DB record the caller already looked up) and then syncs it. If the sync fails here, the file already had a prior version, and that prior version is now gone from disk — there is no "before" to restore without keeping a backup copy in memory. The markdown file is the source of truth (CLAUDE.md); a stale DB index is recoverable by re-running `taipir sync`/`taipir build`, but silently discarding a just-written edit to make the file match a stale index would destroy the one thing that can't be regenerated. So `Update` leaves the new content in place and simply surfaces the error, trusting the caller (and the next sync/build) to reconcile the index.

The two functions could have shared a single rollback-on-failure code path, but that would mean either always deleting on failure (destroying edits on `Update`) or never deleting on failure (leaving orphaned files behind on `Create`). Two separate functions, not a shared one with a flag, keeps each behavior obviously correct at its call site instead of hidden behind a boolean.

## Status

accepted
