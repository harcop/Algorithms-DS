package leetcode

import "testing"

func TestMinKnightMovesExamples(t *testing.T) {
	for _, c := range [][3]int{{2, 1, 1}, {5, 5, 4}, {-5, -5, 4}, {0, 0, 0}, {1, 1, 2}, {0, 1, 3}} {
		if got := minKnightMoves(c[0], c[1]); got != c[2] {
			t.Fatalf("minKnightMoves(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}
