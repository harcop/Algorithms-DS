package leetcode

import "testing"

func TestCriticalConnectionsExamples(t *testing.T) {
	got := criticalConnections(4, [][]int{{0, 1}, {1, 2}, {2, 0}, {1, 3}})
	if !sameRows(got, [][]int{{1, 3}}) {
		t.Fatalf("criticalConnections() = %v, want [[1 3]]", got)
	}
	got = criticalConnections(2, [][]int{{0, 1}})
	if !sameRows(got, [][]int{{0, 1}}) {
		t.Fatalf("criticalConnections() = %v, want [[0 1]]", got)
	}
}
