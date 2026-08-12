package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	webui "srmullen/taipir/web"
)

// staticHandler serves the embedded Svelte UI (web/dist), with an SPA
// fallback to index.html so the client-side router (docs/adr/0024) can
// handle a hard refresh or a direct link on a path like /tasks/foo. Vite's
// built assets always carry a hash and a file extension, so a miss on a
// path whose last segment has no extension is treated as an app route
// (serve index.html) rather than a missing file (404). /api and /health
// paths are never eligible for the fallback, even though unmatched
// sub-paths under them (e.g. a typo'd /api/foo) reach this handler the same
// way an unmatched app route does — see docs/adr/0009.
func staticHandler() http.Handler {
	dist, err := fs.Sub(webui.Dist, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	fsys := http.FS(dist)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAppRoute(r.URL.Path) {
			if _, err := fsys.Open(r.URL.Path); err != nil {
				r = cloneRequestWithPath(r, "/")
			}
		}
		fileServer.ServeHTTP(w, r)
	})
}

// isAppRoute reports whether p is eligible for the SPA index.html fallback:
// not under /api or /health, and its last path segment has no extension.
func isAppRoute(p string) bool {
	if p == "/api" || strings.HasPrefix(p, "/api/") || p == "/health" || strings.HasPrefix(p, "/health/") {
		return false
	}
	return path.Ext(p) == ""
}

// cloneRequestWithPath returns a shallow copy of r with its URL path
// replaced, so the original request (and its logging) is left untouched.
func cloneRequestWithPath(r *http.Request, p string) *http.Request {
	r2 := r.Clone(r.Context())
	r2.URL.Path = p
	return r2
}
