// Package mindmapapp serves the Miro board app that turns the cards written by
// miro_create_mindmap into native mind maps.
//
// The files are static and public. They hold no token and no board data: the
// app runs in the user's browser with the permissions granted to it in Miro,
// and the Content-Security-Policy keeps it from sending anything elsewhere.
package mindmapapp

import (
	"embed"
	"net/http"
	"strings"
)

// Path is where the app is mounted. Its URL in Miro is <server>/mindmap-app/.
const Path = "/mindmap-app/"

//go:embed static/index.html static/app.mjs static/mindmap.mjs
var files embed.FS

const policy = "default-src 'none'; script-src 'self' https://miro.com; " +
	"frame-ancestors https://miro.com https://*.miro.com; base-uri 'none'; form-action 'none'"

// types doubles as the allowlist of what is served.
var types = map[string]string{
	"index.html":  "text/html; charset=utf-8",
	"app.mjs":     "text/javascript; charset=utf-8",
	"mindmap.mjs": "text/javascript; charset=utf-8",
}

// Handler serves the app. It needs no authentication: Miro loads it in an
// iframe and cannot send the MCP bearer token.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, Path)
		if name == "" {
			name = "index.html"
		}
		contentType, ok := types[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := files.ReadFile("static/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", contentType)
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Robots-Tag", "noindex")
		h.Set("Cache-Control", "no-cache")
		// A sandboxed iframe has an opaque origin and loads modules through CORS.
		h.Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodGet {
			_, _ = w.Write(body)
		}
	})
}
