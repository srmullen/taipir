package migrate

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"

	"srmullen/taipir/pkg/task"
)

// boardsDirComment is written above the boards_dir key migration adds.
const boardsDirComment = "# Directory of boards: one subdirectory per board, holding its Lane files"

// rewriteConfig returns the text of a legacy taipir.toml with the top-level
// `lanes` key and every `boards` key and table removed and, when boardsDir
// is not empty, a `boards_dir` key added. It edits the text rather than
// re-encoding it, so every other key, comment and blank line survives; a
// comment directly above a removed key or table goes with it. The result is
// checked to decode to exactly the original's other keys, so an input the
// editor misreads is an error rather than a silently damaged config.
func rewriteConfig(src, boardsDir string) (string, error) {
	out := editConfig(src, boardsDir)

	var before, after map[string]any
	if _, err := toml.Decode(src, &before); err != nil {
		return "", err
	}
	if _, err := toml.Decode(out, &after); err != nil {
		return "", fmt.Errorf("rewritten config does not parse: %w", err)
	}
	delete(before, "lanes")
	delete(before, "boards")
	if boardsDir != "" {
		before["boards_dir"] = boardsDir
	}
	if !reflect.DeepEqual(before, after) {
		return "", fmt.Errorf("could not remove the legacy keys without disturbing the rest of the file")
	}
	return out, nil
}

func editConfig(src, boardsDir string) string {
	lines := strings.SplitAfter(src, "\n")
	// Lines added to the file end the way its own first line does.
	eol := "\n"
	if strings.HasSuffix(lines[0], "\r\n") {
		eol = "\r\n"
	}
	if n := len(lines); lines[n-1] == "" {
		lines = lines[:n-1]
	} else {
		lines[n-1] += eol
	}

	var out []string
	// squeeze is set after a removal so the blank lines that surrounded the
	// removed text collapse into one.
	squeeze := false
	emit := func(ls []string) {
		for _, l := range ls {
			if isBlank(l) {
				if squeeze && (len(out) == 0 || isBlank(out[len(out)-1])) {
					continue
				}
			} else {
				squeeze = false
			}
			out = append(out, l)
		}
	}

	// pending holds the comment lines directly above the line being read:
	// they stay or go with whatever follows them. Inside a removed table it
	// also holds blank lines, since those belong to the table.
	var pending []string
	top := true        // before the first table header
	inRemoved := false // inside a [boards...] table
	afterTasksDir := -1
	topEnd := -1

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			if inRemoved {
				pending = append(pending, line)
				continue
			}
			emit(pending)
			pending = nil
			emit([]string{line})
		case strings.HasPrefix(trimmed, "#"):
			pending = append(pending, line)
		case strings.HasPrefix(trimmed, "["):
			inRemoved = firstKey(strings.TrimLeft(trimmed, "[")) == "boards"
			top = false
			if inRemoved {
				pending = nil
				squeeze = true
				continue
			}
			if topEnd < 0 {
				topEnd = len(out)
			}
			emit(pending)
			pending = nil
			emit([]string{line})
		default:
			end := statementEnd(lines, i)
			stmt := lines[i : end+1]
			i = end
			key := firstKey(trimmed)
			if inRemoved || (top && (key == "lanes" || key == "boards")) {
				pending = nil
				squeeze = true
				continue
			}
			emit(pending)
			pending = nil
			emit(stmt)
			if top && key == "tasks_dir" {
				afterTasksDir = len(out)
			}
		}
	}
	emit(pending)
	for len(out) > 0 && isBlank(out[len(out)-1]) {
		out = out[:len(out)-1]
	}

	if boardsDir != "" {
		// boards_dir goes beside tasks_dir, or failing that at the end of
		// the top-level keys: anywhere later would put it inside a table.
		at := afterTasksDir
		if at < 0 {
			at = topEnd
		}
		if at < 0 || at > len(out) {
			at = len(out)
		}
		var block []string
		if at > 0 && !isBlank(out[at-1]) {
			block = append(block, eol)
		}
		block = append(block, boardsDirComment+eol, "boards_dir = "+strconv.Quote(boardsDir)+eol)
		if at < len(out) && !isBlank(out[at]) {
			block = append(block, eol)
		}
		out = append(out[:at:at], append(block, out[at:]...)...)
	}
	return strings.Join(out, "")
}

