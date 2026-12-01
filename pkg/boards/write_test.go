package boards

import (
	"os"
	"path/filepath"
	"testing"
)

func readFile(t *testing.T, boardsDir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(boardsDir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	return string(data)
}

func intPtr(n int) *int { return &n }

func TestValidName(t *testing.T) {
	for _, name := range []string{"web", "in-progress", "my board", "board", ".hidden"} {
		if !ValidName(name) {
			t.Errorf("ValidName(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", `a\b`, "a\x00b"} {
		if ValidName(name) {
			t.Errorf("ValidName(%q) = true, want false", name)
		}
	}
}

func TestValidLaneName_BoardIsReserved(t *testing.T) {
	if ValidLaneName("board") {
		t.Error(`ValidLaneName("board") = true, want false: board.md is the board's own file`)
	}
	if !ValidLaneName("todo") {
		t.Error(`ValidLaneName("todo") = false, want true`)
	}
	if ValidLaneName("a/b") {
		t.Error(`ValidLaneName("a/b") = true, want false`)
	}
}

func TestCreate_MakesAnEmptyBoard(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "boards") // not there yet

	created, err := Create(dir, "web")
	if err != nil || !created {
		t.Fatalf("Create = %v, %v; want true, nil", created, err)
	}
	b, ok, err := Get(dir, "web")
	if err != nil || !ok {
		t.Fatalf("Get = ok %v, err %v; want the new board", ok, err)
	}
	if len(b.Lanes) != 0 {
		t.Errorf("lanes = %v, want none", laneNames(b.Lanes))
	}
}

func TestCreate_LeavesAnExistingBoardAlone(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "mine")

	created, err := Create(dir, "web")
	if err != nil || created {
		t.Fatalf("Create = %v, %v; want false, nil", created, err)
	}
	if got := readFile(t, dir, "web/todo.md"); got != "mine" {
		t.Errorf("existing Lane file changed to %q", got)
	}
}

func TestCreate_RejectsANameThatIsNotOneDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := Create(dir, "../escape"); err == nil {
		t.Fatal("Create with a path as the name: want an error")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape")); !os.IsNotExist(err) {
		t.Error("a directory was created outside boardsDir")
	}
}

func TestWriteLane_RoundTripsThroughGetLane(t *testing.T) {
	dir := t.TempDir()
	want := Lane{Name: "done", Order: intPtr(3), Completed: true, Workflow: "# Done\n\nShipped.\n"}

	if err := WriteLane(dir, "web", want); err != nil {
		t.Fatalf("WriteLane: %v", err)
	}
	got, ok, err := GetLane(dir, "web", "done")
	if err != nil || !ok {
		t.Fatalf("GetLane = ok %v, err %v", ok, err)
	}
	if got.Name != want.Name || got.Order == nil || *got.Order != 3 || !got.Completed || got.Workflow != want.Workflow {
		t.Errorf("lane = %+v, want %+v", got, want)
	}
}

