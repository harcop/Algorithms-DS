package leetcode

import "testing"

func TestDieSimulatorExamples(t *testing.T) {
	cases := []struct {
		n       int
		rollMax []int
		want    int
	}{
		{2, []int{1, 1, 2, 2, 2, 3}, 34},
		{2, []int{1, 1, 1, 1, 1, 1}, 30},
		{3, []int{1, 1, 1, 2, 2, 3}, 181},
	}
	for _, c := range cases {
		if got := dieSimulator(c.n, c.rollMax); got != c.want {
			t.Fatalf("dieSimulator(%d, %v) = %d, want %d", c.n, c.rollMax, got, c.want)
		}
	}
}
