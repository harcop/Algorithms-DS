package leetcode

import "testing"

func TestCanVisitAllRoomsExamples(t *testing.T) {
	if !canVisitAllRooms([][]int{{1}, {2}, {3}, {}}) {
		t.Fatalf("canVisitAllRooms() = false, want true")
	}
	if canVisitAllRooms([][]int{{1, 3}, {3, 0, 1}, {2}, {0}}) {
		t.Fatalf("canVisitAllRooms() = true, want false")
	}
}
