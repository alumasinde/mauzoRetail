// Package webui serves the embedded back-office SPA (frontend/apps/web build
// output) from the API binary — one MauzoRetail executable serves /api and the
// tenant UI, so a VPS or shop PC needs no separate web server.
//
// The build pipeline (deploy/build.ps1) copies frontend/apps/web/build into
// internal/webui/static before `go build`. static/.placeholder is committed so
// a fresh checkout still compiles — without the real bundle the handler answers
// 503 instead of pretending the UI exists.
package webui

import (
	"bytes"
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
)

//go:embed all:static
var staticFS embed.FS

// Mount registers the SPA catch-all. Call it AFTER the /api routes: chi prefers
// concrete segments for registered paths, but an unknown /api/* miss still falls
// through to this handler — it answers a JSON 404 there, index.html elsewhere.
func Mount(r chi.Router) {
	assets, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // go:embed guarantees the dir exists
	}
	h := &handler{assets: assets}
	r.Get("/*", h.serve)
}

type handler struct {
	assets fs.FS
}

func (h *handler) serve(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

	// Unknown API paths must keep the JSON error contract — never index.html.
	if strings.HasPrefix(p, "api/") {
		httpx.WriteError(w, r, httpx.ErrNotFound)
		return
	}
	if p == "" {
		p = "index.html"
	}

	f, ok := openFile(h.assets, p)
	if !ok {
		// SPA fallback: deep links (/sales, /customers/…) resolve client-side.
		f, ok = openFile(h.assets, "index.html")
		if !ok {
			http.Error(w,
				"Web UI not installed — rebuild with deploy/build.ps1 (or `go build` after copying the frontend bundle into internal/webui/static).",
				http.StatusServiceUnavailable)
			return
		}
		p = "index.html"
	}
	defer func() { _ = f.Close() }()

	// Vite fingerprints everything under _app/ — safe to cache forever.
	// index.html (and any unhashed top-level asset) must revalidate.
	if strings.HasPrefix(p, "_app/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, p, time.Time{}, seekable(f))
}

// openFile returns the file only when it exists and isn't a directory.
func openFile(fsys fs.FS, name string) (fs.File, bool) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, false
	}
	if st, err := f.Stat(); err != nil || st.IsDir() {
		_ = f.Close()
		return nil, false
	}
	return f, true
}

// seekable adapts an fs.File to io.ReadSeeker — embed files already are, but
// read through defensively so a future non-embed source still works.
func seekable(f fs.File) io.ReadSeeker {
	if rs, ok := f.(io.ReadSeeker); ok {
		return rs
	}
	data, _ := io.ReadAll(f)
	return bytes.NewReader(data)
}
