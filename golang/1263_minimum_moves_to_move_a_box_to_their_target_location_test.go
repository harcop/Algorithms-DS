package leetcode

import "testing"

func boxGrid(rows []string) [][]byte {
	grid := make([][]byte, len(rows))
	for i, row := range rows {
		grid[i] = []byte(row)
	}
	return grid
}

func TestMinPushBoxExamples(t *testing.T) {
	first := boxGrid([]string{"######", "#T####", "#..B.#", "#.##.#", "#...S#", "######"})
	if got := minPushBox(first); got != 3 {
		t.Fatalf("minPushBox() = %d, want 3", got)
	}
	second := boxGrid([]string{"######", "#T####", "#..B.#", "####.#", "#...S#", "######"})
	if got := minPushBox(second); got != -1 {
		t.Fatalf("minPushBox() = %d, want -1", got)
	}
	third := boxGrid([]string{"######", "#T..##", "#.#B.#", "#....#", "#...S#", "######"})
	if got := minPushBox(third); got != 5 {
		t.Fatalf("minPushBox() = %d, want 5", got)
	}
}
