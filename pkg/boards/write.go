package boards

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// This file is the package's write surface. It is deliberately small: just
// what `taipir init` and `taipir migrate` need to lay a board down. Boards
// and lanes are otherwise edited by hand, as files.

// ValidName reports whether name can be a single directory entry, so that
// a board or lane name can never address a path outside its parent.
func ValidName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`+"\x00")
}

// ValidLaneName reports whether name can be a lane: a ValidName other than
// "board", which is taken by the board's own board.md.
func ValidLaneName(name string) bool {
	return ValidName(name) && name != boardFileStem
}

// Dir returns the directory of the board called board. It is for showing
// the path to a person; read and write boards through this package.
func Dir(boardsDir, board string) string {
	return filepath.Join(boardsDir, board)
}

// Create makes the board called board, with no lanes. created is false,
// with a nil error, when something already exists where the board's
// directory would go: an existing board is left exactly as it is.
func Create(boardsDir, board string) (created bool, err error) {
	if !ValidName(board) {
		return false, fmt.Errorf("board name %q cannot be a directory name", board)
	}
	dir := Dir(boardsDir, board)
	if _, err := os.Stat(dir); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("checking board directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("creating board directory: %w", err)
	}
	return true, nil
}

// WriteLane writes lane's flat Lane file on the board called board,
// creating the board if need be and replacing a flat Lane file already
// there: Order and Completed become its frontmatter, Workflow its body.
func WriteLane(boardsDir, board string, lane Lane) error {
	if !ValidName(board) {
		return fmt.Errorf("board name %q cannot be a directory name", board)
	}
	if !ValidLaneName(lane.Name) {
		return fmt.Errorf("lane name %q cannot be a Lane file name (%q is reserved for %s)", lane.Name, boardFileStem, boardFileStem+laneExt)
	}
	frontmatter, err := marshalFrontmatter(struct {
		Order     *int `yaml:"order,omitempty"`
		Completed bool `yaml:"completed,omitempty"`
	}{lane.Order, lane.Completed})
	if err != nil {
		return err
	}
	if frontmatter == "" {
		if first, _, _ := strings.Cut(lane.Workflow, "\n"); isFence(first) {
			// Without a block of its own, a workflow that opens with a
			// fence would be read back as the lane's settings.
			frontmatter = "---\n---\n"
		}
	}
	content := frontmatter
	if frontmatter != "" && lane.Workflow != "" {
		content += "\n"
	}
	content += lane.Workflow
	return writeFile(filepath.Join(Dir(boardsDir, board), lane.Name+laneExt), content)
}

// WriteBoardFile writes the board.md of the board called board, creating
// the board if need be. An empty prefix or description is left out.
func WriteBoardFile(boardsDir, board, prefix, description string) error {
	if !ValidName(board) {
		return fmt.Errorf("board name %q cannot be a directory name", board)
	}
	frontmatter, err := marshalFrontmatter(struct {
		Prefix      string `yaml:"prefix,omitempty"`
		Description string `yaml:"description,omitempty"`
	}{prefix, description})
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(Dir(boardsDir, board), boardFileStem+laneExt), frontmatter)
}

// marshalFrontmatter renders fields as a fenced YAML frontmatter block, or
// "" when every field is empty.
func marshalFrontmatter(fields any) (string, error) {
	data, err := yaml.Marshal(fields)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(data)) == "{}" {
		return "", nil
	}
	return "---\n" + string(data) + "---\n", nil
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}