func TestWriteLane_FileFormat(t *testing.T) {
	tests := []struct {
		name string
		lane Lane
		want string
	}{
		{"order and workflow", Lane{Name: "todo", Order: intPtr(1), Workflow: "# todo\n"}, "---\norder: 1\n---\n\n# todo\n"},
		{"completed", Lane{Name: "done", Order: intPtr(2), Completed: true}, "---\norder: 2\ncompleted: true\n---\n"},
		{"order zero is still written", Lane{Name: "first", Order: intPtr(0)}, "---\norder: 0\n---\n"},
		{"nothing set is an empty file", Lane{Name: "bare"}, ""},
		{"workflow only", Lane{Name: "notes", Workflow: "Just prose.\n"}, "Just prose.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := WriteLane(dir, "web", tt.lane); err != nil {
				t.Fatalf("WriteLane: %v", err)
			}
			if got := readFile(t, dir, "web/"+tt.lane.Name+".md"); got != tt.want {
				t.Errorf("Lane file = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriteLane_WorkflowStartingWithAFenceIsNotReadAsFrontmatter(t *testing.T) {
	dir := t.TempDir()
	workflow := "---\norder: 9\n---\nnot settings\n"
	if err := WriteLane(dir, "web", Lane{Name: "odd", Workflow: workflow}); err != nil {
		t.Fatalf("WriteLane: %v", err)
	}
	got, ok, err := GetLane(dir, "web", "odd")
	if err != nil || !ok {
		t.Fatalf("GetLane = ok %v, err %v", ok, err)
	}
	if got.Order != nil || got.Workflow != workflow {
		t.Errorf("lane = order %v, workflow %q; want no order and the workflow as written", got.Order, got.Workflow)
	}
}

func TestWriteLane_RejectsNamesThatCannotBeALane(t *testing.T) {
	for _, name := range []string{"board", "", "..", "a/b"} {
		dir := t.TempDir()
		if err := WriteLane(dir, "web", Lane{Name: name}); err == nil {
			t.Errorf("WriteLane with lane name %q: want an error", name)
		}
	}
	if err := WriteLane(t.TempDir(), "a/b", Lane{Name: "todo"}); err == nil {
		t.Error("WriteLane with board name a/b: want an error")
	}
}

func TestWriteBoardFile_RoundTripsThroughGet(t *testing.T) {
	dir := t.TempDir()
	if err := WriteBoardFile(dir, "web", "W: x", "The web UI"); err != nil {
		t.Fatalf("WriteBoardFile: %v", err)
	}
	b, ok, err := Get(dir, "web")
	if err != nil || !ok {
		t.Fatalf("Get = ok %v, err %v", ok, err)
	}
	if b.Prefix != "W: x" || b.Description != "The web UI" {
		t.Errorf("prefix=%q description=%q, want %q and %q", b.Prefix, b.Description, "W: x", "The web UI")
	}
	if len(b.Lanes) != 0 {
		t.Errorf("board.md was read as a lane: %v", laneNames(b.Lanes))
	}
}

func TestWriteBoardFile_FileFormat(t *testing.T) {
	dir := t.TempDir()
	if err := WriteBoardFile(dir, "web", "ui", ""); err != nil {
		t.Fatalf("WriteBoardFile: %v", err)
	}
	if got, want := readFile(t, dir, "web/board.md"), "---\nprefix: ui\n---\n"; got != want {
		t.Errorf("board.md = %q, want %q", got, want)
	}
}

func TestExistingLanes_EveryLaneOfEveryBoard(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "---\norder: 1\n---\n")
	mustWrite(t, dir, "web/done.md", "---\norder: 2\ncompleted: true\n---\n")
	mustWrite(t, dir, "api/shipped/lane.md", "---\ncompleted: true\n---\n")
	mustMkdir(t, dir, "empty")

	got, err := ExistingLanes(dir)
	if err != nil {
		t.Fatalf("ExistingLanes: %v", err)
	}
	want := []LaneRef{{"api", "shipped"}, {"web", "todo"}, {"web", "done"}}
	if len(got) != len(want) {
		t.Fatalf("ExistingLanes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ExistingLanes = %v, want %v", got, want)
		}
	}
}

func TestCompletedLanes_OnlyLanesMarkedCompleted(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "---\norder: 1\n---\n")
	mustWrite(t, dir, "web/done.md", "---\norder: 2\ncompleted: true\n---\n")
	mustWrite(t, dir, "api/done.md", "")
	mustWrite(t, dir, "api/shipped/lane.md", "---\ncompleted: true\n---\n")

	got, err := CompletedLanes(dir)
	if err != nil {
		t.Fatalf("CompletedLanes: %v", err)
	}
	want := []LaneRef{{"api", "shipped"}, {"web", "done"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("CompletedLanes = %v, want %v", got, want)
	}
}

func TestExistingLanes_MissingBoardsDirHasNone(t *testing.T) {
	got, err := ExistingLanes(filepath.Join(t.TempDir(), "nope"))
	if err != nil || len(got) != 0 {
		t.Fatalf("ExistingLanes = %v, %v; want none, nil", got, err)
	}
}
