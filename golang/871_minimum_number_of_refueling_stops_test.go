package leetcode

import "testing"

func TestMinRefuelStopsExamples(t *testing.T) {
	if got := minRefuelStops(1, 1, nil); got != 0 {
		t.Fatalf("minRefuelStops() = %d, want 0", got)
	}
	if got := minRefuelStops(100, 1, [][]int{{10, 100}}); got != -1 {
		t.Fatalf("minRefuelStops() = %d, want -1", got)
	}
	stations := [][]int{{10, 60}, {20, 30}, {30, 30}, {60, 40}}
	if got := minRefuelStops(100, 10, stations); got != 2 {
		t.Fatalf("minRefuelStops() = %d, want 2", got)
	}
}
