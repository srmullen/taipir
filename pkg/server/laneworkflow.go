package server

import (
	"fmt"
	"net/http"

	"srmullen/taipir/pkg/laneworkflow"
)

// LaneWorkflowResponse is the JSON representation for
// GET /api/lanes/{name}/workflow.
type LaneWorkflowResponse struct {
	Lane    string `json:"lane"`
	Board   string `json:"board,omitempty"`
	Content string `json:"content"`
}

// handleGetLaneWorkflow serves GET /api/lanes/{name}/workflow?board=<board>:
// the read-only content of a lane workflow doc, per
// docs/adr/0026-lane-workflow-docs.md. {name} is the lane name.
func (s *Server) handleGetLaneWorkflow(w http.ResponseWriter, r *http.Request) {
	lane := r.PathValue("name")
	board := r.URL.Query().Get("board")

	bc, boardOK := s.config().ResolveBoard(board)
	if !boardOK {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("board %q is not configured", board))
		return
	}
	if !laneValid(lane, bc.Lanes.Names()) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", lane))
		return
	}

	content, found, err := laneworkflow.Read(bc.Dir, lane)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no workflow doc for lane %q", lane))
		return
	}

	writeJSON(w, http.StatusOK, LaneWorkflowResponse{Lane: lane, Board: board, Content: content})
}
