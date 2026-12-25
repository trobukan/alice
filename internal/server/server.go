package server

import (
	"html/template"
	"io/fs"
	"net/http"
	"time"

	"github.com/trobukan/alice/internal/content"
	"github.com/trobukan/alice/internal/lovers"
	"github.com/trobukan/alice/web"
)

type page struct {
	lovers.Lovers
	Content content.Site
}

func New() http.Handler {
	tmpl := template.Must(template.ParseFS(web.Files, "templates/index.html"))

	mux := http.NewServeMux()

	assets, err := fs.Sub(web.Files, "assets")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			site := content.SiteContent()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl.Execute(w, page{
			Lovers:  lovers.Since(site.Relationship.Since, time.Now(), site.Relationship.Location),
			Content: site,
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return mux
}
