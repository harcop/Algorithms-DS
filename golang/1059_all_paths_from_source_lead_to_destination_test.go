package leetcode

import "testing"

func TestLeadsToDestinationExamples(t *testing.T) {
	if leadsToDestination(3, [][]int{{0, 1}, {0, 2}}, 0, 2) {
		t.Fatal("leadsToDestination() = true, want false")
	}
	if leadsToDestination(4, [][]int{{0, 1}, {0, 3}, {1, 2}, {2, 1}}, 0, 3) {
		t.Fatal("leadsToDestination() = true, want false")
	}
	if !leadsToDestination(4, [][]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}}, 0, 3) {
		t.Fatal("leadsToDestination() = false, want true")
	}
	if leadsToDestination(2, [][]int{{0, 1}, {1, 1}}, 0, 1) {
		t.Fatal("leadsToDestination() = true, want false")
	}
}
