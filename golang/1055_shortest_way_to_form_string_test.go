package leetcode

import "testing"

func TestShortestWayExamples(t *testing.T) {
	if got := shortestWay("abc", "abcbc"); got != 2 {
		t.Fatalf("shortestWay() = %d, want 2", got)
	}
	if got := shortestWay("abc", "acdbc"); got != -1 {
		t.Fatalf("shortestWay() = %d, want -1", got)
	}
	if got := shortestWay("xyz", "xzyxz"); got != 3 {
		t.Fatalf("shortestWay() = %d, want 3", got)
	}
}
