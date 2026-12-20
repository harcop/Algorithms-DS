package leetcode

import "testing"

func TestCamelMatchExamples(t *testing.T) {
	queries := []string{"FooBar", "FooBarTest", "FootBall", "FrameBuffer", "ForceFeedBack"}
	got := camelMatch(queries, "FB")
	if !sameBools(got, []bool{true, false, true, true, false}) {
		t.Fatalf("camelMatch(FB) = %v, want [true false true true false]", got)
	}
	got = camelMatch(queries, "FoBa")
	if !sameBools(got, []bool{true, false, true, false, false}) {
		t.Fatalf("camelMatch(FoBa) = %v, want [true false true false false]", got)
	}
	got = camelMatch(queries, "FoBaT")
	if !sameBools(got, []bool{false, true, false, false, false}) {
		t.Fatalf("camelMatch(FoBaT) = %v, want [false true false false false]", got)
	}
}
