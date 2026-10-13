// Package migrate converts a project from the legacy layout — boards and
// lanes declared in taipir.toml, tasks in per-board directories, lane
// workflows in workflows/<lane>.md side files — to the filesystem-defined
// layout of docs/adr/0028-filesystem-defined-boards-and-lanes.md. It is the
// only code that reads the legacy layout.
package migrate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrNotLegacy means the project's taipir.toml has no legacy `lanes` or
// `boards` key, so there is nothing to migrate.
var ErrNotLegacy = errors.New("nothing to migrate")

// Options are the choices migration cannot make for the user.
type Options struct {
	// DefaultBoard names the board that receives the old default board's
	// lanes and tasks. It is required when taipir.toml declares top-level
	// lanes or tasks_dir directly holds tasks.
	DefaultBoard string
	// BoardsDir, if set, is the absolute path to use as boards_dir. Left
	// empty, boards_dir is a directory called "boards" beside tasks_dir.
	BoardsDir string
}

// Result describes what a migration did.
type Result struct {
	// ConfigPath is the taipir.toml that was rewritten.
	ConfigPath string
	// TasksDir is the flat directory now holding every task.
	TasksDir string
	// BoardsDir is boards_dir as written to taipir.toml.
	BoardsDir string
	// Boards are the boards created, the old default board first.
	Boards []BoardResult
	// Notes are things left as they were that the user may want to look at.
	Notes []string
}

// BoardResult is one board created by a migration.
type BoardResult struct {
	Name  string
	Lanes int
	Tasks int
}

// Tasks returns how many tasks the migration assigned to a board.
func (r *Result) Tasks() int {
	n := 0
	for _, b := range r.Boards {
		n += b.Tasks
	}
	return n
}

// Run migrates the project whose legacy taipir.toml is in rootDir. Every
// check runs before the first write, so an error other than a failed write
// means the project is untouched. Run does not rebuild the index.
func Run(rootDir string, opts Options) (*Result, error) {
	p, err := newPlan(rootDir, opts)
	if err != nil {
		return nil, err
	}
	if err := p.apply(); err != nil {
		return nil, fmt.Errorf("migration stopped part-way, %s has not been rewritten: %w", p.result.ConfigPath, err)
	}
	return p.result, nil
}

// oldBoard is a board of the legacy layout.
type oldBoard struct {
	name string
	// dir held the board's task files and its workflows/ directory.
	dir string
	// prefix is the old effective task-name prefix.
	prefix string
	lanes  []string
}

// plan is a fully-checked migration: the files to write and the legacy
// files they replace.
type plan struct {
	writes []fileWrite
	// removes are files whose content has moved into a write.
	removes []string
	// rmdirs are directories to remove if the migration emptied them.
	rmdirs []string
	// config is the rewritten taipir.toml, written last so that a failure
	// part-way leaves a config no other command will half-read.
	config fileWrite
	result *Result
}

type fileWrite struct {
	path    string
	content string
}

