package server

import (
	"bytes"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/trobukan/alice/internal/content"
	"github.com/trobukan/alice/internal/lovers"
	"github.com/trobukan/alice/web"
)

const (
	contentSecurityPolicy = "default-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; frame-src https://open.spotify.com; script-src 'none'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	assetCacheControl     = "public, max-age=86400"
)

type page struct {
	lovers.Lovers
	Content content.Site
}

type app struct {
	tmpl *template.Template
	site content.Site
	now  func() time.Time
}

func New() http.Handler {
	return newHandler(content.SiteContent(), time.Now)
}

func newHandler(site content.Site, now func() time.Time) http.Handler {
	tmpl := template.Must(template.ParseFS(web.Files, "templates/index.html"))
	a := &app{tmpl: tmpl, site: site, now: now}

	mux := http.NewServeMux()

	assets, err := fs.Sub(web.Files, "assets")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", assetsHandler(assets)))

	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /health", health)

	return securityHeaders(mux)
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	err := a.tmpl.Execute(&buf, page{
		Lovers:  lovers.Since(a.site.Relationship.Since, a.now(), a.site.Relationship.Location),
		Content: a.site,
	})
	if err != nil {
		slog.Error("render index template", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(buf.Bytes()); err != nil {
		slog.Error("write index response", "error", err)
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte("ok")); err != nil {
		slog.Error("write health response", "error", err)
	}
}

func assetsHandler(assets fs.FS) http.Handler {
	fileServer := http.FileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(assets, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", assetCacheControl)
		fileServer.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}
