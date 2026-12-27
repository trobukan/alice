package server

import (
	"bytes"
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/trobukan/alice/internal/content"
)

var update = flag.Bool("update", false, "update golden files")

func testHandler() http.Handler {
	return newHandler(content.SiteContent(), func() time.Time {
		return time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC)
	}, nil)
}

type stubDailyMessages struct {
	items []string
}

func (s stubDailyMessages) Items(context.Context) []string {
	return s.items
}

func TestHomeGolden(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if body := rec.Body.String(); !strings.Contains(body, "3 meses y 26 días") {
		t.Errorf("body missing expected span: %s", body)
	}

	golden := filepath.Join("testdata", "index.golden.html")
	got := rec.Body.Bytes()
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden file (run with -update to create it): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("rendered HTML differs from golden file %s", golden)
	}
}

func TestSectionPages(t *testing.T) {
	h := testHandler()
	pages := []struct {
		path   string
		active string
		title  string
	}{
		{"/nuestra-historia", "historia", "nuestra historia"},
		{"/recuerdos", "recuerdos", "recuerdos"},
	}
	for _, p := range pages {
		req := httptest.NewRequest(http.MethodGet, p.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", p.path, rec.Code, http.StatusOK)
			continue
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Errorf("%s: Content-Type = %q, want text/html", p.path, got)
		}
		body := rec.Body.String()
		active := `href="` + p.path + `" class="is-active" aria-current="page"`
		if !strings.Contains(body, active) {
			t.Errorf("%s: body missing active nav link %s", p.path, active)
		}
		if !strings.Contains(body, p.title) {
			t.Errorf("%s: body missing section title %q", p.path, p.title)
		}
	}
}

func TestDailyMessages(t *testing.T) {
	site := content.SiteContent()
	site.DailyMessages.Items = []string{"primero", "segundo", "tercero"}

	cases := []struct {
		name        string
		now         time.Time
		wantIndex   int
		wantVisible string
	}{
		{"start day", time.Date(2026, time.December, 26, 15, 0, 0, 0, time.UTC), 0, "primero"},
		{"still same day in santiago", time.Date(2026, time.December, 27, 2, 0, 0, 0, time.UTC), 0, "primero"},
		{"next day in santiago", time.Date(2026, time.December, 27, 3, 0, 0, 0, time.UTC), 1, "segundo"},
	}
	for _, tc := range cases {
		h := newHandler(site, func() time.Time { return tc.now }, nil)
		req := httptest.NewRequest(http.MethodGet, "/mensajes-diarios", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want %d", tc.name, rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Errorf("%s: Content-Type = %q, want text/html", tc.name, got)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `data-index="`+strconv.Itoa(tc.wantIndex)+`"`) {
			t.Errorf("%s: body missing data-index=%d", tc.name, tc.wantIndex)
		}
		if !strings.Contains(body, `<p class="daily-message" data-daily-message>`+tc.wantVisible+`</p>`) {
			t.Errorf("%s: body missing visible message %q", tc.name, tc.wantVisible)
		}
		for _, item := range site.DailyMessages.Items {
			if item != tc.wantVisible && !strings.Contains(body, `<p class="daily-message" data-daily-message hidden>`+item+`</p>`) {
				t.Errorf("%s: body missing hidden message %q", tc.name, item)
			}
		}
		if !strings.Contains(body, `href="/mensajes-diarios" class="is-active" aria-current="page"`) {
			t.Errorf("%s: body missing active nav link", tc.name)
		}
	}
}

func TestDailyMessagesFromSource(t *testing.T) {
	h := newHandler(
		content.SiteContent(),
		func() time.Time { return time.Date(2026, time.December, 27, 15, 0, 0, 0, time.UTC) },
		stubDailyMessages{items: []string{"desde la planilla", "otra"}},
	)

	req := httptest.NewRequest(http.MethodGet, "/mensajes-diarios", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `data-index="1"`) {
		t.Errorf("body missing data-index=1")
	}
	if !strings.Contains(body, `<p class="daily-message" data-daily-message>otra</p>`) {
		t.Errorf("body missing visible message from source")
	}
	if !strings.Contains(body, `<p class="daily-message" data-daily-message hidden>desde la planilla</p>`) {
		t.Errorf("body missing hidden message from source")
	}
}

func TestDailyMessagesEmptySource(t *testing.T) {
	site := content.SiteContent()
	site.DailyMessages.Items = []string{"no deberia verse"}

	h := newHandler(
		site,
		func() time.Time { return time.Date(2026, time.December, 27, 15, 0, 0, 0, time.UTC) },
		stubDailyMessages{},
	)

	req := httptest.NewRequest(http.MethodGet, "/mensajes-diarios", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); strings.Contains(body, "no deberia verse") {
		t.Errorf("body should not contain static messages when a source is set")
	}
}

func TestNotFound(t *testing.T) {
	h := testHandler()
	for _, path := range []string{"/no-existe", "/recuerdos/atras", "/a/b/c"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Errorf("%s: Content-Type = %q, want text/html", path, got)
		}

		body := rec.Body.String()
		for _, want := range []string{"esta página no existe", `href="/"`, "no encontrado — Para Alice"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: body missing %q", path, want)
			}
		}
	}
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
}

func TestAssets(t *testing.T) {
	h := testHandler()

	req := httptest.NewRequest(http.MethodGet, "/assets/style.css", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Cache-Control"); got != assetCacheControl {
		t.Errorf("Cache-Control = %q, want %q", got, assetCacheControl)
	}

	for _, path := range []string{"/assets/", "/assets/missing.css"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestManifest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "application/manifest+json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`"name": "Para Alice"`,
		`"start_url": "/"`,
		`"display": "standalone"`,
		`/assets/icon-192.png`,
		`/assets/icon-512.png`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)

	headers := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"X-Frame-Options":         "DENY",
		"Content-Security-Policy": contentSecurityPolicy,
	}
	for name, want := range headers {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
