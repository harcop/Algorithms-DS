package leetcode

import "testing"

func TestIsRobotBoundedExamples(t *testing.T) {
	if !isRobotBounded("GGLLGG") {
		t.Fatal("isRobotBounded() = false, want true")
	}
	if isRobotBounded("GG") {
		t.Fatal("isRobotBounded() = true, want false")
	}
	if !isRobotBounded("GL") {
		t.Fatal("isRobotBounded() = false, want true")
	}
}
