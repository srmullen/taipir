// Package boards reads a boards directory: every subdirectory is a Board,
// and a board's Lanes are defined by its Lane files. It is the only package
// that knows the directory's layout — the paths, the reserved "board" name
// and the frontmatter format — so it also holds the few helpers that write
// one (write.go), for `taipir init` and `taipir migrate`. It is stateless
// and reads disk on every call. See
// docs/adr/0028-filesystem-defined-boards-and-lanes.md.
//
//	<boardsDir>/<board>/board.md        optional: prefix + description
//	<boardsDir>/<board>/<lane>.md       flat Lane file
//	<boardsDir>/<board>/<lane>/lane.md  directory Lane file (wins over flat)
package boards

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"gopkg.in/yaml.v3"
)

// Board is one subdirectory of a boards directory.
type Board struct {
	// Name is the board's directory name.
	Name string
	// Prefix is board.md's `prefix`, or Name when that is absent.
	Prefix string
	// Description is board.md's `description`, or "".
	Description string
	// Lanes are the board's lanes in display order: lanes with an Order
	// ascending (ties by name), then lanes without one by name.
	Lanes []Lane
}

// Lane is one column of a board, defined by a Lane file.
type Lane struct {
	Name string
	// Order is the Lane file's `order`, or nil when it sets none.
	Order *int
	// Completed is the Lane file's `completed`, default false.
	Completed bool
	// Workflow is the Lane file's body, without its frontmatter.
	Workflow string
}

// LaneRef names one lane of one board. A lane belongs to a single board,
// so a lane name means nothing without the board it is on.
type LaneRef struct {
	Board string
	Lane  string
}

// ExistingLanes returns every lane of every board in boardsDir, boards by
// name and each board's lanes in display order. A task is on an existing
// lane when its own board and lane are one of them.
func ExistingLanes(boardsDir string) ([]LaneRef, error) {
	return laneRefs(boardsDir, func(Lane) bool { return true })
}

// CompletedLanes returns the ExistingLanes that are marked `completed`. A
// task is finished when its own board and lane are one of them, which a
// task with no board, no lane, or a dangling reference never is.
func CompletedLanes(boardsDir string) ([]LaneRef, error) {
	return laneRefs(boardsDir, func(l Lane) bool { return l.Completed })
}

func laneRefs(boardsDir string, keep func(Lane) bool) ([]LaneRef, error) {
	all, err := List(boardsDir)
	if err != nil {
		return nil, err
	}
	var refs []LaneRef
	for _, b := range all {
		for _, l := range b.Lanes {
			if keep(l) {
				refs = append(refs, LaneRef{Board: b.Name, Lane: l.Name})
			}
		}
	}
	return refs, nil
}

