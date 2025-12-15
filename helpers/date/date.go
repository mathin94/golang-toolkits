package date

import (
	"time"
)

// Common date formats
const (
	FormatDate     = "2006-01-02"
	FormatDateTime = "2006-01-02 15:04:05"
	FormatISO8601  = "2006-01-02T15:04:05Z07:00"
	FormatUS       = "01/02/2006"
	FormatEU       = "02/01/2006"
)

// Now returns the current time
func Now() time.Time {
	return time.Now()
}

// Today returns today's date at midnight
func Today() time.Time {
	return BeginningOfDay(time.Now())
}

// Yesterday returns yesterday's date at midnight
func Yesterday() time.Time {
	return BeginningOfDay(time.Now().AddDate(0, 0, -1))
}

// Tomorrow returns tomorrow's date at midnight
func Tomorrow() time.Time {
	return BeginningOfDay(time.Now().AddDate(0, 0, 1))
}

// BeginningOfDay returns the beginning of the day (00:00:00)
func BeginningOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day (23:59:59)
func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// BeginningOfMonth returns the first day of the month at midnight
func BeginningOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth returns the last day of the month at 23:59:59
func EndOfMonth(t time.Time) time.Time {
	return BeginningOfMonth(t).AddDate(0, 1, 0).Add(-time.Second)
}

// BeginningOfWeek returns the first day of the week (Monday) at midnight
func BeginningOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday
	}
	return BeginningOfDay(t.AddDate(0, 0, -weekday+1))
}

// EndOfWeek returns the last day of the week (Sunday) at 23:59:59
func EndOfWeek(t time.Time) time.Time {
	return EndOfDay(BeginningOfWeek(t).AddDate(0, 0, 6))
}

// AddDays adds days to a date
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddMonths adds months to a date
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// AddYears adds years to a date
func AddYears(t time.Time, years int) time.Time {
	return t.AddDate(years, 0, 0)
}

// DiffDays calculates the number of days between two dates
func DiffDays(start, end time.Time) int {
	duration := end.Sub(start)
	return int(duration.Hours() / 24)
}

// DiffHours calculates the number of hours between two dates
func DiffHours(start, end time.Time) int {
	duration := end.Sub(start)
	return int(duration.Hours())
}

// DiffMinutes calculates the number of minutes between two dates
func DiffMinutes(start, end time.Time) int {
	duration := end.Sub(start)
	return int(duration.Minutes())
}

// IsToday checks if a date is today
func IsToday(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}

// IsYesterday checks if a date is yesterday
func IsYesterday(t time.Time) bool {
	yesterday := time.Now().AddDate(0, 0, -1)
	return t.Year() == yesterday.Year() && t.Month() == yesterday.Month() && t.Day() == yesterday.Day()
}

// IsTomorrow checks if a date is tomorrow
func IsTomorrow(t time.Time) bool {
	tomorrow := time.Now().AddDate(0, 0, 1)
	return t.Year() == tomorrow.Year() && t.Month() == tomorrow.Month() && t.Day() == tomorrow.Day()
}

// IsWeekend checks if a date falls on a weekend
func IsWeekend(t time.Time) bool {
	weekday := t.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// IsWeekday checks if a date falls on a weekday
func IsWeekday(t time.Time) bool {
	return !IsWeekend(t)
}

// IsBefore checks if a date is before another date
func IsBefore(t1, t2 time.Time) bool {
	return t1.Before(t2)
}

// IsAfter checks if a date is after another date
func IsAfter(t1, t2 time.Time) bool {
	return t1.After(t2)
}

// IsBetween checks if a date is between two dates (inclusive)
func IsBetween(t, start, end time.Time) bool {
	return (t.Equal(start) || t.After(start)) && (t.Equal(end) || t.Before(end))
}

// Format formats a time with the given format string
//
// Example:
//
//	result := date.Format(time.Now(), date.FormatDate) // "2024-01-01"
func Format(t time.Time, format string) string {
	return t.Format(format)
}

// Parse parses a string into a time.Time using the given format
//
// Example:
//
//	t, err := date.Parse("2024-01-01", date.FormatDate)
func Parse(value, format string) (time.Time, error) {
	return time.Parse(format, value)
}

// ParseOrNow parses a string or returns current time on error
func ParseOrNow(value, format string) time.Time {
	t, err := time.Parse(format, value)
	if err != nil {
		return time.Now()
	}
	return t
}

// ToUnix converts a time to Unix timestamp (seconds)
func ToUnix(t time.Time) int64 {
	return t.Unix()
}

// FromUnix converts a Unix timestamp to time.Time
func FromUnix(timestamp int64) time.Time {
	return time.Unix(timestamp, 0)
}

// ToMillis converts a time to milliseconds since Unix epoch
func ToMillis(t time.Time) int64 {
	return t.UnixNano() / int64(time.Millisecond)
}

// FromMillis converts milliseconds since Unix epoch to time.Time
func FromMillis(millis int64) time.Time {
	return time.Unix(0, millis*int64(time.Millisecond))
}

// Age calculates age in years from a birthdate
func Age(birthdate time.Time) int {
	now := time.Now()
	age := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		age--
	}
	return age
}

// IsLeapYear checks if a year is a leap year
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// DaysInMonth returns the number of days in a month
func DaysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
