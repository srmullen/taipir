package server

import (
	"fmt"
	"net/http"

	"srmullen/taipir/pkg/boards"
)

// LaneWorkflowResponse is the JSON representation for
// GET /api/lanes/{name}/workflow.
type LaneWorkflowResponse struct {
	Lane    string `json:"lane"`
	Board   string `json:"board"`
	Content string `json:"content"`
}

// handleGetLaneWorkflow serves GET /api/lanes/{name}/workflow?board=<board>:
// the Lane workflow, which is the body of the lane's Lane file. board is
// required. A lane that does not exist is a 404; a lane whose Lane file is
// empty is a 200 with empty content. See
// docs/adr/0028-filesystem-defined-boards-and-lanes.md.
func (s *Server) handleGetLaneWorkflow(w http.ResponseWriter, r *http.Request) {
	lane := r.PathValue("name")
	board := r.URL.Query().Get("board")
	if board == "" {
		writeError(w, http.StatusBadRequest, `"board" query parameter is required`)
		return
	}

	l, found, err := boards.GetLane(s.config().BoardsDir, board, lane)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no lane %q on board %q", lane, board))
		return
	}

	writeJSON(w, http.StatusOK, LaneWorkflowResponse{Lane: lane, Board: board, Content: l.Workflow})
}
