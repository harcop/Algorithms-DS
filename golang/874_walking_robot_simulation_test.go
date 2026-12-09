package leetcode

import "testing"

func TestRobotSimExamples(t *testing.T) {
	if got := robotSim([]int{4, -1, 3}, nil); got != 25 {
		t.Fatalf("robotSim() = %d, want 25", got)
	}
	if got := robotSim([]int{4, -1, 4, -2, 4}, [][]int{{2, 4}}); got != 65 {
		t.Fatalf("robotSim() = %d, want 65", got)
	}
	if got := robotSim([]int{6, -1, -1, 6}, nil); got != 36 {
		t.Fatalf("robotSim() = %d, want 36", got)
	}
}
