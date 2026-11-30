package leetcode

import "testing"

func TestOpenLockExamples(t *testing.T) {
	deadends := []string{"0201", "0101", "0102", "1212", "2002"}
	if got := openLock(deadends, "0202"); got != 6 {
		t.Fatalf("openLock() = %d, want 6", got)
	}
	if got := openLock([]string{"8888"}, "0009"); got != 1 {
		t.Fatalf("openLock() = %d, want 1", got)
	}
	walled := []string{"8887", "8889", "8878", "8898", "8788", "8988", "7888", "9888"}
	if got := openLock(walled, "8888"); got != -1 {
		t.Fatalf("openLock() = %d, want -1", got)
	}
}
