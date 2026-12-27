package dailymessages

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	DefaultTTL     = 5 * time.Minute
	retryBackoff   = time.Minute
	fetchTimeout   = 5 * time.Second
	maxBodyBytes   = 1 << 20
	maxItems       = 1000
	maxMessageRune = 1000
)

var headerNames = map[string]bool{
	"mensaje":   true,
	"mensajes":  true,
	"mensagem":  true,
	"mensagens": true,
	"message":   true,
	"messages":  true,
	"texto":     true,
	"text":      true,
}

// Source loads daily messages from a public Google Sheets CSV and caches them
// in memory. On failures it keeps serving the last successful result.
type Source struct {
	url    string
	client *http.Client
	ttl    time.Duration
	now    func() time.Time

	mu          sync.Mutex
	items       []string
	fetchedAt   time.Time
	lastAttempt time.Time
}

// New builds a Source from either a CSV URL or a bare spreadsheet ID.
func New(raw string, ttl time.Duration) *Source {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return newSource(raw, ttl, &http.Client{}, time.Now)
}

func newSource(raw string, ttl time.Duration, client *http.Client, now func() time.Time) *Source {
	return &Source{
		url:    normalizeURL(raw),
		client: client,
		ttl:    ttl,
		now:    now,
	}
}

func normalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Contains(raw, "://") {
		return raw
	}
	return "https://docs.google.com/spreadsheets/d/" + url.PathEscape(raw) + "/gviz/tq?tqx=out:csv&gid=0"
}

// Items returns the cached messages, refreshing them when the TTL expires.
// It returns nil when no message has ever been fetched successfully.
func (s *Source) Items(ctx context.Context) []string {
	if s == nil || s.url == "" {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	if !s.fetchedAt.IsZero() && now.Sub(s.fetchedAt) < s.ttl {
		return s.items
	}
	if !s.lastAttempt.IsZero() && now.Sub(s.lastAttempt) < retryBackoff {
		return s.items
	}

	s.lastAttempt = now
	items, err := s.fetch(ctx)
	if err != nil {
		if ctx.Err() != nil {
			// Request was cancelled before we could even try; allow the next
			// request to retry immediately.
			s.lastAttempt = time.Time{}
		}
		slog.Warn("fetch daily messages", "error", err)
		return s.items
	}

	s.items = items
	s.fetchedAt = now
	return s.items
}

func (s *Source) fetch(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request sheet: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		return nil, errors.New("got HTML instead of CSV (check that the sheet is readable by anyone with the link)")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read sheet: %w", err)
	}
	if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) {
		return nil, errors.New("got HTML instead of CSV (check that the sheet is readable by anyone with the link)")
	}

	return parseMessages(bytes.NewReader(body))
}

func parseMessages(r io.Reader) ([]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv: %w", err)
	}

	column, start := 0, 0
	for i, row := range rows {
		if isBlankRow(row) {
			continue
		}
		if idx, ok := headerColumn(row); ok {
			column = idx
			start = i + 1
		} else {
			start = i
		}
		break
	}

	items := make([]string, 0, len(rows))
	for _, row := range rows[start:] {
		if column >= len(row) {
			continue
		}
		message := strings.TrimSpace(row[column])
		if message == "" {
			continue
		}
		items = append(items, truncateRunes(message, maxMessageRune))
		if len(items) >= maxItems {
			break
		}
	}
	if len(items) == 0 {
		return nil, errors.New("no messages found")
	}
	return items, nil
}

func isBlankRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func headerColumn(row []string) (int, bool) {
	for i, cell := range row {
		name := strings.ToLower(strings.TrimSpace(cell))
		if headerNames[name] {
			return i, true
		}
	}
	return 0, false
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
