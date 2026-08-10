// Package user implements the User entity: parsing, formatting, and
// directory-per-user layout, mirroring pkg/task's shape for Task.
package user

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Kind values for User.Kind.
const (
	KindHuman = "human"
	KindAgent = "agent"
)

// FileName is the fixed filename of a user's record inside its directory
// (<users_dir>/<name>/user.md) — see docs/adr/0018-user-schema-and-layout.md
// for why it's a fixed name rather than <name>.md.
const FileName = "user.md"

// User represents a parsed user.md file.
type User struct {
	// Required
	Name string `yaml:"name"`
	Kind string `yaml:"kind"`

	// Recommended
	Description string `yaml:"description"`
	CreatedAt   string `yaml:"created-at"`
	CreatedBy   string `yaml:"created-by"`

	// Not from frontmatter
	FilePath string `yaml:"-"` // path to <users_dir>/<name>/user.md
	BodyMD   string `yaml:"-"`
	Dir      string `yaml:"-"` // path to <users_dir>/<name>/, the user's bundle boundary
}

// Validate checks required fields and returns a list of errors.
func (u *User) Validate() []error {
	var errs []error
	if strings.TrimSpace(u.Name) == "" {
		errs = append(errs, fmt.Errorf(`"name" is required`))
	}
	if strings.TrimSpace(u.Kind) == "" {
		errs = append(errs, fmt.Errorf(`"kind" is required`))
	} else if u.Kind != KindHuman && u.Kind != KindAgent {
		errs = append(errs, fmt.Errorf(`"kind" must be %q or %q, got %q`, KindHuman, KindAgent, u.Kind))
	}
	return errs
}

// ParseFile reads a single user.md file and returns a User. Dir is derived
// as the parent directory of path.
func ParseFile(path string) (*User, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return Parse(string(data), path)
}

// Parse parses a markdown string with YAML frontmatter into a User.
func Parse(content string, filePath string) (*User, error) {
	frontmatter, body, err := splitFrontmatter(content)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filePath, err)
	}

	var u User
	if err := yaml.Unmarshal([]byte(frontmatter), &u); err != nil {
		return nil, fmt.Errorf("parsing YAML in %s: %w", filePath, err)
	}

	u.FilePath = filePath
	u.BodyMD = body
	u.Dir = filepath.Dir(filePath)

	return &u, nil
}

// ParseDir reads every <dir>/<name>/user.md under dir (one level of
// subdirectories, the directory-per-user layout). Returns nil, nil if dir
// does not exist yet — unlike task.ParseDir's tasks_dir, users_dir is new
// and most projects won't have created it, so a missing directory means
// zero users rather than an error.
func ParseDir(dir string) ([]*User, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	var users []*User
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		userPath := filepath.Join(dir, entry.Name(), FileName)
		if _, err := os.Stat(userPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("reading %s: %w", userPath, err)
		}
		u, err := ParseFile(userPath)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

// Format serializes a User to a taipir markdown string with YAML
// frontmatter. The output round-trips through Parse without data loss.
func Format(u User) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	writeFMField(&sb, "name", u.Name)
	writeFMField(&sb, "kind", u.Kind)
	writeFMField(&sb, "description", u.Description)
	writeFMField(&sb, "created-at", u.CreatedAt)
	writeFMField(&sb, "created-by", u.CreatedBy)
	sb.WriteString("---\n")

	if strings.TrimSpace(u.BodyMD) != "" {
		body := u.BodyMD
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
