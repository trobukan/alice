package lovers

import (
	"testing"
	"time"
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

func TestYearsMonthsDaysSince(t *testing.T) {
	start := time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		now    time.Time
		years  int
		months int
		days   int
	}{
		{"same day", time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC), 0, 0, 0},
		{"day before next month", time.Date(2026, time.September, 26, 0, 0, 0, 0, time.UTC), 0, 0, 30},
		{"first month", time.Date(2026, time.September, 27, 0, 0, 0, 0, time.UTC), 0, 1, 0},
		{"christmas 2026", time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC), 0, 3, 26},
		{"one year", time.Date(2027, time.August, 27, 0, 0, 0, 0, time.UTC), 1, 0, 0},
		{"day before one year", time.Date(2027, time.August, 26, 0, 0, 0, 0, time.UTC), 0, 11, 30},
		{"before start", time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC), 0, 0, 0},
	}

	for _, tc := range cases {
		years, months, days := YearsMonthsDaysSince(start, tc.now)
		if years != tc.years || months != tc.months || days != tc.days {
			t.Errorf("%s: got %d years, %d months, %d days; want %d years, %d months, %d days", tc.name, years, months, days, tc.years, tc.months, tc.days)
		}
	}
}
