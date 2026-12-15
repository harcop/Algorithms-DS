package leetcode

import "testing"

func TestRegionsBySlashesExamples(t *testing.T) {
	if got := regionsBySlashes([]string{" /", "/ "}); got != 2 {
		t.Fatalf("regionsBySlashes() = %d, want 2", got)
	}
	if got := regionsBySlashes([]string{" /", "  "}); got != 1 {
		t.Fatalf("regionsBySlashes() = %d, want 1", got)
	}
	if got := regionsBySlashes([]string{"/\\", "\\/"}); got != 5 {
		t.Fatalf("regionsBySlashes() = %d, want 5", got)
	}
}
