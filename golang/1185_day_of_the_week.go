package leetcode

import "time"

// LeetCode #1185 - Day of the Week
//
// The calendar date is built from the three values, and its weekday name is returned.
func dayOfTheWeek(day int, month int, year int) string {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Weekday().String()
}
