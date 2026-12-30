package leetcode

import "testing"

func TestTilingRectangleExamples(t *testing.T) {
	cases := [][3]int{{2, 3, 3}, {5, 8, 5}, {11, 13, 6}, {1, 1, 1}}
	for _, c := range cases {
		if got := tilingRectangle(c[0], c[1]); got != c[2] {
			t.Fatalf("tilingRectangle(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}
