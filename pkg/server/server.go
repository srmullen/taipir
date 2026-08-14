package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store"
)

// ConfigSource lets a Server re-read its config from disk while running.
// Path is the resolved taipir.toml file whose modification time triggers a
// reload; Reload rebuilds the Config the same way it was first loaded,
// including any CLI-flag overrides — see ADR-0025 for the full design. A
// zero-value ConfigSource (empty Path) disables hot reload entirely.
type ConfigSource struct {
	Path   string
	Reload func() (*config.Config, error)
}

// configReload bundles the mutable state behind hot reload: the source
// description plus the last known-good modtime, guarded so concurrent
// requests that all observe the same file change reload at most once. Kept
// as its own type (rather than three loose fields on Server) since these
// only ever change together, inside maybeReload.
type configReload struct {
	source    ConfigSource
	reloadMu  sync.Mutex
	modTimeNS atomic.Int64
}

// maybeReload re-reads taipir.toml into cfg if it has changed on disk since
// the last check. It is called on every request (see Server.ServeHTTP), but
// the common case — nothing changed — costs one lock-free os.Stat and an
// int64 comparison; reloadMu is only taken once a stat indicates the file
// looks newer, with a second check under the lock so concurrent requests
// racing the same change don't all re-parse the file. A reload that fails
// to parse or fails validation is logged and discarded — modTimeNS stays at
// the last known-good value so the broken file is retried on every
// subsequent request until it's fixed. See ADR-0025.
func (r *configReload) maybeReload(cfg *atomic.Pointer[config.Config]) {
	if r.source.Path == "" {
		return
	}

	info, err := os.Stat(r.source.Path)
	if err != nil {
		log.Printf("config reload: stat %s: %v", r.source.Path, err)
		return
	}
	modNS := info.ModTime().UnixNano()
	if modNS <= r.modTimeNS.Load() {
		return
	}

	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	if modNS <= r.modTimeNS.Load() {
		return
	}

	newCfg, err := r.source.Reload()
	if err != nil {
		log.Printf("config reload: %s: %v (keeping last-good config)", r.source.Path, err)
		return
	}
	cfg.Store(newCfg)
	r.modTimeNS.Store(modNS)
	log.Printf("config reloaded from %s", r.source.Path)
}

// Server is an HTTP server for the taipir task API.
type Server struct {
	cfg       atomic.Pointer[config.Config]
	reload    configReload
	store     store.Store
	userStore store.UserStore
	mux       *http.ServeMux
}

// New creates a Server and registers all routes. cs configures hot reload
// (see ConfigSource); pass the zero value to disable it.
func New(cfg *config.Config, s store.Store, us store.UserStore, cs ConfigSource) *Server {
	srv := &Server{
		store:     s,
		userStore: us,
		mux:       http.NewServeMux(),
	}
	srv.reload.source = cs
	srv.cfg.Store(cfg)
	if cs.Path != "" {
		if info, err := os.Stat(cs.Path); err == nil {
			srv.reload.modTimeNS.Store(info.ModTime().UnixNano())
		}
	}

	srv.mux.HandleFunc("GET /health", srv.handleHealth)
	srv.mux.HandleFunc("GET /api/project", srv.handleGetProject)
	srv.mux.HandleFunc("GET /api/boards", srv.handleGetBoards)
	srv.mux.HandleFunc("GET /api/lanes/{name}/workflow", srv.handleGetLaneWorkflow)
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

// config returns the currently active config, reflecting the most recent
// successful reload if hot reload is enabled.
func (s *Server) config() *config.Config {
	return s.cfg.Load()
}

// ServeHTTP implements http.Handler. Wraps the mux with CORS and request logging.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.reload.maybeReload(&s.cfg)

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
