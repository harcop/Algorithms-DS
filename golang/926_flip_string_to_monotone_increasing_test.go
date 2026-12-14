package leetcode

import "testing"

func TestMinFlipsMonoIncrExamples(t *testing.T) {
	if got := minFlipsMonoIncr("00110"); got != 1 {
		t.Fatalf("minFlipsMonoIncr() = %d, want 1", got)
	}
	if got := minFlipsMonoIncr("010110"); got != 2 {
		t.Fatalf("minFlipsMonoIncr() = %d, want 2", got)
	}
	if got := minFlipsMonoIncr("00011000"); got != 2 {
		t.Fatalf("minFlipsMonoIncr() = %d, want 2", got)
	}
}
