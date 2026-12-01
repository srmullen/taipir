package boards

import (
	"os"
	"path/filepath"
	"testing"
)

// mustWrite writes content to the file at boardsDir/<rel>, creating parent
// directories as needed.
func mustWrite(t *testing.T, boardsDir, rel, content string) {
	t.Helper()
	p := filepath.Join(boardsDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func mustMkdir(t *testing.T, boardsDir, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(boardsDir, filepath.FromSlash(rel)), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
}

func boardNames(bs []Board) []string {
	names := make([]string, 0, len(bs))
	for _, b := range bs {
		names = append(names, b.Name)
	}
	return names
}

func laneNames(ls []Lane) []string {
	names := make([]string, 0, len(ls))
	for _, l := range ls {
		names = append(names, l.Name)
	}
	return names
}

func assertNames(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("names = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("names = %v, want %v", got, want)
		}
	}
}

func TestList_EverySubdirectoryIsABoard(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, dir, "web")
	mustMkdir(t, dir, "api")
	mustWrite(t, dir, "notes.md", "not a board")

	got, err := List(dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertNames(t, boardNames(got), []string{"api", "web"})
}

func TestList_NoSubdirectoriesYieldsZeroBoards(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "notes.md", "not a board")

	got, err := List(dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("boards = %v, want none", boardNames(got))
	}
}

func TestList_MissingDirectoryYieldsZeroBoards(t *testing.T) {
	got, err := List(filepath.Join(t.TempDir(), "absent"))
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("boards = %v, want none", boardNames(got))
	}
}

func mustGet(t *testing.T, dir, name string) Board {
	t.Helper()
	b, ok, err := Get(dir, name)
	if err != nil {
		t.Fatalf("Get(%q): %v", name, err)
	}
	if !ok {
		t.Fatalf("Get(%q): ok = false, want true", name)
	}
	return b
}

func TestGet_LaneDefinedByFlatFileOrDirectoryFile(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "flat")
	mustWrite(t, dir, "web/review/lane.md", "directory")
	mustWrite(t, dir, "web/review/check.sh", "#!/bin/sh")

	b := mustGet(t, dir, "web")
	if b.Name != "web" {
		t.Errorf("Name = %q, want %q", b.Name, "web")
	}
	assertNames(t, laneNames(b.Lanes), []string{"review", "todo"})
	if b.Lanes[0].Workflow != "directory" {
		t.Errorf("review Workflow = %q, want %q", b.Lanes[0].Workflow, "directory")
	}
	if b.Lanes[1].Workflow != "flat" {
		t.Errorf("todo Workflow = %q, want %q", b.Lanes[1].Workflow, "flat")
	}
}

func TestGet_DirectoryFormWinsOverFlatForm(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/review.md", "flat")
	mustWrite(t, dir, "web/review/lane.md", "directory")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"review"})
	if b.Lanes[0].Workflow != "directory" {
		t.Errorf("Workflow = %q, want %q", b.Lanes[0].Workflow, "directory")
	}
}

func TestGet_SubdirectoryWithoutLaneFileIsNotALane(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "")
	mustWrite(t, dir, "web/scripts/deploy.sh", "#!/bin/sh")
	mustWrite(t, dir, "web/scripts/notes.md", "not a lane file")
	mustWrite(t, dir, "web/README.txt", "not markdown")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"todo"})
}

// A subdirectory without lane.md does not hide a flat Lane file of the
// same name: the directory form only wins when it exists.
func TestGet_FlatLaneSurvivesSameNamedDirectoryWithoutLaneFile(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/review.md", "flat")
	mustWrite(t, dir, "web/review/check.sh", "#!/bin/sh")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"review"})
	if b.Lanes[0].Workflow != "flat" {
		t.Errorf("Workflow = %q, want %q", b.Lanes[0].Workflow, "flat")
	}
}

func TestGet_BoardFileIsNeverALane(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/board.md", "---\nprefix: W\n---\nAbout this board.")
	mustWrite(t, dir, "web/board/lane.md", "reserved name")
	mustWrite(t, dir, "web/todo.md", "")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"todo"})

	if _, ok, err := GetLane(dir, "web", "board"); err != nil || ok {
		t.Errorf("GetLane(board) = ok %v, err %v; want ok false, err nil", ok, err)
	}
}

