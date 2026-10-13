package migrate

import (
	"strings"
	"testing"

	"srmullen/taipir/pkg/task"
)

const boardsDirKey = "# Directory of boards: one subdirectory per board, holding its Lane files\n" +
	"boards_dir = \"boards\"\n"

func TestEditConfig(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		boardsDir string
		want      string
	}{
		{
			name: "top-level lanes removed with its comment, other comments kept",
			src: `# Project config
tasks_dir = "tasks"
users_dir = "users"

# The lanes of the default board
lanes = ["todo", "done"]

db_path = ".taipir/index.db" # the index
`,
			want: `# Project config
tasks_dir = "tasks"
users_dir = "users"

db_path = ".taipir/index.db" # the index
`,
		},
		{
			name: "a comment set apart from a removed key by a blank line is kept",
			src: `# General notes

lanes = ["a"]
tasks_dir = "t"
`,
			want: `# General notes

tasks_dir = "t"
`,
		},
		{
			name: "multi-line lanes array, with comments and brackets inside it",
			src: `tasks_dir = "tasks"
lanes = [
  "todo",   # ready [not started
  "in-progress",
  "odd]name",
  "done",
]
users_dir = "users"
`,
			want: `tasks_dir = "tasks"
users_dir = "users"
`,
		},
		{
			name: "boards tables removed, other tables and their comments kept",
			src: `tasks_dir = "tasks"

[boards.ops]
dir = "ops"
lanes = ["a", "b"]

# Web board
[boards.web]
dir = "web"
prefix = "w"

# How tasks run
[executors.local]
script_dir = "scripts"
lanes = "kept: not a top-level key"
`,
			want: `tasks_dir = "tasks"

# How tasks run
[executors.local]
script_dir = "scripts"
lanes = "kept: not a top-level key"
`,
		},
		{
			name: "a boards table between two kept tables",
			src: `[executors.local]
script_dir = "scripts"

[boards.ops]
dir = "ops"

[executors.other]
script_dir = "other"
`,
			want: `[executors.local]
script_dir = "scripts"

[executors.other]
script_dir = "other"
`,
		},
		{
			name: "inline-table, dotted, quoted and array-of-tables boards forms",
			src: `boards = { ops = { dir = "ops" } }
tasks_dir = "tasks"
boards.web.dir = "web"
"boards".api.dir = "api"

[ boards.spaced ]
dir = "spaced"

[[boards.listed]]
dir = "listed"
`,
			want: `tasks_dir = "tasks"
`,
		},
		{
			name: "keys that merely start with a legacy name are kept",
			src: `lanes_note = "x"
boards_dir = "b"
lanes = ["a"]
`,
			want: `lanes_note = "x"
boards_dir = "b"
`,
		},
		{
			name: "a multi-line string is not read as config",
			src: `description = """
[boards.fake]
lanes = ["x"]
# not a comment
"""
lanes = ["a"]
`,
			want: `description = """
[boards.fake]
lanes = ["x"]
# not a comment
"""
`,
		},
		{
			name: "boards_dir inserted beside tasks_dir",
			src: `# Project config
tasks_dir = "tasks"
users_dir = "users"
lanes = ["todo"]
`,
			boardsDir: "boards",
			want: `# Project config
tasks_dir = "tasks"

` + boardsDirKey + `
users_dir = "users"
`,
		},
		{
			name: "boards_dir inserted before the first table when there is no tasks_dir",
			src: `lanes = ["a"]

# How tasks run
[executors.local]
script_dir = "s"
`,
			boardsDir: "boards",
			want: boardsDirKey + `
# How tasks run
[executors.local]
script_dir = "s"
`,
		},
		{
			name: "boards_dir after the last top-level key when there is no tasks_dir",
			src: `users_dir = "users"
lanes = ["a"]

[executors.local]
script_dir = "s"
`,
			boardsDir: "boards",
			want: `users_dir = "users"

` + boardsDirKey + `
[executors.local]
script_dir = "s"
`,
		},
		{
			name:      "a file of nothing but legacy keys, without a final newline",
			src:       `lanes = ["a"]`,
			boardsDir: "boards",
			want:      boardsDirKey,
		},
		{
			name:      "boards_dir is quoted",
			src:       "tasks_dir = \"tasks\"\nlanes = []\n",
			boardsDir: `../shared "boards"`,
			want: "tasks_dir = \"tasks\"\n\n" +
				"# Directory of boards: one subdirectory per board, holding its Lane files\n" +
				"boards_dir = \"../shared \\\"boards\\\"\"\n",
		},
		{
			name: "an existing boards_dir is kept and none is added",
			src: `tasks_dir = "tasks"
boards_dir = "my-boards" # chosen earlier
lanes = ["a"]
`,
			want: `tasks_dir = "tasks"
boards_dir = "my-boards" # chosen earlier
`,
		},
		{
			name:      "CRLF line endings are kept, and used for what is added",
			src:       "tasks_dir = \"tasks\"\r\nlanes = [\r\n  \"a\",\r\n]\r\nusers_dir = \"u\"\r\n",
			boardsDir: "boards",
			want: "tasks_dir = \"tasks\"\r\n\r\n" +
				"# Directory of boards: one subdirectory per board, holding its Lane files\r\n" +
				"boards_dir = \"boards\"\r\n\r\n" +
				"users_dir = \"u\"\r\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := editConfig(tt.src, tt.boardsDir); got != tt.want {
				t.Errorf("editConfig:\n--- got ---\n%q\n--- want ---\n%q", got, tt.want)
			}
			// The checked wrapper must accept every edit it is given here.
			got, err := rewriteConfig(tt.src, tt.boardsDir)
			if err != nil {
				t.Fatalf("rewriteConfig: %v", err)
			}
			if got != tt.want {
				t.Errorf("rewriteConfig:\n--- got ---\n%q\n--- want ---\n%q", got, tt.want)
			}
		})
	}
}

