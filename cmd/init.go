package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"srmullen/taipir/pkg/boards"
	"srmullen/taipir/pkg/config"

	"github.com/spf13/cobra"
)

const initConfigTemplate = `# Taipir configuration

# Project title, shown in the web UI's browser tab (optional)
# title = "My Project"

# Directory containing task markdown files (relative to project root)
tasks_dir = %q

# Directory containing boards: each subdirectory is a board, and each
# <lane>.md (or <lane>/lane.md) inside one is a lane (relative to project root)
boards_dir = %q

# Directory containing user markdown files (relative to project root)
users_dir = %q

# Path to the SQLite index database (relative to project root)
db_path = %q
`

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Scaffold a new taipir project",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := initRoot(cmd)
			if err != nil {
				return err
			}

			// --base-dir only moves the defaults; it is expanded here into
			// the three existing keys and recorded nowhere else.
			baseDir, _ := cmd.Flags().GetString("base-dir")
			tasksDir, _ := cmd.Flags().GetString("tasks-dir")
			if tasksDir == "" {
				tasksDir = filepath.Join(baseDir, config.DefaultTasksDir)
			}
			boardsDir, _ := cmd.Flags().GetString("boards-dir")
			if boardsDir == "" {
				boardsDir = filepath.Join(baseDir, config.DefaultBoardsDir)
			}
			usersDir, _ := cmd.Flags().GetString("users-dir")
			if usersDir == "" {
				usersDir = filepath.Join(baseDir, config.DefaultUsersDir)
			}
			dbPath, _ := cmd.Flags().GetString("db-path")
			if dbPath == "" {
				dbPath = config.DefaultDBPath
			}
			force, _ := cmd.Flags().GetBool("force")
			board, _ := cmd.Flags().GetString("board")
			if !boards.ValidName(board) {
				return fmt.Errorf("invalid --board %q: a board name is a single directory name", board)
			}

			configPath := filepath.Join(root, "taipir.toml")
			if _, err := os.Stat(configPath); err == nil && !force {
				fmt.Fprintln(cmd.OutOrStdout(), "project already initialized (taipir.toml exists); pass --force to overwrite")
				return nil
			}

			if err := os.MkdirAll(root, 0755); err != nil {
				return fmt.Errorf("creating project root: %w", err)
			}
			content := fmt.Sprintf(initConfigTemplate, filepath.ToSlash(tasksDir), filepath.ToSlash(boardsDir), filepath.ToSlash(usersDir), filepath.ToSlash(dbPath))
			if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
				return fmt.Errorf("writing %s: %w", configPath, err)
			}

			cfg := &config.Config{
				TasksDir:  tasksDir,
				BoardsDir: boardsDir,
				UsersDir:  usersDir,
				DBPath:    dbPath,
			}
			cfg.Resolve(root)

			if err := os.MkdirAll(cfg.TasksDir, 0755); err != nil {
				return fmt.Errorf("creating tasks directory: %w", err)
			}
			if err := os.MkdirAll(cfg.BoardsDir, 0755); err != nil {
				return fmt.Errorf("creating boards directory: %w", err)
			}
			if err := os.MkdirAll(cfg.UsersDir, 0755); err != nil {
				return fmt.Errorf("creating users directory: %w", err)
			}

			if err := scaffoldBoard(root, cfg, board); err != nil {
				return err
			}

			skillPath := canonicalSkillPath(root)
			if err := os.MkdirAll(filepath.Dir(skillPath), 0755); err != nil {
				return fmt.Errorf("creating skill directory: %w", err)
			}
			if err := os.WriteFile(skillPath, []byte(executionSkillContent), 0644); err != nil {
				return fmt.Errorf("writing %s: %w", skillPath, err)
			}

			tasks, err := parseAndValidateTasks(cmd, cfg, nil)
			if err != nil {
				return err
			}

			s, err := openStoreForRebuild(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			if err := s.Build(tasks); err != nil {
				return fmt.Errorf("building database: %w", err)
			}

			if cfg.DBPath != ":memory:" {
				if err := ensureGitignoreEntry(root, cfg.DBPath); err != nil {
					return fmt.Errorf("updating .gitignore: %w", err)
				}
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Initialized taipir project in %s\n", root)
			return nil
		},
	}

	cmd.Flags().Bool("force", false, "overwrite an existing taipir.toml")
	cmd.Flags().String("board", initBoardDefault, "name of the board to scaffold, with a starter todo lane and a seed task")
	cmd.Flags().String("base-dir", "", "directory to nest the default tasks, boards and users directories under")
	return cmd
}

// initRoot returns the absolute path of the directory init creates the
// project in: --root if given, else cwd. Unlike findProject, it treats
// --root as the exact project root, so it neither walks up nor follows a
// pointer.
func initRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getting cwd: %w", err)
	}
	if root, _ := cmd.Flags().GetString("root"); root != "" {
		return filepath.Clean(absFrom(cwd, root)), nil
	}
	return cwd, nil
}

// ensureGitignoreEntry makes sure the .gitignore file in root ignores
// dbPath and its SQLite sidecar files (e.g. a rollback journal), appending
// to an existing .gitignore or creating one if it doesn't exist. It's a
// no-op if an equivalent entry, or a broader existing entry that already
// covers it, is present.
//
// This ignores dbPath's own glob rather than its whole parent directory:
// the default db_path's directory (.taipir/) is also where the Execution
// skill's canonical, committed SKILL.md is scaffolded (cmd/skill.go), and
// a directory-wide ignore would silently exclude that file too.
func ensureGitignoreEntry(root, dbPath string) error {
	rel, err := filepath.Rel(root, dbPath)
	if err != nil {
		return err
	}
	entry := filepath.ToSlash(rel) + "*"

	gitignorePath := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(gitignorePath)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		return os.WriteFile(gitignorePath, []byte(entry+"\n"), 0644)
	}

	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == entry || gitignoreLineCovers(trimmed, entry) {
			return nil
		}
	}

	content := string(data)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += entry + "\n"
	return os.WriteFile(gitignorePath, []byte(content), 0644)
}

// gitignoreLineCovers reports whether an existing gitignore line is a
// directory-form pattern (trailing slash) that already blanket-ignores
// entry, e.g. an existing ".taipir/" line covers a new
// ".taipir/index.db*" entry — so ensureGitignoreEntry doesn't add a
// redundant entry on top of a broader rule already in place.
func gitignoreLineCovers(line, entry string) bool {
	dir := strings.TrimSuffix(line, "/")
	if dir == "" || dir == line {
		return false
	}
	return strings.HasPrefix(entry, dir+"/")
}
