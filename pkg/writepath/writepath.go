// Package writepath owns the "write the task file, then sync to the DB"
// invariant (see the "Write path" glossary entry in CONTEXT.md): the
// markdown file is the source of truth, and the SQLite index is a derived
// projection that must never get further ahead of the file than a failed
// sync leaves it.
package writepath

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/task"
)

// ErrTaskExists indicates Create was asked to write a task whose file
// already exists on disk. Callers can check for it with errors.Is and map
// it to their own status code or message.
var ErrTaskExists = errors.New("task already exists")

// Create writes a new task file under targetDir and syncs it to the store.
// It sets t.FilePath as a side effect. If a file already exists at the
// computed path, it returns an error wrapping ErrTaskExists and leaves the
// existing file untouched. If the file write succeeds but the subsequent
// Upsert fails, Create removes the file it just wrote (safe, since nothing
// existed there before) and returns the Upsert error; if that removal also
// fails, it returns a single combined error naming the orphaned file's path.
func Create(targetDir string, t *task.Task, s store.Store) error {
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("creating board directory: %w", err)
	}

	filePath := filepath.Join(targetDir, t.Name+".md")
	if _, err := os.Stat(filePath); err == nil {
		return fmt.Errorf("%w: %s", ErrTaskExists, filePath)
	}

	t.FilePath = filePath
	if err := os.WriteFile(filePath, []byte(task.Format(*t)), 0644); err != nil {
		return fmt.Errorf("writing task file: %w", err)
	}

	if err := s.Upsert(t); err != nil {
		if rmErr := os.Remove(filePath); rmErr != nil {
			return fmt.Errorf("syncing task to database: %v; additionally failed to remove orphaned file %s: %v", err, filePath, rmErr)
		}
		return fmt.Errorf("syncing task to database: %w", err)
	}

	return nil
}

// Update writes t (whose FilePath the caller has already set from the
// existing DB record) to disk and syncs it to the store. If the Upsert
// fails, Update does not touch the file — the newly written content stays
// in place, since the markdown file is the source of truth and a stale DB
// index is recoverable via 'taipir sync'/'taipir build', but destroying a
// just-written edit is not. See docs/adr/0007-write-path-rollback-asymmetry.md.
func Update(t *task.Task, s store.Store) error {
	if err := os.WriteFile(t.FilePath, []byte(task.Format(*t)), 0644); err != nil {
		return fmt.Errorf("writing task file: %w", err)
	}

	if err := s.Upsert(t); err != nil {
		return fmt.Errorf("syncing task to database: %w", err)
	}

	return nil
}
