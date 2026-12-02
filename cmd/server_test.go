package cmd

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestServerCmd_OpenStoreError(t *testing.T) {
	dir := t.TempDir()

	// Create a file where the db's parent directory needs to be, so
	// os.MkdirAll (inside sqlite.Open) fails and openStore returns an error.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0644); err != nil {
		t.Fatalf("writing blocker file: %v", err)
	}
	dbPath := filepath.Join(blocker, "sub", "index.db")

	_, _, err := executeCommand([]string{
		"server", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when db path cannot be created, got nil")
	}
	if !strings.Contains(err.Error(), "opening database") {
		t.Errorf("expected 'opening database' in error, got: %v", err)
	}
}

func TestServerCmd_ConfigLoadError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = [not valid toml"), 0644); err != nil {
		t.Fatalf("writing malformed config: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer os.Chdir(origWD)

	_, _, err = executeCommand([]string{"server"})
	if err == nil {
		t.Fatal("expected error for malformed taipir.toml, got nil")
	}
	if !strings.Contains(err.Error(), "parsing") {
		t.Errorf("expected 'parsing' in error, got: %v", err)
	}
}

// newServerCmd is called directly (not via executeCommand) so the --port
// flag can be inspected without invoking RunE's blocking ListenAndServe call.
func TestServerCmd_PortFlagDefault(t *testing.T) {
	cmd := newServerCmd()
	if err := cmd.ParseFlags(nil); err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		t.Fatalf("GetInt(port): %v", err)
	}
	if port != 8080 {
		t.Errorf("port = %d, want default 8080", port)
	}
}

func TestServerCmd_PortFlagParsing(t *testing.T) {
	cmd := newServerCmd()
	if err := cmd.ParseFlags([]string{"--port", "9091"}); err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		t.Fatalf("GetInt(port): %v", err)
	}
	if port != 9091 {
		t.Errorf("port = %d, want 9091", port)
	}
}

func TestServerCmd_PortFlagShorthand(t *testing.T) {
	cmd := newServerCmd()
	if err := cmd.ParseFlags([]string{"-p", "9092"}); err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		t.Fatalf("GetInt(port): %v", err)
	}
	if port != 9092 {
		t.Errorf("port = %d, want 9092", port)
	}
}

// holdPort occupies a free TCP port for the rest of the test, so a 'taipir
// server' told to use it fails in ListenAndServe instead of blocking.
func holdPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln.Addr().(*net.TCPAddr).Port
}

// A task file changed since the last 'taipir build' (by a git pull, say) is
// served as it is on disk, not as the stale index has it.
func TestServerCmd_RebuildsIndexOnStartup(t *testing.T) {
	dir := t.TempDir()
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "index.db")
	taskFile := filepath.Join(tasksDir, "moved.md")
	flags := []string{"--tasks-dir", tasksDir, "--db-path", dbPath}

	if err := os.WriteFile(taskFile, []byte("---\nname: moved\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := executeCommand(append([]string{"build"}, flags...)); err != nil {
		t.Fatalf("build: %v", err)
	}
	if err := os.WriteFile(taskFile, []byte("---\nname: moved\nboard: main\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}

	port := holdPort(t)
	_, _, err := executeCommand(append([]string{"server", "--port", strconv.Itoa(port)}, flags...))
	if err == nil {
		t.Fatal("expected server to fail on the held port, got nil")
	}

	out, _, err := executeCommand(append([]string{"list", "--board", "main"}, flags...))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(out, "moved") {
		t.Errorf("task not on board main after server startup; list output:\n%s", out)
	}
}

// The server refuses to start on a project that 'taipir build' would refuse,
// rather than serve an index that no longer matches the files.
func TestServerCmd_StartupBuildValidationError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.md"), []byte("---\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}

	port := holdPort(t)
	_, stderr, err := executeCommand([]string{
		"server", "--port", strconv.Itoa(port), "--tasks-dir", dir, "--db-path", filepath.Join(dir, "index.db"),
	})
	if err == nil {
		t.Fatal("expected error for invalid task, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, `"name" is required`) {
		t.Errorf("expected name-required message in stderr:\n%s", stderr)
	}
}
