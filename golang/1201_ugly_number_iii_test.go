package leetcode

import "testing"

func TestNthUglyNumberIIIExamples(t *testing.T) {
	cases := [][5]int{{3, 2, 3, 5, 4}, {4, 2, 3, 4, 6}, {5, 2, 11, 13, 10}, {1000000000, 2, 217983653, 336916467, 1999999984}}
	for _, c := range cases {
		if got := nthUglyNumberIII(c[0], c[1], c[2], c[3]); got != c[4] {
			t.Fatalf("nthUglyNumberIII(%d, %d, %d, %d) = %d, want %d", c[0], c[1], c[2], c[3], got, c[4])
		}
	}
}
