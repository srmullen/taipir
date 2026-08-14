package cmd

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// executionSkillContent is the canonical, project-agnostic Execution skill
// taipir ships: an instruction for an agent to fetch and follow a task's
// current lane workflow before acting on it. 'taipir init' scaffolds it to
// .taipir/skill/SKILL.md; 'taipir skill install' projects that same content
// into an agent runtime's own skill directory. See
// docs/adr/0026-lane-workflow-docs.md.
//
//go:embed execution_skill.md
var executionSkillContent string

// executionSkillName names the subdirectory 'taipir skill install' creates
// under --target, matching the shape a Claude Code-style skill directory
// expects (<target>/<name>/SKILL.md).
const executionSkillName = "taipir-execution"

// canonicalSkillPath is where 'taipir init' scaffolds the Execution skill
// within a project, and where 'taipir skill install' reads it back from.
func canonicalSkillPath(root string) string {
	return filepath.Join(root, ".taipir", "skill", "SKILL.md")
}

// newSkillCmd groups skill-scoped operations, mirroring newLaneCmd's and
// newUserCmd's noun-then-verb grouping.
func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Skill-scoped operations",
	}
	cmd.AddCommand(newSkillInstallCmd())
	return cmd
}

// newSkillInstallCmd projects the canonical Execution skill scaffolded by
// 'taipir init' at .taipir/skill/SKILL.md into an agent runtime's own skill
// directory. It copies rather than symlinks, for portability across
// filesystems that don't support symlinks reliably, and can be run multiple
// times with different --target values to wire up more than one runtime.
func newSkillInstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install the canonical Execution skill into an agent runtime's skill directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			target, _ := cmd.Flags().GetString("target")
			if target == "" {
				return fmt.Errorf(`"target" is required`)
			}

			_, reloader, err := loadConfigResolved(cmd)
			if err != nil {
				return err
			}

			srcPath := canonicalSkillPath(reloader.resolved.Dir)
			content, err := os.ReadFile(srcPath)
			if err != nil {
				if os.IsNotExist(err) {
					return fmt.Errorf("no canonical Execution skill found at %s; run 'taipir init' first", srcPath)
				}
				return fmt.Errorf("reading canonical skill: %w", err)
			}

			destDir := filepath.Join(target, executionSkillName)
			if err := os.MkdirAll(destDir, 0755); err != nil {
				return fmt.Errorf("creating %s: %w", destDir, err)
			}
			destPath := filepath.Join(destDir, "SKILL.md")
			if err := os.WriteFile(destPath, content, 0644); err != nil {
				return fmt.Errorf("writing %s: %w", destPath, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Installed Execution skill to %s\n", destPath)
			return nil
		},
	}

	cmd.Flags().String("target", "", "directory to install the skill into (required)")
	return cmd
}
