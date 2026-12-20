package leetcode

import "testing"

func TestAllCellsDistOrderExamples(t *testing.T) {
	if !orderedByDistance(allCellsDistOrder(1, 2, 0, 0), 1, 2, 0, 0) {
		t.Fatal("allCellsDistOrder() did not order the 1 by 2 grid")
	}
	if !orderedByDistance(allCellsDistOrder(2, 2, 0, 1), 2, 2, 0, 1) {
		t.Fatal("allCellsDistOrder() did not order the 2 by 2 grid")
	}
	if !orderedByDistance(allCellsDistOrder(2, 3, 1, 2), 2, 3, 1, 2) {
		t.Fatal("allCellsDistOrder() did not order the 2 by 3 grid")
	}
}

func orderedByDistance(cells [][]int, rows int, cols int, rCenter int, cCenter int) bool {
	if len(cells) != rows*cols {
		return false
	}
	seen := map[[2]int]bool{}
	previous := -1
	for _, cell := range cells {
		if cell[0] < 0 || cell[1] < 0 || cell[0] >= rows || cell[1] >= cols {
			return false
		}
		key := [2]int{cell[0], cell[1]}
		if seen[key] {
			return false
		}
		seen[key] = true
		distance := absInt(cell[0]-rCenter) + absInt(cell[1]-cCenter)
		if distance < previous {
			return false
		}
		previous = distance
	}
	return true
}