func TestGet_MissingBoardIsDistinctFromEmptyBoard(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, dir, "empty")
	mustWrite(t, dir, "afile", "a file is not a board")

	b, ok, err := Get(dir, "empty")
	if err != nil || !ok {
		t.Fatalf("Get(empty) = ok %v, err %v; want ok true, err nil", ok, err)
	}
	if len(b.Lanes) != 0 {
		t.Errorf("Lanes = %v, want none", laneNames(b.Lanes))
	}

	for _, name := range []string{"absent", "afile", "", ".", "..", "../" + filepath.Base(dir)} {
		if _, ok, err := Get(dir, name); err != nil || ok {
			t.Errorf("Get(%q) = ok %v, err %v; want ok false, err nil", name, ok, err)
		}
	}
}

func TestGetLane_MissingLaneIsDistinctFromEmptyLane(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "")
	mustWrite(t, dir, "web/scripts/deploy.sh", "#!/bin/sh")
	mustWrite(t, dir, "api/review.md", "api review")

	l, ok, err := GetLane(dir, "web", "todo")
	if err != nil || !ok {
		t.Fatalf("GetLane(todo) = ok %v, err %v; want ok true, err nil", ok, err)
	}
	if l.Name != "todo" || l.Workflow != "" || l.Order != nil || l.Completed {
		t.Errorf("lane = %+v, want empty lane named todo", l)
	}

	for _, tc := range [][2]string{
		{"web", "absent"},
		{"web", "scripts"},
		{"web", "review"}, // another board's lane
		{"web", ""},
		{"web", "../api/review"},
		{"absent", "todo"},
	} {
		if _, ok, err := GetLane(dir, tc[0], tc[1]); err != nil || ok {
			t.Errorf("GetLane(%q, %q) = ok %v, err %v; want ok false, err nil", tc[0], tc[1], ok, err)
		}
	}
}

func mustGetLane(t *testing.T, dir, board, lane string) Lane {
	t.Helper()
	l, ok, err := GetLane(dir, board, lane)
	if err != nil {
		t.Fatalf("GetLane(%q, %q): %v", board, lane, err)
	}
	if !ok {
		t.Fatalf("GetLane(%q, %q): ok = false, want true", board, lane)
	}
	return l
}

func TestGetLane_ReadsOrderAndCompletedAndReturnsBodyOnly(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/done.md", "---\norder: 3\ncompleted: true\ncolour: green\n---\n\n# Done\n\nShipped work.\n")

	l := mustGetLane(t, dir, "web", "done")
	if l.Order == nil || *l.Order != 3 {
		t.Errorf("Order = %v, want 3", l.Order)
	}
	if !l.Completed {
		t.Error("Completed = false, want true")
	}
	if want := "# Done\n\nShipped work.\n"; l.Workflow != want {
		t.Errorf("Workflow = %q, want %q", l.Workflow, want)
	}
}

func TestGetLane_FrontmatterDefaults(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/zero.md", "---\norder: 0\n---\nbody")
	mustWrite(t, dir, "web/bare.md", "---\n---\nbody")

	zero := mustGetLane(t, dir, "web", "zero")
	if zero.Order == nil || *zero.Order != 0 {
		t.Errorf("zero Order = %v, want 0 (set, not absent)", zero.Order)
	}
	if zero.Completed {
		t.Error("zero Completed = true, want false")
	}

	bare := mustGetLane(t, dir, "web", "bare")
	if bare.Order != nil || bare.Completed || bare.Workflow != "body" {
		t.Errorf("bare = %+v, want no order, not completed, workflow %q", bare, "body")
	}
}

func TestGetLane_NoFrontmatterWholeContentIsWorkflow(t *testing.T) {
	dir := t.TempDir()
	content := "# Review\n\nCheck the diff.\n\n---\n\nThen merge.\n"
	mustWrite(t, dir, "web/review/lane.md", content)

	l := mustGetLane(t, dir, "web", "review")
	if l.Workflow != content {
		t.Errorf("Workflow = %q, want %q", l.Workflow, content)
	}
	if l.Order != nil || l.Completed {
		t.Errorf("lane = %+v, want no order and not completed", l)
	}
}

func TestGetLane_FrontmatterOnlyHasEmptyWorkflow(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/done.md", "---\ncompleted: true\n---\n")

	l := mustGetLane(t, dir, "web", "done")
	if !l.Completed || l.Workflow != "" {
		t.Errorf("lane = %+v, want completed with empty workflow", l)
	}
}

