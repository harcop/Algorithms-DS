package leetcode

import "testing"

func TestMinInsertionsExamples(t *testing.T) {
	if got := minInsertions("zzazz"); got != 0 {
		t.Fatalf("minInsertions() = %d, want 0", got)
	}
	if got := minInsertions("mbadm"); got != 2 {
		t.Fatalf("minInsertions() = %d, want 2", got)
	}
	if got := minInsertions("leetcode"); got != 5 {
		t.Fatalf("minInsertions() = %d, want 5", got)
	}
}
