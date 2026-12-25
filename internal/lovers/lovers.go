package lovers

import (
	"fmt"
	"strings"
	"time"
)

type Lovers struct {
	Years  int
	Months int
	Days   int
}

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

var LoveStart = time.Date(2026, time.August, 27, 0, 0, 0, 0, time.UTC)

func YearsMonthsDaysSince(start, now time.Time) (int, int, int) {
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
