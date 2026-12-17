// Package webui serves the compiled React SPA embedded in the Go binary.
//
// The frontend lives in web/ and `npm run build` writes its output to
// internal/webui/dist. A tracked .gitkeep keeps the directory present so the
// binary always compiles; without a frontend build it serves a short notice.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler returns the SPA handler backed by the embedded build output.
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic("webui: embedded dist directory missing: " + err.Error())
	}
	return NewHandler(sub)
}

// NewHandler serves static assets from files and falls back to index.html for
// client-side routes (/presupuesto, /movimientos...). Unknown /api paths get a
// JSON 404 so API clients never receive HTML.
func NewHandler(files fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(files))
	index, indexErr := fs.ReadFile(files, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		setSecurityHeaders(w)

		if indexErr != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(placeholderHTML))
			return
		}

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && name != "index.html" {
			if info, err := fs.Stat(files, name); err == nil && !info.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					// Vite fingerprints asset filenames, so they can be cached forever.
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}

func setSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
}

const placeholderHTML = `<!doctype html>
<html lang="es"><head><meta charset="utf-8"><title>Budgeteate</title>
<style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;color:#131722;display:grid;place-items:center;min-height:100vh;margin:0}
main{max-width:420px;padding:24px}code{background:#F0F3FA;padding:2px 6px;border-radius:4px}</style></head>
<body><main><h1>Interfaz web no compilada</h1>
<p>La API está funcionando, pero este binario se compiló sin el frontend.</p>
<p>Ejecutá <code>make build-web</code> y volvé a compilar el binario.</p></main></body></html>`
