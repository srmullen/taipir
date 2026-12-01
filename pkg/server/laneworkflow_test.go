package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

func getLaneWorkflow(t *testing.T, srv *Server, path string) LaneWorkflowResponse {
	t.Helper()
	w := do(t, srv, http.MethodGet, path, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200; body: %s", path, w.Code, w.Body.String())
	}
	var body LaneWorkflowResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body
}

func TestHandleGetLaneWorkflow_flatLaneFile(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	writeBoardFile(t, boardDir, "triage.md", "---\norder: 1\n---\n\n# Triage\n\nSort incoming work.\n")

	got := getLaneWorkflow(t, srv, "/api/lanes/triage/workflow?board=proja")
	want := LaneWorkflowResponse{Lane: "triage", Board: "proja", Content: "# Triage\n\nSort incoming work.\n"}
	if got != want {
		t.Errorf("body = %+v, want %+v (the Lane file body, without frontmatter)", got, want)
	}
}

func TestHandleGetLaneWorkflow_directoryLaneFile(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	writeBoardFile(t, boardDir, "review/lane.md", "# Review\n")
	writeBoardFile(t, boardDir, "review/check.sh", "#!/bin/sh\n")

	got := getLaneWorkflow(t, srv, "/api/lanes/review/workflow?board=proja")
	if got.Content != "# Review\n" {
		t.Errorf("Content = %q, want %q", got.Content, "# Review\n")
	}
}

// An empty Lane file still defines a lane: 200 with empty content, where a
// lane that does not exist is a 404.
func TestHandleGetLaneWorkflow_emptyLaneFile(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	writeBoardFile(t, boardDir, "blank.md", "")

	w := do(t, srv, http.MethodGet, "/api/lanes/blank/workflow?board=proja", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var raw map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if content, ok := raw["content"]; !ok || content != "" {
		t.Errorf("body = %v, want a content field holding the empty string", raw)
	}

	// triage.md is frontmatter only.
	if got := getLaneWorkflow(t, srv, "/api/lanes/triage/workflow?board=proja"); got.Content != "" {
		t.Errorf("Content = %q, want empty for a frontmatter-only Lane file", got.Content)
	}
}

func TestHandleGetLaneWorkflow_notFound(t *testing.T) {
	srv, _, _ := newTestServerWithBoard(t)

	for name, path := range map[string]string{
		"no such lane":        "/api/lanes/ghost/workflow?board=proja",
		"no such board":       "/api/lanes/triage/workflow?board=ghost",
		"board.md is no lane": "/api/lanes/board/workflow?board=proja",
	} {
		w := do(t, srv, http.MethodGet, path, "")
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404; body: %s", name, w.Code, w.Body.String())
		}
	}
}

func TestHandleGetLaneWorkflow_boardIsRequired(t *testing.T) {
	srv, _, _ := newTestServerWithBoard(t)

	for _, path := range []string{"/api/lanes/triage/workflow", "/api/lanes/triage/workflow?board="} {
		w := do(t, srv, http.MethodGet, path, "")
		if w.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want 400; body: %s", path, w.Code, w.Body.String())
		}
	}
}

// A Lane file added or edited while the server runs is served on the next
// request.
func TestHandleGetLaneWorkflow_picksUpFilesystemChanges(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)

	if w := do(t, srv, http.MethodGet, "/api/lanes/review/workflow?board=proja", ""); w.Code != http.StatusNotFound {
		t.Fatalf("status before the Lane file exists = %d, want 404", w.Code)
	}

	writeBoardFile(t, boardDir, "review.md", "first")
	if got := getLaneWorkflow(t, srv, "/api/lanes/review/workflow?board=proja"); got.Content != "first" {
		t.Errorf("Content = %q, want %q", got.Content, "first")
	}

	writeBoardFile(t, boardDir, "review.md", "second")
	if got := getLaneWorkflow(t, srv, "/api/lanes/review/workflow?board=proja"); got.Content != "second" {
		t.Errorf("Content after edit = %q, want %q", got.Content, "second")
	}
}
