// Package timex provides time utility functions.
package timex

import (
	"fmt"
	"time"
)

// Utils provides time utility functions.
type Utils struct{}

// Now returns the current UTC time.
func (Utils) Now() time.Time {
	return time.Now().UTC()
}

// NowLocal returns the current local time.
func (Utils) NowLocal() time.Time {
	return time.Now()
}

// StartOfDay returns the start of the day (00:00:00).
func (Utils) StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day (23:59:59.999999999).
func (Utils) EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// StartOfWeek returns the start of the week (Monday 00:00:00).
func (Utils) StartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return Utils{}.StartOfDay(t.AddDate(0, 0, -(weekday - 1)))
}

// EndOfWeek returns the end of the week (Sunday 23:59:59).
func (Utils) EndOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return Utils{}.EndOfDay(t.AddDate(0, 0, 7-weekday))
}

// StartOfMonth returns the start of the month (1st 00:00:00).
func (Utils) StartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth returns the end of the month (last day 23:59:59).
func (Utils) EndOfMonth(t time.Time) time.Time {
	return Utils{}.StartOfMonth(t).AddDate(0, 1, 0).Add(-time.Nanosecond)
}

// StartOfYear returns the start of the year (Jan 1st 00:00:00).
func (Utils) StartOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
}

// EndOfYear returns the end of the year (Dec 31st 23:59:59).
func (Utils) EndOfYear(t time.Time) time.Time {
	return time.Date(t.Year(), 12, 31, 23, 59, 59, 999999999, t.Location())
}

// AddBusinessDays adds business days (skips weekends).
func (Utils) AddBusinessDays(t time.Time, days int) time.Time {
	direction := 1
	if days < 0 {
		direction = -1
		days = -days
	}

	for days > 0 {
		t = t.AddDate(0, 0, direction)
		if t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
			days--
		}
	}
	return t
}

// IsWeekend returns true if the date is a weekend.
func (Utils) IsWeekend(t time.Time) bool {
	return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
}

// IsWeekday returns true if the date is a weekday.
func (Utils) IsWeekday(t time.Time) bool {
	return !Utils{}.IsWeekend(t)
}

// Format formats a time with the given layout.
func (Utils) Format(t time.Time, layout string) string {
	return t.Format(layout)
}

// Parse parses a time string with the given layout.
func (Utils) Parse(value, layout string) (time.Time, error) {
	return time.Parse(layout, value)
}

// ParseInLocation parses a time string with the given layout and location.
func (Utils) ParseInLocation(value, layout string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(layout, value, loc)
}

// DaysBetween returns the number of days between two times.
func (Utils) DaysBetween(t1, t2 time.Time) int {
	t1 = Utils{}.StartOfDay(t1)
	t2 = Utils{}.StartOfDay(t2)
	return int(t2.Sub(t1).Hours() / 24)
}

// HoursBetween returns the number of hours between two times.
func (Utils) HoursBetween(t1, t2 time.Time) float64 {
	return t2.Sub(t1).Hours()
}

// MinutesBetween returns the number of minutes between two times.
func (Utils) MinutesBetween(t1, t2 time.Time) float64 {
	return t2.Sub(t1).Minutes()
}

// HumanDuration returns a human-readable duration string.
func (Utils) HumanDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%d hours", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days < 30 {
		return fmt.Sprintf("%d days", days)
	}
	if days < 365 {
		return fmt.Sprintf("%d months", days/30)
	}
	return fmt.Sprintf("%d years", days/365)
}

// HumanSince returns a human-readable "time ago" string.
func (Utils) HumanSince(t time.Time) string {
	return Utils{}.HumanDuration(time.Since(t)) + " ago"
}

// HumanUntil returns a human-readable "time until" string.
func (Utils) HumanUntil(t time.Time) string {
	return "in " + Utils{}.HumanDuration(time.Until(t))
}

// Timezone returns a time.Location for the given timezone.
func (Utils) Timezone(name string) (*time.Location, error) {
	return time.LoadLocation(name)
}

// InTimezone converts a time to the given timezone.
func (Utils) InTimezone(t time.Time, name string) (time.Time, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return t, err
	}
	return t.In(loc), nil
}

// Unix returns a time from Unix timestamp.
func (Utils) Unix(sec int64) time.Time {
	return time.Unix(sec, 0)
}

// UnixMilli returns a time from Unix milliseconds timestamp.
func (Utils) UnixMilli(msec int64) time.Time {
	return time.UnixMilli(msec)
}

// ToUnix converts a time to Unix timestamp.
func (Utils) ToUnix(t time.Time) int64 {
	return t.Unix()
}

// ToUnixMilli converts a time to Unix milliseconds timestamp.
func (Utils) ToUnixMilli(t time.Time) int64 {
	return t.UnixMilli()
}

// IsBefore returns true if t1 is before t2.
func (Utils) IsBefore(t1, t2 time.Time) bool {
	return t1.Before(t2)
}

// IsAfter returns true if t1 is after t2.
func (Utils) IsAfter(t1, t2 time.Time) bool {
	return t1.After(t2)
}

// IsBetween returns true if t is between start and end.
func (Utils) IsBetween(t, start, end time.Time) bool {
	return (t.Equal(start) || t.After(start)) && (t.Equal(end) || t.Before(end))
}

// IsSameDay returns true if t1 and t2 are on the same day.
func (Utils) IsSameDay(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month() && t1.Day() == t2.Day()
}

// Common time format layouts.
const (
	LayoutDate         = "2006-01-02"
	LayoutDateTime     = "2006-01-02 15:04:05"
	LayoutDateTimeT    = "2006-01-02T15:04:05"
	LayoutRFC3339      = time.RFC3339
	LayoutRFC3339Nano  = time.RFC3339Nano
	LayoutTime         = "15:04:05"
	LayoutTimeShort    = "15:04"
	LayoutDateUS       = "01/02/2006"
	LayoutDateEU       = "02/01/2006"
	LayoutDateTimeFull = "Monday, January 2, 2006 15:04:05"
)