func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

// firstKey returns the first segment of the (possibly dotted, possibly
// quoted) key that s starts with: "boards" for `boards.ops]`, `"boards".x =`
// and `boards = {`.
func firstKey(s string) string {
	s = strings.TrimLeft(s, " \t")
	if s == "" {
		return ""
	}
	if q := s[0]; q == '"' || q == '\'' {
		if end := strings.IndexByte(s[1:], q); end >= 0 {
			return s[1 : 1+end]
		}
		return s[1:]
	}
	if end := strings.IndexAny(s, ".=] \t\r\n"); end >= 0 {
		return s[:end]
	}
	return s
}

// statementEnd returns the index of the last line of the key/value
// statement starting at lines[start]: the same line unless its value is an
// array, inline table or multi-line string left open at the end of the
// line.
func statementEnd(lines []string, start int) int {
	depth := 0
	multi := "" // the delimiter of the multi-line string we are inside
	for i := start; i < len(lines); i++ {
		line := lines[i]
		for j := 0; j < len(line); j++ {
			if multi != "" {
				if strings.HasPrefix(line[j:], multi) {
					j += len(multi) - 1
					multi = ""
				} else if line[j] == '\\' && multi == `"""` {
					j++
				}
				continue
			}
			switch c := line[j]; c {
			case '#':
				j = len(line)
			case '"', '\'':
				if triple := strings.Repeat(string(c), 3); strings.HasPrefix(line[j:], triple) {
					multi = triple
					j += 2
					continue
				}
				for j++; j < len(line) && line[j] != c; j++ {
					if line[j] == '\\' && c == '"' {
						j++
					}
				}
			case '[', '{':
				depth++
			case ']', '}':
				depth--
			}
		}
		if depth <= 0 && multi == "" {
			return i
		}
	}
	return len(lines) - 1
}

// setBoard returns a task file's content with `board: <board>` in its
// frontmatter, placed where task.Format puts it (before `lane:`), and
// replacing any `board:` already there — the legacy layout ignored that
// key. Only that one line changes: keys taipir does not know, their order
// and the body are left as written.
func setBoard(content, board string) (string, error) {
	lines := strings.SplitAfter(content, "\n")
	open := 0
	for open < len(lines) && isBlank(lines[open]) {
		open++
	}
	if open == len(lines) || strings.TrimSpace(lines[open]) != "---" {
		return "", fmt.Errorf("no frontmatter")
	}
	closing := -1
	for i := open + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closing = i
			break
		}
	}
	if closing < 0 {
		return "", fmt.Errorf("no closing '---' found for frontmatter")
	}

	eol := "\n"
	if strings.HasSuffix(lines[open], "\r\n") {
		eol = "\r\n"
	}
	value, err := yaml.Marshal(board)
	if err != nil {
		return "", err
	}
	boardLine := "board: " + strings.TrimSpace(string(value)) + eol

	at, replace := closing, 0
	for i := open + 1; i < closing; i++ {
		if strings.HasPrefix(lines[i], "board:") {
			at, replace = i, 1
			// A value continued on indented lines goes with its key.
			for at+replace < closing && strings.HasPrefix(lines[at+replace], " ") {
				replace++
			}
			break
		}
		if strings.HasPrefix(lines[i], "lane:") && at == closing {
			at = i
		}
	}

	var sb strings.Builder
	sb.WriteString(strings.Join(lines[:at], ""))
	sb.WriteString(boardLine)
	sb.WriteString(strings.Join(lines[at+replace:], ""))
	out := sb.String()

	parsed, err := task.Parse(out, "")
	if err != nil {
		return "", err
	}
	if parsed.Board != board {
		return "", fmt.Errorf("could not set board in frontmatter")
	}
	return out, nil
}
