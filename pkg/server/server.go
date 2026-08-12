package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store"
)

// Server is an HTTP server for the taipir task API.
type Server struct {
	cfg       *config.Config
	store     store.Store
	userStore store.UserStore
	mux       *http.ServeMux
}

// New creates a Server and registers all routes.
func New(cfg *config.Config, s store.Store, us store.UserStore) *Server {
	srv := &Server{
		cfg:       cfg,
		store:     s,
		userStore: us,
		mux:       http.NewServeMux(),
	}

	srv.mux.HandleFunc("GET /health", srv.handleHealth)
	srv.mux.HandleFunc("GET /api/project", srv.handleGetProject)
	srv.mux.HandleFunc("GET /api/boards", srv.handleGetBoards)
	srv.mux.HandleFunc("GET /api/tasks", srv.handleListTasks)
	srv.mux.HandleFunc("GET /api/tasks/{name}", srv.handleGetTask)
	srv.mux.HandleFunc("POST /api/tasks", srv.handleCreateTask)
	srv.mux.HandleFunc("PUT /api/tasks/{name}", srv.handleUpdateTask)
	srv.mux.HandleFunc("PATCH /api/tasks/{name}", srv.handlePatchTask)
	srv.mux.HandleFunc("DELETE /api/tasks/{name}", srv.handleDeleteTask)

	srv.mux.HandleFunc("GET /api/users", srv.handleListUsers)
	srv.mux.HandleFunc("GET /api/users/{name}", srv.handleGetUser)
	srv.mux.HandleFunc("POST /api/users", srv.handleCreateUser)
	srv.mux.HandleFunc("PUT /api/users/{name}", srv.handleUpdateUser)
	srv.mux.HandleFunc("PATCH /api/users/{name}", srv.handlePatchUser)
	srv.mux.HandleFunc("DELETE /api/users/{name}", srv.handleDeleteUser)
	srv.mux.HandleFunc("GET /api/users/{name}/bundle", srv.handleGetUserBundle)

	srv.mux.Handle("/", staticHandler())

	return srv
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
