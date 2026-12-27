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

// Clock returns the elapsed time since local midnight on now's calendar day,
// formatted as HH:MM:SS. Before start's local date it returns 00:00:00.
func Clock(start, now time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}

	startLocal := start.In(loc)
	nowLocal := now.In(loc)

	startDate := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, time.UTC)
	nowDate := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
	if nowDate.Before(startDate) {
		return "00:00:00"
	}

	return fmt.Sprintf("%02d:%02d:%02d", nowLocal.Hour(), nowLocal.Minute(), nowLocal.Second())
}

func Since(start, now time.Time, loc *time.Location) Lovers {
	if loc == nil {
		loc = time.UTC
	}

	startLocal := start.In(loc)
	nowLocal := now.In(loc)

	startDate := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, time.UTC)
	nowDate := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
	if nowDate.Before(startDate) {
		return Lovers{}
	}

	years := nowDate.Year() - startDate.Year()
	months := int(nowDate.Month()) - int(startDate.Month())
	if nowDate.Day() < startDate.Day() {
		months--
	}
	if months < 0 {
		years--
		months += 12
	}

	anchor := startDate.AddDate(years, months, 0)
	days := int(nowDate.Sub(anchor) / (24 * time.Hour))

	return Lovers{Years: years, Months: months, Days: days}
}
