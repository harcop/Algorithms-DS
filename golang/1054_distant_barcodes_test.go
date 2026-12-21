package leetcode

import "testing"

func TestRearrangeBarcodesExamples(t *testing.T) {
	if got := rearrangeBarcodes([]int{1, 1, 1, 2, 2, 2}); !spreadBarcodes(got, []int{1, 1, 1, 2, 2, 2}) {
		t.Fatalf("rearrangeBarcodes() = %v, want a valid arrangement", got)
	}
	if got := rearrangeBarcodes([]int{1, 1, 1, 1, 2, 2, 3, 3}); !spreadBarcodes(got, []int{1, 1, 1, 1, 2, 2, 3, 3}) {
		t.Fatalf("rearrangeBarcodes() = %v, want a valid arrangement", got)
	}
}

func spreadBarcodes(got, original []int) bool {
	if len(got) != len(original) {
		return false
	}
	count := map[int]int{}
	for _, code := range original {
		count[code]++
	}
	for i, code := range got {
		if i > 0 && got[i-1] == code {
			return false
		}
		count[code]--
	}
	for _, leftover := range count {
		if leftover != 0 {
			return false
		}
	}
	return true
}
