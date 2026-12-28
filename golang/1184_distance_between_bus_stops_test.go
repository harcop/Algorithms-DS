package leetcode

import "testing"

func TestDistanceBetweenBusStopsExamples(t *testing.T) {
	distance := []int{1, 2, 3, 4}
	for _, c := range [][3]int{{0, 1, 1}, {0, 2, 3}, {0, 3, 4}, {3, 0, 4}} {
		if got := distanceBetweenBusStops(distance, c[0], c[1]); got != c[2] {
			t.Fatalf("distanceBetweenBusStops(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}