func TestGetLane_CRLFFrontmatter(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/done.md", "---\r\norder: 2\r\ncompleted: true\r\n---\r\nBody\r\n")

	l := mustGetLane(t, dir, "web", "done")
	if l.Order == nil || *l.Order != 2 || !l.Completed {
		t.Errorf("lane = %+v, want order 2 and completed", l)
	}
	if l.Workflow != "Body\r\n" {
		t.Errorf("Workflow = %q, want %q", l.Workflow, "Body\r\n")
	}
}

func TestGetLane_InvalidFrontmatterIsAnError(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/bad.md", "---\norder: soon\n---\nbody")

	if _, _, err := GetLane(dir, "web", "bad"); err == nil {
		t.Fatal("GetLane: err = nil, want an error for a non-integer order")
	}
	if _, _, err := Get(dir, "web"); err == nil {
		t.Fatal("Get: err = nil, want an error for a non-integer order")
	}
}

func TestGet_LanesOrderedByOrderThenNameThenUnorderedByName(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/zebra.md", "no order")
	mustWrite(t, dir, "web/apple.md", "")
	mustWrite(t, dir, "web/done.md", "---\norder: 30\ncompleted: true\n---\n")
	mustWrite(t, dir, "web/todo/lane.md", "---\norder: 10\n---\n")
	mustWrite(t, dir, "web/review.md", "---\norder: 20\n---\n")
	mustWrite(t, dir, "web/doing.md", "---\norder: 20\n---\n")
	mustWrite(t, dir, "web/first.md", "---\norder: -1\n---\n")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"first", "todo", "doing", "review", "done", "apple", "zebra"})
}

func TestGet_BoardFilePrefixAndDescription(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/board.md", "---\nprefix: WEB\ndescription: The web UI.\nowner: sean\n---\n\nFree text.\n")

	b := mustGet(t, dir, "web")
	if b.Prefix != "WEB" {
		t.Errorf("Prefix = %q, want %q", b.Prefix, "WEB")
	}
	if b.Description != "The web UI." {
		t.Errorf("Description = %q, want %q", b.Description, "The web UI.")
	}
}

func TestGet_PrefixDefaultsToDirectoryName(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, dir, "none")
	mustWrite(t, dir, "prose/board.md", "Just a description in prose, no frontmatter.")
	mustWrite(t, dir, "descr/board.md", "---\ndescription: Only this.\n---\n")
	mustWrite(t, dir, "empty/board.md", "")

	for _, name := range []string{"none", "prose", "descr", "empty"} {
		if b := mustGet(t, dir, name); b.Prefix != name {
			t.Errorf("%s: Prefix = %q, want %q", name, b.Prefix, name)
		}
	}
	if b := mustGet(t, dir, "descr"); b.Description != "Only this." {
		t.Errorf("Description = %q, want %q", b.Description, "Only this.")
	}
	if b := mustGet(t, dir, "prose"); b.Description != "" {
		t.Errorf("Description = %q, want empty", b.Description)
	}
}

func TestReadsDiskOnEveryCall(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/todo.md", "before")
	mustGet(t, dir, "web")

	mustWrite(t, dir, "web/todo.md", "---\ncompleted: true\n---\nafter")
	mustWrite(t, dir, "web/review.md", "")
	mustMkdir(t, dir, "api")

	b := mustGet(t, dir, "web")
	assertNames(t, laneNames(b.Lanes), []string{"review", "todo"})
	if l := b.Lanes[1]; !l.Completed || l.Workflow != "after" {
		t.Errorf("todo = %+v, want completed with workflow %q", l, "after")
	}
	got, err := List(dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertNames(t, boardNames(got), []string{"api", "web"})
}

func TestList_ReturnsEachBoardWithItsOwnLanes(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir, "web/review.md", "web review")
	mustWrite(t, dir, "api/review.md", "api review")
	mustWrite(t, dir, "api/todo.md", "")

	got, err := List(dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	assertNames(t, boardNames(got), []string{"api", "web"})
	assertNames(t, laneNames(got[0].Lanes), []string{"review", "todo"})
	assertNames(t, laneNames(got[1].Lanes), []string{"review"})
	if got[0].Lanes[0].Workflow != "api review" || got[1].Lanes[0].Workflow != "web review" {
		t.Errorf("workflows = %q, %q", got[0].Lanes[0].Workflow, got[1].Lanes[0].Workflow)
	}
}
