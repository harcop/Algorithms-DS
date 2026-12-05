package leetcode

import "testing"

func TestAmbiguousCoordinatesExamples(t *testing.T) {
	got := ambiguousCoordinates("(123)")
	want := []string{"(1, 23)", "(12, 3)", "(1.2, 3)", "(1, 2.3)"}
	if !sameStrings(got, want) {
		t.Fatalf("ambiguousCoordinates() = %v, want %v", got, want)
	}
	got = ambiguousCoordinates("(00011)")
	want = []string{"(0.001, 1)", "(0, 0.011)"}
	if !sameStrings(got, want) {
		t.Fatalf("ambiguousCoordinates() = %v, want %v", got, want)
	}
	got = ambiguousCoordinates("(100)")
	want = []string{"(10, 0)"}
	if !sameStrings(got, want) {
		t.Fatalf("ambiguousCoordinates() = %v, want %v", got, want)
	}
}
