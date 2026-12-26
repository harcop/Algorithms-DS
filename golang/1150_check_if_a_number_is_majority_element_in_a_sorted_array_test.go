package leetcode

import "testing"

func TestIsMajorityElementExamples(t *testing.T) {
	if !isMajorityElement([]int{2, 4, 5, 5, 5, 5, 5, 6, 6}, 5) {
		t.Fatal("isMajorityElement() = false, want true")
	}
	if isMajorityElement([]int{10, 100, 101, 101}, 101) {
		t.Fatal("isMajorityElement() = true, want false")
	}
}
