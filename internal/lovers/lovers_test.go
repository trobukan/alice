package lovers

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestLoversSpan(t *testing.T) {
	cases := []struct {
		name string
		l    Lovers
		want string
	}{
		{"same day", Lovers{0, 0, 0}, "0 días"},
		{"days only", Lovers{0, 0, 1}, "1 día"},
		{"months and days", Lovers{0, 3, 28}, "3 meses y 28 días"},
		{"one month", Lovers{0, 1, 0}, "1 mes"},
		{"one year", Lovers{1, 0, 0}, "1 año"},
		{"all parts", Lovers{2, 1, 5}, "2 años, 1 mes y 5 días"},
		{"skip zero months", Lovers{1, 0, 2}, "1 año y 2 días"},
	}

	for _, tc := range cases {
		if got := tc.l.Span(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSince(t *testing.T) {
	start := time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		now  time.Time
		want Lovers
	}{
		{"same day", time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC), Lovers{0, 0, 0}},
		{"day before next month", time.Date(2026, time.September, 26, 0, 0, 0, 0, time.UTC), Lovers{0, 0, 30}},
		{"first month", time.Date(2026, time.September, 27, 0, 0, 0, 0, time.UTC), Lovers{0, 1, 0}},
		{"christmas 2026", time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC), Lovers{0, 3, 26}},
		{"one year", time.Date(2027, time.August, 27, 0, 0, 0, 0, time.UTC), Lovers{1, 0, 0}},
		{"day before one year", time.Date(2027, time.August, 26, 0, 0, 0, 0, time.UTC), Lovers{0, 11, 30}},
		{"before start", time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC), Lovers{0, 0, 0}},
	}

	for _, tc := range cases {
		if got := Since(start, tc.now, time.UTC); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestClock(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, time.August, 27, 0, 0, 0, 0, loc)
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{
			name: "before start",
			now:  time.Date(2026, time.August, 26, 23, 59, 59, 0, loc),
			want: "00:00:00",
		},
		{
			name: "start midnight",
			now:  time.Date(2026, time.August, 27, 0, 0, 0, 0, loc),
			want: "00:00:00",
		},
		{
			name: "local time from UTC",
			now:  time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC),
			want: "09:00:00",
		},
		{
			name: "late evening local is still previous day in UTC",
			now:  time.Date(2026, time.December, 24, 2, 30, 15, 0, time.UTC),
			want: "23:30:15",
		},
	}

	for _, tc := range cases {
		if got := Clock(start, tc.now, loc); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSinceUsesLocationCalendarDate(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, time.August, 27, 0, 0, 0, 0, loc)

	cases := []struct {
		name string
		now  time.Time
		want Lovers
	}{
		{
			name: "late evening local is still previous day in UTC",
			now:  time.Date(2026, time.August, 28, 2, 0, 0, 0, time.UTC),
			want: Lovers{0, 0, 0},
		},
		{
			name: "after local midnight",
			now:  time.Date(2026, time.August, 28, 4, 30, 0, 0, time.UTC),
			want: Lovers{0, 0, 1},
		},
		{
			name: "summer time offset",
			now:  time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC),
			want: Lovers{0, 3, 26},
		},
	}

	for _, tc := range cases {
		if got := Since(start, tc.now, loc); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
