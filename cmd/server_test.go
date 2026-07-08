package cmd

import (
	"os"
	"path/filepath"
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
	if err := os.WriteFile(filepath.Join(dir, ".taipir.toml"), []byte("tasks_dir = [not valid toml"), 0644); err != nil {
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
		t.Fatal("expected error for malformed .taipir.toml, got nil")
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