// List returns every board in boardsDir, sorted by name. A boardsDir that
// does not exist, or holds no subdirectories, yields zero boards.
func List(boardsDir string) ([]Board, error) {
	entries, err := os.ReadDir(boardsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var out []Board
	for _, e := range entries {
		b, ok, err := Get(boardsDir, e.Name())
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Get returns the board called name in boardsDir. ok is false, with a nil
// error, when there is no such board — distinct from a board that exists
// and has no lanes, which is returned with ok true and empty Lanes.
func Get(boardsDir, name string) (board Board, ok bool, err error) {
	if !ValidName(name) {
		return Board{}, false, nil
	}
	dir := filepath.Join(boardsDir, name)
	if isDir, err := statIsDir(dir); err != nil || !isDir {
		return Board{}, false, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return Board{}, false, err
	}
	// Collect candidate lane names from both Lane file forms; readLane
	// decides whether each really is a lane and which form wins.
	seen := map[string]bool{}
	lanes := []Lane{}
	for _, e := range entries {
		candidate := e.Name()
		if !e.IsDir() {
			stem, isMD := strings.CutSuffix(candidate, laneExt)
			if !isMD {
				continue
			}
			candidate = stem
		}
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		l, ok, err := readLane(dir, candidate)
		if err != nil {
			return Board{}, false, err
		}
		if ok {
			lanes = append(lanes, l)
		}
	}
	sort.Slice(lanes, func(i, j int) bool { return laneLess(lanes[i], lanes[j]) })

	board = Board{Name: name, Prefix: name, Lanes: lanes}
	if err := readBoardFile(dir, &board); err != nil {
		return Board{}, false, err
	}
	return board, true, nil
}

// laneLess is lane display order: lanes with an Order first, ascending,
// then lanes without one; ties in either group break by name.
func laneLess(a, b Lane) bool {
	switch {
	case a.Order != nil && b.Order != nil && *a.Order != *b.Order:
		return *a.Order < *b.Order
	case (a.Order == nil) != (b.Order == nil):
		return a.Order != nil
	}
	return a.Name < b.Name
}

// readBoardFile applies the optional board.md in dir to board.
func readBoardFile(dir string, board *Board) error {
	p := filepath.Join(dir, boardFileStem+laneExt)
	data, err := os.ReadFile(p)
	if err != nil {
		if notThere(err) {
			return nil
		}
		return err
	}
	var fm struct {
		Prefix      string `yaml:"prefix"`
		Description string `yaml:"description"`
	}
	frontmatter, _ := splitFrontmatter(string(data))
	if err := yaml.Unmarshal([]byte(frontmatter), &fm); err != nil {
		return fmt.Errorf("parsing frontmatter in %s: %w", p, err)
	}
	if fm.Prefix != "" {
		board.Prefix = fm.Prefix
	}
	board.Description = fm.Description
	return nil
}

// GetLane returns the lane called lane on the board called board. ok is
// false, with a nil error, when the board or the lane does not exist —
// distinct from a lane whose Lane file is empty, which is returned with ok
// true and an empty Workflow.
func GetLane(boardsDir, board, lane string) (l Lane, ok bool, err error) {
	if !ValidName(board) {
		return Lane{}, false, nil
	}
	dir := filepath.Join(boardsDir, board)
	if isDir, err := statIsDir(dir); err != nil || !isDir {
		return Lane{}, false, err
	}
	return readLane(dir, lane)
}

const (
	laneExt = ".md"
	// boardFileStem is the one name a lane cannot have: board.md is the
	// board's own file.
	boardFileStem = "board"
	// dirLaneFile is the Lane file's name in the directory form.
	dirLaneFile = "lane.md"
)

// readLane reads the lane called name from boardDir, preferring the
// directory form (<name>/lane.md) over the flat form (<name>.md).
func readLane(boardDir, name string) (Lane, bool, error) {
	if !ValidLaneName(name) {
		return Lane{}, false, nil
	}
	for _, p := range []string{
		filepath.Join(boardDir, name, dirLaneFile),
		filepath.Join(boardDir, name+laneExt),
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			if notThere(err) {
				continue
			}
			return Lane{}, false, err
		}
		var fm struct {
			Order     *int `yaml:"order"`
			Completed bool `yaml:"completed"`
		}
		frontmatter, body := splitFrontmatter(string(data))
		if err := yaml.Unmarshal([]byte(frontmatter), &fm); err != nil {
			return Lane{}, false, fmt.Errorf("parsing frontmatter in %s: %w", p, err)
		}
		return Lane{Name: name, Order: fm.Order, Completed: fm.Completed, Workflow: body}, true, nil
	}
	return Lane{}, false, nil
}

// splitFrontmatter separates a leading YAML frontmatter block — a first
// line of "---" through the next "---" line — from the body after it,
// dropping the blank lines between the two. Content without such a block
// (including an opening "---" that is never closed) is all body.
func splitFrontmatter(content string) (frontmatter, body string) {
	first, rest, _ := strings.Cut(content, "\n")
	if !isFence(first) {
		return "", content
	}
	for start := 0; start < len(rest); {
		line, after, _ := strings.Cut(rest[start:], "\n")
		if isFence(line) {
			return rest[:start], strings.TrimLeft(after, "\r\n")
		}
		start += len(line) + 1
	}
	return "", content
}

func isFence(line string) bool {
	return strings.TrimRight(line, " \t\r") == "---"
}

// statIsDir reports whether path is a directory; a missing path is false
// with a nil error.
func statIsDir(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if notThere(err) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

// notThere reports whether err means the path does not name a readable
// file: it is missing, a parent is not a directory, or it is itself a
// directory.
func notThere(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.EISDIR)
}
