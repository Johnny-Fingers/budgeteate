package domain

import (
	"fmt"
	"time"
)

// Month represents a validated calendar month in YYYY-MM format.
type Month string

// ParseMonth validates and normalizes a YYYY-MM string.
func ParseMonth(raw string) (Month, error) {
	if len(raw) != 7 || raw[4] != '-' {
		return "", ValidationErrorf("month %q must have format YYYY-MM", raw)
	}
	t, err := time.Parse("2006-01", raw)
	if err != nil {
		return "", ValidationErrorf("month %q is invalid", raw)
	}
	y := t.Year()
	if y < 2000 || y > 2100 {
		return "", ValidationErrorf("month %q year must be between 2000 and 2100", raw)
	}
	return Month(t.Format("2006-01")), nil
}

// CurrentMonth returns the YYYY-MM month for now in the given location.
func CurrentMonth(now time.Time, loc *time.Location) Month {
	if loc != nil {
		now = now.In(loc)
	}
	return Month(now.Format("2006-01"))
}

// ValidateDate validates a YYYY-MM-DD calendar date and returns its derived Month.
func ValidateDate(raw string) (string, Month, error) {
	if len(raw) != 10 {
		return "", "", ValidationErrorf("date %q must have format YYYY-MM-DD", raw)
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return "", "", ValidationErrorf("date %q is invalid", raw)
	}
	y := t.Year()
	if y < 2000 || y > 2100 {
		return "", "", ValidationErrorf("date %q year must be between 2000 and 2100", raw)
	}
	return t.Format("2006-01-02"), Month(t.Format("2006-01")), nil
}

// Prev returns the immediately preceding calendar month.
func (m Month) Prev() Month {
	t, err := time.Parse("2006-01", string(m))
	if err != nil {
		return ""
	}
	return Month(t.AddDate(0, -1, 0).Format("2006-01"))
}

// Next returns the immediately following calendar month.
func (m Month) Next() Month {
	t, err := time.Parse("2006-01", string(m))
	if err != nil {
		return ""
	}
	return Month(t.AddDate(0, 1, 0).Format("2006-01"))
}

// RangeEndingAt returns n consecutive months in ascending order ending at m.
func (m Month) RangeEndingAt(n int) ([]Month, error) {
	if n <= 0 {
		return nil, ValidationErrorf("month range count must be positive (got %d)", n)
	}
	t, err := time.Parse("2006-01", string(m))
	if err != nil {
		return nil, ValidationErrorf("invalid month %q", m)
	}
	out := make([]Month, n)
	start := t.AddDate(0, -(n - 1), 0)
	for i := 0; i < n; i++ {
		out[i] = Month(start.AddDate(0, i, 0).Format("2006-01"))
	}
	return out, nil
}

func (m Month) String() string {
	return string(m)
}

// YearMonth returns the numeric year and month (1..12) for a validated Month.
func (m Month) YearMonth() (int, int) {
	t, err := time.Parse("2006-01", string(m))
	if err != nil {
		return 0, 0
	}
	return t.Year(), int(t.Month())
}

// FormatDateToday returns today's YYYY-MM-DD in loc.
func FormatDateToday(now time.Time, loc *time.Location) string {
	if loc != nil {
		now = now.In(loc)
	}
	return fmt.Sprintf("%04d-%02d-%02d", now.Year(), now.Month(), now.Day())
}
