package leetcode

import "testing"

func TestArraysIntersectionExamples(t *testing.T) {
	got := arraysIntersection([]int{1, 2, 3, 4, 5}, []int{1, 2, 5, 7, 9}, []int{1, 3, 4, 5, 8})
	if !sameInts(got, []int{1, 5}) {
		t.Fatalf("arraysIntersection() = %v, want [1 5]", got)
	}
	got = arraysIntersection([]int{197, 418, 523, 876, 1356}, []int{501, 880, 1593, 1710, 1870}, []int{521, 682, 1337, 1395, 1764})
	if len(got) != 0 {
		t.Fatalf("arraysIntersection() = %v, want none", got)
	}
}
