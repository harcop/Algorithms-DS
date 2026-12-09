package leetcode

import "testing"

func TestReorderedPowerOf2Examples(t *testing.T) {
	if !reorderedPowerOf2(1) {
		t.Fatalf("reorderedPowerOf2() = false, want true")
	}
	if reorderedPowerOf2(10) {
		t.Fatalf("reorderedPowerOf2() = true, want false")
	}
	if !reorderedPowerOf2(46) {
		t.Fatalf("reorderedPowerOf2() = false, want true")
	}
}
