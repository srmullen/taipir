package task

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Task represents a parsed task markdown file.
type Task struct {
	// Required
	Name string `yaml:"name"`
	Lane string `yaml:"lane"`

	// Recommended
	Description string `yaml:"description"`
	Status      string `yaml:"status"`
	Tags        string `yaml:"tags"`
	CreatedAt   string `yaml:"created-at"`
	CreatedBy   string `yaml:"created-by"`
	AssignedTo  string `yaml:"assigned-to"`
	Priority    string `yaml:"priority"`

	// Linking
	Parent    string `yaml:"parent"`
	DependsOn string `yaml:"depends-on"`
	Related   string `yaml:"related"`

	// Optional
	DueDate   string `yaml:"due-date"`
	UpdatedAt string `yaml:"updated-at"`
	Estimate  string `yaml:"estimate"`
	Executor  string `yaml:"executor"`

	// Not from frontmatter
	FilePath string `yaml:"-"`
	BodyMD   string `yaml:"-"`

	// Board is derived from which configured board directory (if any) the
	// task file lives in. Empty string means the default board. It is never
	// read from or written to frontmatter (see ADR-0001).
	Board string `yaml:"-"`
}

// TagList returns the tags as a slice, splitting on commas and trimming whitespace.
func (t *Task) TagList() []string {
	return splitCSV(t.Tags)
}

// DependsOnList returns the depends-on names as a slice.
func (t *Task) DependsOnList() []string {
	return splitCSV(t.DependsOn)
}

// RelatedList returns the related task names as a slice.
func (t *Task) RelatedList() []string {
	return splitCSV(t.Related)
}

// ContainsValue reports whether target appears in the comma-separated string csv.
// Matching is case-insensitive and leading/trailing whitespace is ignored.
// Returns false if target is empty.
func ContainsValue(csv, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	for _, v := range splitCSV(csv) {
		if strings.EqualFold(v, target) {
			return true
		}
	}
	return false
}

// splitCSV splits a comma-separated string into trimmed, non-empty parts.
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// Validate checks required fields and returns a list of errors.
func (t *Task) Validate() []error {
	var errs []error
	if strings.TrimSpace(t.Name) == "" {
		errs = append(errs, fmt.Errorf(`"name" is required`))
	}
	if strings.TrimSpace(t.Lane) == "" {
		errs = append(errs, fmt.Errorf(`"lane" is required`))
	}
	return errs
}

// ValidateWithLanes checks required fields and warns if the lane is not in the allowed set.
// Returns errors (hard failures) and warnings separately.
func (t *Task) ValidateWithLanes(lanes []string) (errs []error, warnings []string) {
	errs = t.Validate()

	if len(lanes) > 0 && strings.TrimSpace(t.Lane) != "" {
		found := false
		for _, l := range lanes {
			if l == t.Lane {
				found = true
				break
			}
		}
		if !found {
			warnings = append(warnings, fmt.Sprintf(
				"%s: lane %q is not in configured lanes %v", t.Name, t.Lane, lanes))
		}
	}

	if strings.TrimSpace(t.Name) != "" {
		if t.Name != strings.ToLower(t.Name) || strings.Contains(t.Name, " ") {
			warnings = append(warnings, fmt.Sprintf(
				"%s: name %q should be lowercase-kebab-case", t.Name, t.Name))
		}
	}

	return errs, warnings
}

// ParseFile reads a single .md file and returns a Task.
func ParseFile(path string) (*Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return Parse(string(data), path)
}

// Parse parses a markdown string with YAML frontmatter into a Task.
func Parse(content string, filePath string) (*Task, error) {
	frontmatter, body, err := splitFrontmatter(content)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filePath, err)
	}

	var t Task
	if err := yaml.Unmarshal([]byte(frontmatter), &t); err != nil {
		return nil, fmt.Errorf("parsing YAML in %s: %w", filePath, err)
	}

	t.FilePath = filePath
	t.BodyMD = body

	return &t, nil
}