func TestStatementEnd(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		start int
		want  int
	}{
		{"one line", []string{`a = 1`, `b = 2`}, 0, 0},
		{"starts where asked", []string{`a = [`, `]`, `b = 2`}, 2, 2},
		{"multi-line array", []string{`a = [`, `  "x",`, `]`, `b = 2`}, 0, 2},
		{"nested arrays and inline tables", []string{`a = [`, `  [1, 2],`, `  { k = [3] },`, `]`, `b = 2`}, 0, 3},
		{"array closed on its own line", []string{`a = ["x", "y"]`, `b = 2`}, 0, 0},
		{"bracket inside a basic string", []string{`a = "["`, `b = 2`}, 0, 0},
		{"bracket inside a literal string", []string{`a = '['`, `b = 2`}, 0, 0},
		{"bracket after an escaped quote", []string{`a = "\"["`, `b = 2`}, 0, 0},
		{"backslash is not an escape in a literal string", []string{`a = 'c:\'`, `b = [`, `]`}, 0, 0},
		{"bracket inside a comment", []string{`a = 1 # [`, `b = 2`}, 0, 0},
		{"comment inside an open array", []string{`a = [ # ]`, `  1,`, `]`, `b = 2`}, 0, 2},
		{"multi-line basic string", []string{`a = """`, `[x`, `"""`, `b = 2`}, 0, 2},
		{"multi-line basic string with an escaped quote", []string{`a = """`, `\"""`, `"""`, `b = 2`}, 0, 2},
		{"multi-line literal string", []string{`a = '''`, `{ \`, `'''`, `b = 2`}, 0, 2},
		{"multi-line string opened and closed on one line", []string{`a = """x[""" `, `b = 2`}, 0, 0},
		{"never closed runs to the last line", []string{`a = [`, `  1,`, `b = 2`}, 0, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := make([]string, len(tt.lines))
			for i, l := range tt.lines {
				lines[i] = l + "\n"
			}
			if got := statementEnd(lines, tt.start); got != tt.want {
				t.Errorf("statementEnd = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSetBoard(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "no board line: added before lane",
			content: "---\nname: t-1\ndescription: A task\nlane: todo\nstatus: open\n---\n\nBody\n",
			want:    "---\nname: t-1\ndescription: A task\nboard: web\nlane: todo\nstatus: open\n---\n\nBody\n",
		},
		{
			name:    "no board and no lane: added at the end of the frontmatter",
			content: "---\nname: t-1\n---\nBody\n",
			want:    "---\nname: t-1\nboard: web\n---\nBody\n",
		},
		{
			name:    "existing board line replaced where it is",
			content: "---\nboard: old\nname: t-1\nlane: todo\n---\n",
			want:    "---\nboard: web\nname: t-1\nlane: todo\n---\n",
		},
		{
			name:    "existing board after lane replaced where it is",
			content: "---\nname: t-1\nlane: todo\nboard: old\n---\n",
			want:    "---\nname: t-1\nlane: todo\nboard: web\n---\n",
		},
		{
			name:    "existing board value continued on indented lines",
			content: "---\nname: t-1\nboard: >-\n  old\n  name\nlane: todo\n---\n",
			want:    "---\nname: t-1\nboard: web\nlane: todo\n---\n",
		},
		{
			name:    "unknown keys, their order and the body are left as written",
			content: "---\nzeta: 1\nname: t-1\n# a comment\ncustom:\n  - a\nlane: todo\n---\n\nboard: not-frontmatter\nlane: nor-this\n---\nmore\n",
			want:    "---\nzeta: 1\nname: t-1\n# a comment\ncustom:\n  - a\nboard: web\nlane: todo\n---\n\nboard: not-frontmatter\nlane: nor-this\n---\nmore\n",
		},
		{
			name:    "keys that merely start with board or lane are not the key",
			content: "---\nname: t-1\nlanes-seen: 3\nboarding: yes\nlane: todo\n---\n",
			want:    "---\nname: t-1\nlanes-seen: 3\nboarding: yes\nboard: web\nlane: todo\n---\n",
		},
		{
			name:    "CRLF line endings",
			content: "---\r\nname: t-1\r\nlane: todo\r\n---\r\nBody\r\n",
			want:    "---\r\nname: t-1\r\nboard: web\r\nlane: todo\r\n---\r\nBody\r\n",
		},
		{
			name:    "CRLF line endings with an existing board",
			content: "---\r\nname: t-1\r\nboard: old\r\nlane: todo\r\n---\r\nBody\r\n",
			want:    "---\r\nname: t-1\r\nboard: web\r\nlane: todo\r\n---\r\nBody\r\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := setBoard(tt.content, "web")
			if err != nil {
				t.Fatalf("setBoard: %v", err)
			}
			if got != tt.want {
				t.Errorf("setBoard:\n--- got ---\n%q\n--- want ---\n%q", got, tt.want)
			}
		})
	}
}

func TestSetBoard_NameThatNeedsQuotingReadsBackAsWritten(t *testing.T) {
	for _, board := range []string{"a: b", "yes", "#1", "123"} {
		got, err := setBoard("---\nname: t-1\nlane: todo\n---\nBody\n", board)
		if err != nil {
			t.Fatalf("setBoard(%q): %v", board, err)
		}
		parsed, err := task.Parse(got, "")
		if err != nil {
			t.Fatalf("setBoard(%q) wrote a task that does not parse: %v\n%s", board, err, got)
		}
		if parsed.Board != board || parsed.Name != "t-1" || parsed.Lane != "todo" || strings.TrimSpace(parsed.BodyMD) != "Body" {
			t.Errorf("setBoard(%q) read back as board=%q name=%q lane=%q body=%q", board, parsed.Board, parsed.Name, parsed.Lane, parsed.BodyMD)
		}
	}
}

func TestSetBoard_RejectsContentWithoutFrontmatter(t *testing.T) {
	for name, content := range map[string]string{
		"no frontmatter": "Just a note\n",
		"empty":          "",
		"never closed":   "---\nname: t-1\nlane: todo\n",
	} {
		if got, err := setBoard(content, "web"); err == nil {
			t.Errorf("%s: want an error, got %q", name, got)
		}
	}
}
