// Package writepath owns the "write the task file, then sync to the DB"
// invariant (see the "Write path" glossary entry in GLOSSARY.md): the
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

// ErrExists indicates CreateFile was asked to write to a path that already
// has a file. Callers can check for it with errors.Is.
var ErrExists = errors.New("file already exists")

// ErrTaskExists indicates Create was asked to write a task whose file
// already exists on disk. Callers can check for it with errors.Is and map
// it to their own status code or message.
var ErrTaskExists = errors.New("task already exists")

// CreateFile writes content to a new file at filePath (creating dir first)
// and syncs it via upsert, generalizing the write-then-sync invariant this
// package centralizes (see the package doc) for entities other than Task
// that follow the same shape — e.g. taipir user create. If filePath already
// exists, it returns an error wrapping ErrExists and leaves the existing
// file untouched. If the write succeeds but upsert fails, CreateFile
// removes the file it just wrote (safe, since nothing existed there before)
// and returns the upsert error; if that removal also fails, it returns a
// single combined error naming the orphaned file's path.
func CreateFile(dir, filePath, content string, upsert func() error) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	if _, err := os.Stat(filePath); err == nil {
		return fmt.Errorf("%w: %s", ErrExists, filePath)
	}

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	if err := upsert(); err != nil {
		if rmErr := os.Remove(filePath); rmErr != nil {
			return fmt.Errorf("syncing to database: %v; additionally failed to remove orphaned file %s: %v", err, filePath, rmErr)
		}
		return fmt.Errorf("syncing to database: %w", err)
	}

	return nil
}

// Create writes a new task file under targetDir and syncs it to the store.
// It sets t.FilePath as a side effect. If a file already exists at the
// computed path, it returns an error wrapping ErrTaskExists and leaves the
// existing file untouched. If the file write succeeds but the subsequent
// Upsert fails, Create removes the file it just wrote (safe, since nothing
// existed there before) and returns the Upsert error; if that removal also
// fails, it returns a single combined error naming the orphaned file's path.
func Create(targetDir string, t *task.Task, s store.Store) error {
	filePath := filepath.Join(targetDir, t.Name+".md")
	t.FilePath = filePath

	if err := CreateFile(targetDir, filePath, task.Format(*t), func() error { return s.Upsert(t) }); err != nil {
		if errors.Is(err, ErrExists) {
			return fmt.Errorf("%w: %s", ErrTaskExists, filePath)
		}
		return err
	}

	return nil
}

// UpdateFile writes content to the already-existing file at filePath and
// syncs it via upsert, generalizing the update half of the write-then-sync
// invariant (see the package doc and CreateFile) for entities other than
// Task that follow the same shape — e.g. the User HTTP handlers. If the
// write succeeds but upsert fails, UpdateFile does not touch the file — the
// newly written content stays in place, since the markdown file is the
// source of truth and a stale DB index is recoverable via 'taipir
// sync'/'taipir build', but destroying a just-written edit is not. See
// docs/adr/0007-write-path-rollback-asymmetry.md.
func UpdateFile(filePath, content string, upsert func() error) error {
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	if err := upsert(); err != nil {
		return fmt.Errorf("syncing to database: %w", err)
	}

	return nil
}

// Update writes t (whose FilePath the caller has already set from the
// existing DB record) to disk and syncs it to the store. See UpdateFile for
// the rollback-asymmetry rationale.
func Update(t *task.Task, s store.Store) error {
	return UpdateFile(t.FilePath, task.Format(*t), func() error { return s.Upsert(t) })
}
