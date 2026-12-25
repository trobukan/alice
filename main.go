package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"
)

type Lovers struct {
	Years  int
	Months int
	Days   int
}

// Span returns the elapsed time as a Spanish phrase, e.g. "3 meses y 28 días".
func (l Lovers) Span() string {
	parts := make([]string, 0, 3)
	if l.Years > 0 {
		parts = append(parts, plural(l.Years, "año", "años"))
	}
	if l.Months > 0 {
		parts = append(parts, plural(l.Months, "mes", "meses"))
	}
	if l.Days > 0 || len(parts) == 0 {
		parts = append(parts, plural(l.Days, "día", "días"))
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " y " + parts[len(parts)-1]
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

//go:embed templates/*.html templates/assets/*
var files embed.FS

var loveStart = time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC)

func yearsMonthsDaysSince(start, now time.Time) (int, int, int) {
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if nowDate.Before(start) {
		return 0, 0, 0
	}

	years := nowDate.Year() - start.Year()
	months := int(nowDate.Month()) - int(start.Month())
	if nowDate.Day() < start.Day() {
		months--
	}
	if months < 0 {
		years--
		months += 12
	}

	anchor := start.AddDate(years, months, 0)
	days := int(nowDate.Sub(anchor) / (24 * time.Hour))

	return years, months, days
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
		tmpl.Execute(w, Lovers{Years: years, Months: months, Days: days})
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
