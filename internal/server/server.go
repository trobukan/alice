package server

import (
	"bytes"
	"context"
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
	contentSecurityPolicy = "default-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; frame-src https://open.spotify.com; script-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	assetCacheControl     = "public, max-age=300"
)

type page struct {
	lovers.Lovers
	Content content.Site
	Title   string
	Active  string
	Section *section
	Daily   *daily
	Age     *age
}

type age struct {
	Since    int64
	Timezone string
	Clock    string
}

type section struct {
	Key   string
	Title string
}

type daily struct {
	Index int
	Day   int
}

type DailyMessagesSource interface {
	Items(ctx context.Context) []string
}

type app struct {
	tmpl  *template.Template
	site  content.Site
	now   func() time.Time
	daily DailyMessagesSource
}

func New(daily DailyMessagesSource) http.Handler {
	return newHandler(content.SiteContent(), time.Now, daily)
}

func newHandler(site content.Site, now func() time.Time, daily DailyMessagesSource) http.Handler {
	tmpl := template.Must(template.ParseFS(web.Files, "templates/*.html"))
	a := &app{tmpl: tmpl, site: site, now: now, daily: daily}

	mux := http.NewServeMux()

	assets, err := fs.Sub(web.Files, "assets")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", assetsHandler(assets)))

	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /nuestra-historia", a.section(section{Key: "historia", Title: "nuestra historia"}))
	mux.HandleFunc("GET /mensajes-diarios", a.dailyMessages)
	mux.HandleFunc("GET /recuerdos", a.section(section{Key: "recuerdos", Title: "recuerdos"}))
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /manifest.webmanifest", manifest)
	mux.HandleFunc("/", a.notFound)

	return securityHeaders(mux)
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	now := a.now()
	rel := a.site.Relationship
	a.render(w, http.StatusOK, "index.html", page{
		Lovers:  lovers.Since(rel.Since, now, rel.Location),
		Content: a.site,
		Title:   a.site.Meta.Title,
		Active:  "inicio",
		Age: &age{
			Since:    rel.Since.UnixMilli(),
			Timezone: rel.Location.String(),
			Clock:    lovers.Clock(rel.Since, now, rel.Location),
		},
	})
}

func (a *app) section(sec section) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.render(w, http.StatusOK, "section.html", page{
			Content: a.site,
			Title:   sec.Title + " — " + a.site.Meta.Title,
			Active:  sec.Key,
			Section: &sec,
		})
	}
}

func (a *app) dailyMessages(w http.ResponseWriter, r *http.Request) {
	site := a.site
	if a.daily != nil {
		site.DailyMessages.Items = a.daily.Items(r.Context())
	}
	now := a.now()
	a.render(w, http.StatusOK, "mensajes-diarios.html", page{
		Content: site,
		Title:   site.DailyMessages.Kicker + " — " + site.Meta.Title,
		Active:  "mensajes",
		Daily: &daily{
			Index: site.DailyMessages.IndexAt(now),
			Day:   site.DailyMessages.DayNumber(now),
		},
	})
}

func (a *app) notFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, http.StatusNotFound, "404.html", page{
		Content: a.site,
		Title:   "no encontrado — " + a.site.Meta.Title,
	})
}

func (a *app) render(w http.ResponseWriter, status int, name string, data page) {
	var buf bytes.Buffer
	if err := a.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		slog.Error("render template", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(buf.Bytes()); err != nil {
		slog.Error("write response", "template", name, "error", err)
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte("ok")); err != nil {
		slog.Error("write health response", "error", err)
	}
}

func manifest(w http.ResponseWriter, r *http.Request) {
	data, err := web.Files.ReadFile("manifest.webmanifest")
	if err != nil {
		slog.Error("read manifest", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", assetCacheControl)
	if _, err := w.Write(data); err != nil {
		slog.Error("write manifest", "error", err)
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
