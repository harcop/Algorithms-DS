package leetcode

import "testing"

func TestDayOfTheWeekExamples(t *testing.T) {
	cases := []struct {
		day, month, year int
		want             string
	}{
		{31, 8, 2019, "Saturday"},
		{18, 7, 1999, "Sunday"},
		{15, 8, 1993, "Sunday"},
		{1, 1, 1971, "Friday"},
	}
	for _, c := range cases {
		if got := dayOfTheWeek(c.day, c.month, c.year); got != c.want {
			t.Fatalf("dayOfTheWeek(%d, %d, %d) = %q, want %q", c.day, c.month, c.year, got, c.want)
		}
	}
}
