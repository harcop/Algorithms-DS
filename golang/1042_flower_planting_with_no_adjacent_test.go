package leetcode

import "testing"

func TestGardenNoAdjExamples(t *testing.T) {
	paths := [][]int{{1, 2}, {2, 3}, {3, 1}}
	if got := gardenNoAdj(3, paths); !validGardenFlowers(3, paths, got) {
		t.Fatalf("gardenNoAdj() = %v, want a valid planting", got)
	}
	paths = [][]int{{1, 2}, {3, 4}}
	if got := gardenNoAdj(4, paths); !validGardenFlowers(4, paths, got) {
		t.Fatalf("gardenNoAdj() = %v, want a valid planting", got)
	}
	paths = [][]int{{1, 2}, {2, 3}, {3, 4}, {4, 1}, {1, 3}, {2, 4}}
	if got := gardenNoAdj(4, paths); !validGardenFlowers(4, paths, got) {
		t.Fatalf("gardenNoAdj() = %v, want a valid planting", got)
	}
}

func validGardenFlowers(n int, paths [][]int, flowers []int) bool {
	if len(flowers) != n {
		return false
	}
	for _, color := range flowers {
		if color < 1 || color > 4 {
			return false
		}
	}
	for _, path := range paths {
		if flowers[path[0]-1] == flowers[path[1]-1] {
			return false
		}
	}
	return true
}
