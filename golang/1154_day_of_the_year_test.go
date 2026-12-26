package leetcode

import "testing"

func TestDayOfYearExamples(t *testing.T) {
	if got := dayOfYear("2019-01-09"); got != 9 {
		t.Fatalf("dayOfYear() = %d, want 9", got)
	}
	if got := dayOfYear("2019-02-10"); got != 41 {
		t.Fatalf("dayOfYear() = %d, want 41", got)
	}
	if got := dayOfYear("2003-03-01"); got != 60 {
		t.Fatalf("dayOfYear() = %d, want 60", got)
	}
}