// ParseDir reads all .md files in dir (non-recursive, the default board),
// plus all .md files (non-recursive) in each configured board directory in
// boards (board name -> resolved directory), tagging every returned Task
// with its Board. Pass nil for boards when no named boards are configured.
func ParseDir(dir string, boards map[string]string) ([]*Task, error) {
	tasks, err := parseFlatDir(dir, "")
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(boards))
	for name := range boards {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		boardTasks, err := parseFlatDir(boards[name], name)
		if err != nil {
			// A configured board's directory may not exist yet (e.g. before
			// its first task is created); treat that as zero tasks rather
			// than a hard error, unlike the default board's dir.
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		tasks = append(tasks, boardTasks...)
	}

	return tasks, nil
}

// parseFlatDir reads all .md files directly inside dir (non-recursive) and
// tags each resulting Task with board.
func parseFlatDir(dir string, board string) ([]*Task, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	var tasks []*Task
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := dir + "/" + entry.Name()
		t, err := ParseFile(path)
		if err != nil {
			return nil, err
		}
		t.Board = board
		tasks = append(tasks, t)
	}

	return tasks, nil
}

// SuggestName scans the .md files directly inside dir for names matching
// "<prefix>-<n>" and returns "<prefix>-<max+1>". Returns "<prefix>-1" if dir
// does not exist yet or no existing task matches the pattern. This is a
// suggestion only; the result is never validated against on save.
func SuggestName(dir, prefix string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return prefix + "-1", nil
		}
		return "", fmt.Errorf("reading directory %s: %w", dir, err)
	}

	pattern := regexp.MustCompile("^" + regexp.QuoteMeta(prefix) + `-(\d+)$`)
	max := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		t, err := ParseFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		m := pattern.FindStringSubmatch(t.Name)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err == nil && n > max {
			max = n
		}
	}

	return fmt.Sprintf("%s-%d", prefix, max+1), nil
}

// Format serializes a Task to a taipir markdown string with YAML frontmatter.
// The output round-trips through Parse without data loss.
func Format(t Task) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	writeFMField(&sb, "name", t.Name)
	writeFMField(&sb, "description", t.Description)
	writeFMField(&sb, "lane", t.Lane)
	writeFMField(&sb, "status", t.Status)
	writeFMField(&sb, "tags", t.Tags)
	writeFMField(&sb, "created-at", t.CreatedAt)
	writeFMField(&sb, "created-by", t.CreatedBy)
	writeFMField(&sb, "assigned-to", t.AssignedTo)
	writeFMField(&sb, "priority", t.Priority)
	writeFMField(&sb, "estimate", t.Estimate)
	writeFMField(&sb, "executor", t.Executor)
	writeFMField(&sb, "due-date", t.DueDate)
	writeFMField(&sb, "updated-at", t.UpdatedAt)
	writeFMField(&sb, "parent", t.Parent)
	writeFMField(&sb, "depends-on", t.DependsOn)
	writeFMField(&sb, "related", t.Related)
	sb.WriteString("---\n")

	if strings.TrimSpace(t.BodyMD) != "" {
		body := t.BodyMD
		if !strings.HasPrefix(body, "\n") {
			sb.WriteString("\n")
		}
		sb.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// writeFMField writes a single frontmatter key-value line, skipping empty values.
// Values are yaml-marshaled to handle special characters correctly.
func writeFMField(sb *strings.Builder, key, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	b, _ := yaml.Marshal(value)
	fmt.Fprintf(sb, "%s: %s", key, string(b)) // yaml.Marshal includes trailing newline
}

// splitFrontmatter splits content delimited by --- into frontmatter and body.
func splitFrontmatter(content string) (frontmatter string, body string, err error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	// Find opening ---
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "---" {
			break
		}
		if line != "" {
			return "", "", fmt.Errorf("expected opening '---', got %q", line)
		}
	}

	// Collect frontmatter until closing ---
	var fmLines []string
	found := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			found = true
			break
		}
		fmLines = append(fmLines, line)
	}

	if !found {
		return "", "", fmt.Errorf("no closing '---' found for frontmatter")
	}

	// Rest is body
	var bodyLines []string
	for scanner.Scan() {
		bodyLines = append(bodyLines, scanner.Text())
	}

	return strings.Join(fmLines, "\n"), strings.Join(bodyLines, "\n"), nil
}
