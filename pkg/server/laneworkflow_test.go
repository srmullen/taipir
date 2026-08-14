package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// writeLaneWorkflow writes <boardDir>/workflows/<lane>.md, mirroring how a
// project maintainer hand-authors a lane workflow doc.
func writeLaneWorkflow(t *testing.T, boardDir, lane, content string) {
	t.Helper()
	dir := filepath.Join(boardDir, "workflows")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, lane+".md"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestHandleGetLaneWorkflow_ok_defaultBoard(t *testing.T) {
	srv, dir := newTestServer(t)
	writeLaneWorkflow(t, dir, "todo", "# Todo\n\nPick up and start work.")

	w := do(t, srv, http.MethodGet, "/api/lanes/todo/workflow", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var body LaneWorkflowResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Lane != "todo" || body.Content != "# Todo\n\nPick up and start work." {
		t.Errorf("body = %+v, want lane=todo with the seeded content", body)
	}
}

func TestHandleGetLaneWorkflow_ok_namedBoard(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	writeLaneWorkflow(t, boardDir, "triage", "# Triage")

	w := do(t, srv, http.MethodGet, "/api/lanes/triage/workflow?board=proja", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var body LaneWorkflowResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Lane != "triage" || body.Board != "proja" || body.Content != "# Triage" {
		t.Errorf("body = %+v, want lane=triage board=proja with the seeded content", body)
	}
}

func TestHandleGetLaneWorkflow_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/lanes/todo/workflow", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body: %s", w.Code, w.Body.String())
	}
}

func TestHandleGetLaneWorkflow_unconfiguredBoard(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/lanes/todo/workflow?board=ghost", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

func TestHandleGetLaneWorkflow_laneNotInBoard(t *testing.T) {
	srv, _, _ := newTestServerWithBoard(t)
	// "todo" is a lane on the default board, not on "proja" (triage, shipped).
	w := do(t, srv, http.MethodGet, "/api/lanes/todo/workflow?board=proja", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}
