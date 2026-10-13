package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestInitCmd_ExecutionSkillFetchesLaneWorkflowByBoard: the Execution skill
// an agent is handed tells it to fetch its task's Lane workflow with the
// task's board, which 'taipir lane workflow' and the workflow endpoint
// require. See docs/adr/0028-filesystem-defined-boards-and-lanes.md.
func TestInitCmd_ExecutionSkillFetchesLaneWorkflowByBoard(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".taipir", "skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading the scaffolded Execution skill: %v", err)
	}
	skill := string(raw)

	for _, want := range []string{
		"taipir lane workflow <lane> --board <board>",
		"GET /api/lanes/{lane}/workflow?board=<board>",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("expected the Execution skill to contain %q", want)
		}
	}
	for _, stale := range []string{"default board", "named board"} {
		if strings.Contains(skill, stale) {
			t.Errorf("the Execution skill still mentions %q", stale)
		}
	}
}

// TestExamplesProject_LoadsInBoardsDirLayout drives the repo's examples/
// project the way its reader would: build its index, list a board's tasks,
// and fetch a Lane workflow.
func TestExamplesProject_LoadsInBoardsDirLayout(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	examples := filepath.Join(filepath.Dir(thisFile), "..", "examples")
	db := filepath.Join(t.TempDir(), "index.db")
	project := []string{"--root", examples, "--db-path", db}

	if _, stderr, err := executeCommand(append([]string{"build"}, project...)); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand(append([]string{"list", "--board", "main"}, project...))
	if err != nil {
		t.Fatalf("list failed: %v\nstderr: %s", err, stderr)
	}
	for _, name := range []string{"task1", "task2", "task3"} {
		if !strings.Contains(stdout, name) {
			t.Errorf("expected %s on board main:\n%s", name, stdout)
		}
	}

	stdout, stderr, err = executeCommand(append([]string{"list", "--unassigned"}, project...))
	if err != nil {
		t.Fatalf("list --unassigned failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "idea") {
		t.Errorf("expected the board-less example task to be unassigned:\n%s", stdout)
	}
	if strings.Contains(stdout, "task1") {
		t.Errorf("expected task1, which is on a lane of board main, not to be unassigned:\n%s", stdout)
	}

	// One lane in each Lane file form.
	for _, lane := range []string{"todo", "review"} {
		workflow, stderr, err := executeCommand(append([]string{"lane", "workflow", lane, "--board", "main"}, project...))
		if err != nil {
			t.Fatalf("lane workflow %s failed: %v\nstderr: %s", lane, err, stderr)
		}
		if strings.TrimSpace(workflow) == "" {
			t.Errorf("expected the example %s lane to have a Lane workflow", lane)
		}
	}
}
