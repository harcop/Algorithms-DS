package leetcode

import "testing"

func TestTwoCitySchedCostExamples(t *testing.T) {
	if got := twoCitySchedCost([][]int{{10, 20}, {30, 200}, {400, 50}, {30, 20}}); got != 110 {
		t.Fatalf("twoCitySchedCost() = %d, want 110", got)
	}
	if got := twoCitySchedCost([][]int{{259, 770}, {448, 54}, {926, 667}, {184, 139}, {840, 118}, {577, 469}}); got != 1859 {
		t.Fatalf("twoCitySchedCost() = %d, want 1859", got)
	}
}
