package leetcode

import "testing"

type mapSea struct {
	ships [][]int
	calls int
}

func (s *mapSea) HasShips(topRight, bottomLeft []int) bool {
	s.calls++
	for _, ship := range s.ships {
		if ship[0] >= bottomLeft[0] && ship[0] <= topRight[0] && ship[1] >= bottomLeft[1] && ship[1] <= topRight[1] {
			return true
		}
	}
	return false
}

func TestCountShipsExamples(t *testing.T) {
	sea := &mapSea{ships: [][]int{{1, 1}, {2, 2}, {3, 3}, {5, 5}}}
	if got := countShips(sea, []int{4, 4}, []int{0, 0}); got != 3 {
		t.Fatalf("countShips() = %d, want 3", got)
	}
	if sea.calls > 400 {
		t.Fatalf("HasShips called %d times, want at most 400", sea.calls)
	}
	sea = &mapSea{ships: [][]int{{1, 1}, {2, 2}, {3, 3}}}
	if got := countShips(sea, []int{1000, 1000}, []int{0, 0}); got != 3 {
		t.Fatalf("countShips() = %d, want 3", got)
	}
	if sea.calls > 400 {
		t.Fatalf("HasShips called %d times, want at most 400", sea.calls)
	}
}
