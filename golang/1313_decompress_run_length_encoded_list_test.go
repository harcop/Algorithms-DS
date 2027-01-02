package leetcode

import "testing"

func TestDecompressRLElistExamples(t *testing.T) {
	if got := decompressRLElist([]int{1, 2, 3, 4}); !sameInts(got, []int{2, 4, 4, 4}) {
		t.Fatalf("decompressRLElist() = %v, want [2 4 4 4]", got)
	}
	if got := decompressRLElist([]int{1, 1, 2, 3}); !sameInts(got, []int{1, 3, 3}) {
		t.Fatalf("decompressRLElist() = %v, want [1 3 3]", got)
	}
}
