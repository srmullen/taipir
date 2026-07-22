package server

import (
	"io/fs"
	"net/http"

	webui "srmullen/taipir/web"
)

// staticHandler serves the embedded Svelte UI (web/dist). It's a plain
// http.FileServer over the embedded fs.FS: no SPA fallback rewrite to
// index.html, since the UI has no client-side path router (see
// docs/adr/0009-web-ui-embedded-in-binary.md).
func staticHandler() http.Handler {
	dist, err := fs.Sub(webui.Dist, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(dist))
}
