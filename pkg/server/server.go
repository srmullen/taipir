package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"srmullen/taipir/pkg/bus"
	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/statechart"
	"srmullen/taipir/pkg/store"
)

// Server is an HTTP server for the taipir task API.
type Server struct {
	cfg            *config.Config
	store          store.Store
	bus            bus.EventBus
	mux            *http.ServeMux
	statechartCache sync.Map // path string → *statechart.Statechart
}

// New creates a Server and registers all routes. b may be nil; in that case a
// MemoryBus is used.
func New(cfg *config.Config, s store.Store, b bus.EventBus) *Server {
	if b == nil {
		b = bus.NewMemoryBus()
	}
	srv := &Server{
		cfg:   cfg,
		store: s,
		bus:   b,
		mux:   http.NewServeMux(),
	}

	srv.mux.HandleFunc("GET /health", srv.handleHealth)
	srv.mux.HandleFunc("GET /api/lanes", srv.handleGetLanes)
	srv.mux.HandleFunc("GET /api/tasks", srv.handleListTasks)
	srv.mux.HandleFunc("GET /api/tasks/{name}", srv.handleGetTask)
	srv.mux.HandleFunc("POST /api/tasks", srv.handleCreateTask)
	srv.mux.HandleFunc("PUT /api/tasks/{name}", srv.handleUpdateTask)
	srv.mux.HandleFunc("PATCH /api/tasks/{name}", srv.handlePatchTask)
	srv.mux.HandleFunc("DELETE /api/tasks/{name}", srv.handleDeleteTask)
	srv.mux.HandleFunc("POST /api/tasks/{name}/events", srv.handleTaskEvent)

	return srv
}

// StartAgents subscribes each configured agent to its NATS subject and spawns
// the configured command when a matching state event arrives. Returns a cancel
// function that unsubscribes all agents.
func (s *Server) StartAgents() func() {
	var cancels []func()
	for _, agent := range s.cfg.Agents {
		a := agent // capture
		cancel, err := s.bus.Subscribe(a.Subscribe, func(ctx context.Context, subject string, data []byte) error {
			// Parse the incoming TaskEvent to extract interpolation values.
			var evt bus.TaskEvent
			_ = json.Unmarshal(data, &evt)

			vars := map[string]string{
				"task.name": evt.TaskName,
				"task.to":   evt.ToState,
				"task.from": evt.FromState,
			}
			cmdStr := interpolateVars(a.Command, vars)
			go func() {
				cmd := exec.CommandContext(ctx, "sh", "-c", cmdStr)
				out, err := cmd.CombinedOutput()
				if err != nil {
					log.Printf("agent %s: command error: %v\n%s", a.Name, err, out)
				} else {
					log.Printf("agent %s: command output:\n%s", a.Name, out)
				}
			}()
			return nil
		})
		if err != nil {
			log.Printf("agent %s: subscribe %q failed: %v", a.Name, a.Subscribe, err)
			continue
		}
		cancels = append(cancels, cancel)
	}
	return func() {
		for _, c := range cancels {
			c()
		}
	}
}

// interpolateVars replaces {{key}} tokens in s with values from vars.
func interpolateVars(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

// loadStatechart returns a cached (or freshly loaded) Statechart for the given path.
func (s *Server) loadStatechart(path string) (*statechart.Statechart, error) {
	if v, ok := s.statechartCache.Load(path); ok {
		return v.(*statechart.Statechart), nil
	}
	sc, err := statechart.Load(path)
	if err != nil {
		return nil, err
	}
	s.statechartCache.Store(path, sc)
	return sc, nil
}

// ServeHTTP implements http.Handler. Wraps the mux with CORS and request logging.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	start := time.Now()
	rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
	s.mux.ServeHTTP(rw, r)
	log.Printf("%s\t%s %s\t%d\t%s",
		time.Now().UTC().Format(time.RFC3339),
		r.Method, r.URL.Path,
		rw.status,
		fmt.Sprintf("%.2fms", float64(time.Since(start).Microseconds())/1000),
	)
}

// responseWriter wraps http.ResponseWriter to capture the status code for logging.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

// writeJSON encodes v as JSON and sets Content-Type: application/json.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes {"error": msg} with the given status code.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
