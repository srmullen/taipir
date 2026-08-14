// Package laneworkflow reads lane workflow docs: filesystem-convention
// markdown files at <boardDir>/workflows/<lane>.md describing how a
// specific board's lane is meant to be used. See
// docs/adr/0026-lane-workflow-docs.md.
package laneworkflow

import (
	"os"
	"path/filepath"
)

// path returns the on-disk location of lane's workflow doc within boardDir.
func path(boardDir, lane string) string {
	return filepath.Join(boardDir, "workflows", lane+".md")
}

// Read reads the lane workflow doc for lane within boardDir, an
// already-resolved board directory (tasks_dir for the default board, or a
// named board's own directory). Returns ok=false, err=nil when no workflow
// file exists for that lane — a distinct, non-error outcome from a real
// read failure, which is returned via err.
func Read(boardDir, lane string) (content string, ok bool, err error) {
	data, err := os.ReadFile(path(boardDir, lane))
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	return string(data), true, nil
}

// Exists reports whether a lane workflow doc exists for lane within
// boardDir, via a stat-only check that avoids reading file content.
func Exists(boardDir, lane string) bool {
	_, err := os.Stat(path(boardDir, lane))
	return err == nil
}
