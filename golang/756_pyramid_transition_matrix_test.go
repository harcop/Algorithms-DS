package leetcode

import "testing"

func TestPyramidTransitionExamples(t *testing.T) {
	if !pyramidTransition("BCD", []string{"BCC", "CDE", "CEA", "FFF"}) {
		t.Fatalf("pyramidTransition(BCD) = false, want true")
	}
	allowed := []string{"AAB", "AAC", "BCD", "BBE", "DEF"}
	if pyramidTransition("AAAA", allowed) {
		t.Fatalf("pyramidTransition(AAAA) = true, want false")
	}
}
