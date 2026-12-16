package sim

import "fmt"

// Time is game time in seconds since the game start epoch.
type Time int64

// Calendar units. Months are 30 days and years 360 days, for simple arithmetic.
const (
	Second Time = 1
	Minute      = 60 * Second
	Hour        = 60 * Minute
	Day         = 24 * Hour
	Month       = 30 * Day
	Year        = 12 * Month
)

// Date is a calendar date. Year, Month and Day count from 1; Hour and Minute from 0.
type Date struct {
	Year, Month, Day, Hour, Minute int
}

// Date converts t to a calendar date. t must not be negative.
func (t Time) Date() Date {
	return Date{
		Year:   int(t/Year) + 1,
		Month:  int(t%Year/Month) + 1,
		Day:    int(t%Month/Day) + 1,
		Hour:   int(t % Day / Hour),
		Minute: int(t % Hour / Minute),
	}
}

// String formats t as "Y1 M01 D01 00:00", the one display format for dates.
func (t Time) String() string {
	d := t.Date()
	return fmt.Sprintf("Y%d M%02d D%02d %02d:%02d", d.Year, d.Month, d.Day, d.Hour, d.Minute)
}

// IsDayStart reports whether t is the first moment of a day.
func (t Time) IsDayStart() bool { return t%Day == 0 }

// IsMonthStart reports whether t is the first moment of a month.
func (t Time) IsMonthStart() bool { return t%Month == 0 }
