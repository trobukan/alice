package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"time"
)

//go:embed templates/*.html templates/assets/*
var files embed.FS

type Page struct {
	Lovers
	Content Site
}

func main() {
	tmpl := template.Must(template.ParseFS(files, "templates/index.html"))

	mux := http.NewServeMux()

	assets, err := fs.Sub(files, "templates/assets")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		years, months, days := yearsMonthsDaysSince(loveStart, time.Now())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl.Execute(w, Page{
			Lovers:  Lovers{Years: years, Months: months, Days: days},
			Content: siteContent(),
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("rodando en el port: %s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
