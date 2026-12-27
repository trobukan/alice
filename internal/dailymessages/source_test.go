package dailymessages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNormalizeURL(t *testing.T) {
	id := "1rQDMS9vNnrfc4DNPtWKoPwRcIwxc6a8qFJ-xShcu9Ro"
	want := "https://docs.google.com/spreadsheets/d/" + id + "/gviz/tq?tqx=out:csv&gid=0"
	if got := normalizeURL("  " + id + " "); got != want {
		t.Errorf("normalizeURL(id) = %q, want %q", got, want)
	}

	full := "https://example.com/sheet.csv"
	if got := normalizeURL(full); got != full {
		t.Errorf("normalizeURL(url) = %q, want %q", got, full)
	}
	if got := normalizeURL("  "); got != "" {
		t.Errorf("normalizeURL(empty) = %q, want empty", got)
	}
}

func TestParseMessages(t *testing.T) {
	cases := []struct {
		name string
		csv  string
		want []string
	}{
		{
			name: "header in first column",
			csv:  "mensaje\nhola\n\n  chau  \n",
			want: []string{"hola", "chau"},
		},
		{
			name: "header in second column ignores other columns",
			csv:  "fecha,mensaje\n2026-12-26,hola\n2026-12-27,chau\n",
			want: []string{"hola", "chau"},
		},
		{
			name: "no header uses first column",
			csv:  "primero\nsegundo\n",
			want: []string{"primero", "segundo"},
		},
		{
			name: "quoted commas and newlines",
			csv:  "mensaje\n\"hola, mundo\"\n\"linea1\nlinea2\"\n",
			want: []string{"hola, mundo", "linea1\nlinea2"},
		},
		{
			name: "leading blank rows before header",
			csv:  "\n\nMensaje\nhola\n",
			want: []string{"hola"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseMessages(strings.NewReader(tc.csv))
			if err != nil {
				t.Fatalf("parseMessages() error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseMessages() = %#v, want %#v", got, tc.want)
			}
		})
	}

	for _, csv := range []string{"", "mensaje\n\n  \n"} {
		if _, err := parseMessages(strings.NewReader(csv)); err == nil {
			t.Errorf("parseMessages(%q) error = nil, want error", csv)
		}
	}
}

type sheetServer struct {
	mu     sync.Mutex
	status int
	body   string
	ctype  string
	calls  int
}

func (s *sheetServer) set(status int, ctype, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.ctype, s.body = status, ctype, body
}

func (s *sheetServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *sheetServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.calls++
	status, ctype, body := s.status, s.ctype, s.body
	s.mu.Unlock()

	if ctype != "" {
		w.Header().Set("Content-Type", ctype)
	}
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func TestSourceCachingAndFallback(t *testing.T) {
	sheet := &sheetServer{status: http.StatusOK, ctype: "text/csv", body: "mensaje\nuno\ndos\n"}
	ts := httptest.NewServer(sheet)
	defer ts.Close()

	now := time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC)
	src := newSource(ts.URL, 5*time.Minute, ts.Client(), func() time.Time { return now })

	got := src.Items(context.Background())
	if want := []string{"uno", "dos"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Items() = %#v, want %#v", got, want)
	}
	if sheet.count() != 1 {
		t.Fatalf("fetch count = %d, want 1", sheet.count())
	}

	now = now.Add(4 * time.Minute)
	got = src.Items(context.Background())
	if want := []string{"uno", "dos"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cached Items() = %#v, want %#v", got, want)
	}
	if sheet.count() != 1 {
		t.Errorf("fetch count within TTL = %d, want 1", sheet.count())
	}

	now = now.Add(time.Minute)
	got = src.Items(context.Background())
	if want := []string{"uno", "dos"}; !reflect.DeepEqual(got, want) {
		t.Errorf("refreshed Items() = %#v, want %#v", got, want)
	}
	if sheet.count() != 2 {
		t.Errorf("fetch count after TTL = %d, want 2", sheet.count())
	}

	sheet.set(http.StatusInternalServerError, "text/plain", "boom")
	now = now.Add(5 * time.Minute)
	got = src.Items(context.Background())
	if want := []string{"uno", "dos"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fallback Items() = %#v, want %#v", got, want)
	}
	if sheet.count() != 3 {
		t.Errorf("fetch count on failure = %d, want 3", sheet.count())
	}

	now = now.Add(30 * time.Second)
	_ = src.Items(context.Background())
	if sheet.count() != 3 {
		t.Errorf("fetch count during backoff = %d, want 3", sheet.count())
	}

	sheet.set(http.StatusOK, "text/csv", "mensaje\ntres\n")
	now = now.Add(31 * time.Second)
	got = src.Items(context.Background())
	if want := []string{"tres"}; !reflect.DeepEqual(got, want) {
		t.Errorf("recovered Items() = %#v, want %#v", got, want)
	}
	if sheet.count() != 4 {
		t.Errorf("fetch count after backoff = %d, want 4", sheet.count())
	}
}

func TestSourceEmptySheetKeepsLastGood(t *testing.T) {
	sheet := &sheetServer{status: http.StatusOK, ctype: "text/csv", body: "mensaje\nuno\n"}
	ts := httptest.NewServer(sheet)
	defer ts.Close()

	now := time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC)
	src := newSource(ts.URL, 5*time.Minute, ts.Client(), func() time.Time { return now })

	if got := src.Items(context.Background()); !reflect.DeepEqual(got, []string{"uno"}) {
		t.Fatalf("Items() = %#v, want [uno]", got)
	}

	sheet.set(http.StatusOK, "text/csv", "mensaje\n")
	now = now.Add(5 * time.Minute)
	if got := src.Items(context.Background()); !reflect.DeepEqual(got, []string{"uno"}) {
		t.Errorf("Items() after empty sheet = %#v, want [uno]", got)
	}
}

func TestSourceColdFailureAndHTML(t *testing.T) {
	sheet := &sheetServer{status: http.StatusOK, ctype: "text/html", body: "<html>login</html>"}
	ts := httptest.NewServer(sheet)
	defer ts.Close()

	src := newSource(ts.URL, 5*time.Minute, ts.Client(), time.Now)
	if got := src.Items(context.Background()); got != nil {
		t.Errorf("Items() on HTML = %#v, want nil", got)
	}

	sheet.set(http.StatusOK, "text/csv", "<html>login</html>")
	// Force a new attempt by using a different source.
	src2 := newSource(ts.URL, 5*time.Minute, ts.Client(), time.Now)
	if got := src2.Items(context.Background()); got != nil {
		t.Errorf("Items() on HTML body = %#v, want nil", got)
	}

	if got := New("", DefaultTTL).Items(context.Background()); got != nil {
		t.Errorf("Items() with empty URL = %#v, want nil", got)
	}
}