func newPlan(rootDir string, opts Options) (*plan, error) {
	configPath := filepath.Join(rootDir, "taipir.toml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	cfg, err := readLegacy(configPath, data)
	if err != nil {
		return nil, err
	}
	if !cfg.hasLanes && !cfg.hasBoards {
		return nil, fmt.Errorf("%w: %s has no legacy 'lanes' or 'boards' keys", ErrNotLegacy, configPath)
	}

	tasksDir := abs(rootDir, cfg.TasksDir)
	p := &plan{result: &Result{ConfigPath: configPath, TasksDir: tasksDir}}

	// Where boards go.
	boardsDirValue := "" // what to add to taipir.toml; "" when already there
	boardsDir := abs(rootDir, cfg.BoardsDir)
	switch {
	case cfg.BoardsDir != "" && opts.BoardsDir != "":
		return nil, fmt.Errorf("%s already sets boards_dir to %q; drop --boards-dir or remove the key", configPath, cfg.BoardsDir)
	case cfg.BoardsDir != "":
		p.result.BoardsDir = cfg.BoardsDir
	default:
		boardsDirValue = filepath.Join(filepath.Dir(cfg.TasksDir), "boards")
		if opts.BoardsDir != "" {
			boardsDirValue = opts.BoardsDir
			if rel, err := filepath.Rel(rootDir, opts.BoardsDir); err == nil && filepath.IsLocal(rel) {
				boardsDirValue = rel
			}
		}
		boardsDirValue = filepath.ToSlash(boardsDirValue)
		boardsDir = abs(rootDir, boardsDirValue)
		p.result.BoardsDir = boardsDirValue
	}
	if entries, err := os.ReadDir(boardsDir); err == nil && len(entries) > 0 {
		return nil, fmt.Errorf("boards directory %s already has content; every directory in it would become a board. Empty it, or choose another with --boards-dir", boardsDir)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("reading boards directory: %w", err)
	}

	// The old boards: the default board, when it is in use, then the named
	// boards by name.
	defaultTasks, err := taskFiles(tasksDir)
	if err != nil {
		return nil, err
	}
	var olds []oldBoard
	if cfg.hasLanes || len(defaultTasks) > 0 || opts.DefaultBoard != "" {
		if opts.DefaultBoard == "" {
			return nil, fmt.Errorf("--default-board <name> is required: the default board has %s, and they need a named board to move to", describeDefaultBoard(cfg.hasLanes, len(defaultTasks)))
		}
		if _, clash := cfg.Boards[opts.DefaultBoard]; clash {
			return nil, fmt.Errorf("--default-board %q is already the name of a board in %s; choose another name", opts.DefaultBoard, configPath)
		}
		olds = append(olds, oldBoard{
			name:   opts.DefaultBoard,
			dir:    tasksDir,
			prefix: filepath.Base(tasksDir),
			lanes:  cfg.Lanes,
		})
	}
	names := make([]string, 0, len(cfg.Boards))
	for name := range cfg.Boards {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		b := cfg.Boards[name]
		dir := abs(tasksDir, b.Dir)
		if dir == tasksDir {
			return nil, fmt.Errorf("board %q uses tasks_dir itself as its directory, so its tasks cannot be told apart from the default board's", name)
		}
		prefix := b.Prefix
		if prefix == "" {
			prefix = filepath.Base(b.Dir)
		}
		olds = append(olds, oldBoard{name: name, dir: dir, prefix: prefix, lanes: b.Lanes})
	}

	completed := legacyCompletedLanes(cfg.Lanes)
	claimed := map[string]bool{} // directories under tasks_dir that were boards
	sources := map[string]string{}
	for _, b := range olds {
		if !validName(b.name) {
			return nil, fmt.Errorf("board name %q cannot be a directory name", b.name)
		}
		claimed[b.dir] = true
		newDir := filepath.Join(boardsDir, b.name)
		res := BoardResult{Name: b.name}

		if b.prefix != b.name {
			value, err := yaml.Marshal(b.prefix)
			if err != nil {
				return nil, err
			}
			p.write(filepath.Join(newDir, "board.md"), "---\nprefix: "+strings.TrimSpace(string(value))+"\n---\n")
		}

		// Lanes, with each one's workflow doc as its body.
		workflowsDir := filepath.Join(b.dir, "workflows")
		seen := map[string]bool{}
		for _, lane := range b.lanes {
			if seen[lane] {
				continue
			}
			seen[lane] = true
			if !validName(lane) || lane == "board" {
				return nil, fmt.Errorf("board %q: lane %q cannot be migrated: a lane is now a file called <lane>.md, and \"board\" is reserved for board.md; rename the lane first", b.name, lane)
			}
			res.Lanes++
			content := fmt.Sprintf("---\norder: %d\n", res.Lanes)
			if completed[lane] {
				content += "completed: true\n"
			}
			content += "---\n"
			doc := filepath.Join(workflowsDir, lane+".md")
			body, err := os.ReadFile(doc)
			switch {
			case err == nil:
				if text := strings.TrimLeft(string(body), "\r\n"); strings.TrimSpace(text) != "" {
					content += "\n" + text
				}
				p.removes = append(p.removes, doc)
			case !errors.Is(err, os.ErrNotExist):
				return nil, fmt.Errorf("reading lane workflow: %w", err)
			}
			p.write(filepath.Join(newDir, lane+".md"), content)
		}
		if len(seen) > 0 {
			p.rmdirs = append(p.rmdirs, workflowsDir)
		}
		if left, _ := taskFiles(workflowsDir); len(left) > 0 {
			for _, doc := range left {
				if !seen[strings.TrimSuffix(filepath.Base(doc), ".md")] {
					p.note("%s describes no lane of board %q and was left in place", doc, b.name)
				}
			}
		}

		// Tasks, into the flat tasks_dir with their board named.
		files := defaultTasks
		if b.dir != tasksDir {
			if files, err = taskFiles(b.dir); err != nil {
				return nil, err
			}
			p.rmdirs = append(p.rmdirs, b.dir)
		}
		for _, src := range files {
			dest := filepath.Join(tasksDir, filepath.Base(src))
			if other, taken := sources[dest]; taken {
				return nil, fmt.Errorf("%s and %s would both become %s; rename one of them first", other, src, dest)
			}
			sources[dest] = src
			content, err := os.ReadFile(src)
			if err != nil {
				return nil, fmt.Errorf("reading task: %w", err)
			}
			updated, err := setBoard(string(content), b.name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src, err)
			}
			p.write(dest, updated)
			if dest != src {
				p.removes = append(p.removes, src)
			}
			res.Tasks++
		}
		p.result.Boards = append(p.result.Boards, res)
	}

	// Directories of tasks that no board claimed were never indexed, and
	// still will not be: say so rather than guess a board for them.
	if entries, err := os.ReadDir(tasksDir); err == nil {
		for _, e := range entries {
			dir := filepath.Join(tasksDir, e.Name())
			if !e.IsDir() || claimed[dir] || e.Name() == "workflows" {
				continue
			}
			if stray, _ := taskFiles(dir); len(stray) > 0 {
				p.note("%s holds %d .md files but was not a board in taipir.toml; they were left in place and are not indexed", dir, len(stray))
			}
		}
	}

	rewritten, err := rewriteConfig(string(data), boardsDirValue)
	if err != nil {
		return nil, fmt.Errorf("rewriting %s: %w", configPath, err)
	}
	p.config = fileWrite{path: configPath, content: rewritten}
	return p, nil
}

