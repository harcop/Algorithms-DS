package leetcode

import "testing"

func TestMirrorReflectionExamples(t *testing.T) {
	if got := mirrorReflection(2, 1); got != 2 {
		t.Fatalf("mirrorReflection() = %d, want 2", got)
	}
	if got := mirrorReflection(3, 1); got != 1 {
		t.Fatalf("mirrorReflection() = %d, want 1", got)
	}
	if got := mirrorReflection(3, 2); got != 0 {
		t.Fatalf("mirrorReflection() = %d, want 0", got)
	}
}
