package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/task"
)

// initBoardDefault is the board 'taipir init' scaffolds when --board is not
// given.
const initBoardDefault = "main"

// initLaneName is the one lane the scaffolded board starts with.
const initLaneName = "todo"

// initLaneTemplate is the scaffolded todo Lane file. Its body — the Lane
// workflow — teaches the project owner how to shape the board. BOARD_DIR is
// replaced with the board's directory (relative to the project root,
// slash-separated) and BOARD with the board's name.
const initLaneTemplate = `---
order: 1
---

# todo

Work that is ready to be picked up. This is the only lane ~taipir init~
created: replace or extend it with the lanes this project actually needs.

## How lanes work

A lane is a file. Every lane of this board is a Markdown file in the board's
directory, ~BOARD_DIR/~, and a lane exists if and only if its Lane file does.
There is no list of lanes anywhere else: add a file to add a lane, delete or
rename a file to remove or rename one.

A Lane file takes one of two forms:

- ~BOARD_DIR/<lane>.md~ — a single file, enough for most lanes.
- ~BOARD_DIR/<lane>/lane.md~ — a directory of its own, for a lane that
  needs scripts or other files next to its workflow. If both forms exist for
  the same lane, this one wins.

~board~ is the one name a lane cannot have: ~BOARD_DIR/board.md~ is the
board's own optional file (~prefix~ and ~description~ frontmatter).

## Lane settings

A Lane file's optional YAML frontmatter configures the lane:

    ---
    order: 2
    completed: true
    ---

- ~order:~ — the lane's position on the board, lowest first. Lanes without
  an order come after those with one, sorted by name.
- ~completed:~ — set to ~true~ on a lane that means "finished" (for example
  ~done~). This is how taipir knows a task in that lane is complete.
  Defaults to ~false~.

Everything after the frontmatter is the Lane workflow: prose describing how
the lane is meant to be used — what a task needs to enter it, what to do
while it is there, and when and where it moves next. An empty file is still
a lane. Read a lane's workflow with ~taipir lane workflow <lane> --board BOARD~.

## Adding lanes for this project

1. Decide the stages work passes through here (for example ~backlog~,
   ~in-progress~, ~review~, ~done~).
2. Create one Lane file per stage in ~BOARD_DIR/~, give each an ~order~, and
   mark the finishing lane(s) ~completed: true~.
3. Write each lane's workflow in the body of its file.
4. Put a task in a lane by setting ~board: BOARD~ and ~lane: <lane>~ in its
   frontmatter. taipir never validates those values, so move any tasks off a
   lane before deleting or renaming its file.

Then rewrite this file to describe what ~todo~ means in this project — or
delete it if the project has no such lane.
`

// initSeedTaskBody is the body of the scaffolded seed task, with the same
// placeholders as initLaneTemplate.
const initSeedTaskBody = `
This project was just created by ~taipir init~. Its board, ~BOARD~, has a
single ~todo~ lane. Shape the board to fit how work actually flows here.

- [ ] Read the ~todo~ lane's workflow, which explains how lanes are defined:
      ~taipir lane workflow todo --board BOARD~
- [ ] Decide which lanes this project needs
- [ ] Create a Lane file for each one in ~BOARD_DIR/~, with its ~order~ and,
      for finishing lanes, ~completed: true~
- [ ] Write each lane's workflow in the body of its Lane file
- [ ] Rewrite or remove the starter ~todo~ lane
- [ ] Move this task to a completed lane
`

// renderInitTemplate fills a scaffold template's placeholders. Templates
// write Markdown code spans with ~ so they can live in a Go raw string.
func renderInitTemplate(tmpl, boardDir, board string) string {
	return strings.NewReplacer("~", "`", "BOARD_DIR", boardDir, "BOARD", board).Replace(tmpl)
}

// validInitBoardName reports whether name can be a board: a single
// directory name directly inside boards_dir.
func validInitBoardName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

// scaffoldBoard gives a new project somewhere to put tasks: a board called
// board holding a single todo Lane file, and a seed task on that board and
// lane asking for the project's lanes to be defined. It never touches a
// board that already exists — if the board's directory is there, the board
// is the owner's to shape and nothing (seed task included) is written.
func scaffoldBoard(root string, cfg *config.Config, board string) error {
	boardDir := filepath.Join(cfg.BoardsDir, board)
	if _, err := os.Stat(boardDir); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("checking board directory: %w", err)
	}
	if err := os.MkdirAll(boardDir, 0755); err != nil {
		return fmt.Errorf("creating board directory: %w", err)
	}

	// The docs name the board's directory the way the owner would type it
	// from the project root.
	shownDir := boardDir
	if rel, err := filepath.Rel(root, boardDir); err == nil {
		shownDir = rel
	}
	shownDir = filepath.ToSlash(shownDir)

	lanePath := filepath.Join(boardDir, initLaneName+".md")
	if err := os.WriteFile(lanePath, []byte(renderInitTemplate(initLaneTemplate, shownDir, board)), 0644); err != nil {
		return fmt.Errorf("writing %s: %w", lanePath, err)
	}

	name, err := task.SuggestName(cfg.TasksDir, board)
	if err != nil {
		return err
	}
	seedPath := filepath.Join(cfg.TasksDir, name+".md")
	if _, err := os.Stat(seedPath); err == nil {
		return nil
	}
	seed := task.Task{
		Name:        name,
		Description: "Define this project's lanes and write their workflows",
		Board:       board,
		Lane:        initLaneName,
		CreatedAt:   time.Now().Format("2006-01-02"),
		CreatedBy:   "taipir",
		BodyMD:      renderInitTemplate(initSeedTaskBody, shownDir, board),
	}
	if err := os.WriteFile(seedPath, []byte(task.Format(seed)), 0644); err != nil {
		return fmt.Errorf("writing %s: %w", seedPath, err)
	}
	return nil
}
