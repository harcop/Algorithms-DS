package leetcode

import "testing"

func TestAnagramMappingsExample(t *testing.T) {
	a := []int{12, 28, 46, 32, 50}
	b := []int{50, 12, 32, 46, 28}
	got := anagramMappings(a, b)
	want := []int{1, 4, 3, 2, 0}
	if !sameInts(got, want) {
		t.Fatalf("anagramMappings() = %v, want %v", got, want)
	}
	for i, index := range got {
		if a[i] != b[index] {
			t.Fatalf("anagramMappings()[%d] points at %d, want %d", i, b[index], a[i])
		}
	}
}