func (p *plan) write(path, content string) {
	p.writes = append(p.writes, fileWrite{path: path, content: content})
}

func (p *plan) note(format string, args ...any) {
	p.result.Notes = append(p.result.Notes, fmt.Sprintf(format, args...))
}

func (p *plan) apply() error {
	for _, w := range p.writes {
		if err := os.MkdirAll(filepath.Dir(w.path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(w.path, []byte(w.content), 0644); err != nil {
			return err
		}
	}
	for _, path := range p.removes {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	for _, dir := range p.rmdirs {
		// Fails, as it should, on a directory that still holds something.
		if os.Remove(dir) != nil {
			if _, err := os.Stat(dir); err == nil {
				p.note("%s still holds files that are not tasks or lane workflows and was left in place", dir)
			}
		}
	}
	// The new layout's tasks_dir always exists, even with no tasks in it.
	if err := os.MkdirAll(p.result.TasksDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(p.config.path, []byte(p.config.content), 0644)
}

// taskFiles returns the .md files directly inside dir, sorted. A missing
// dir holds none: a legacy board's directory need not exist yet.
func taskFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}

func describeDefaultBoard(hasLanes bool, tasks int) string {
	switch {
	case hasLanes && tasks > 0:
		return fmt.Sprintf("lanes and %d tasks", tasks)
	case hasLanes:
		return "lanes"
	}
	return fmt.Sprintf("%d tasks", tasks)
}

// abs resolves path against base unless it is already absolute.
func abs(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

// validName reports whether name can be a single directory entry.
func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`+"\x00")
}
