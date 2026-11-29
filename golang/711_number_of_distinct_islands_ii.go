package leetcode

import (
	"sort"
	"strconv"
	"strings"
)

// LeetCode #711 - Number of Distinct Islands II
//
// Eight turns and flips of an island are normalized, and the smallest signature is the shape's name.
func numDistinctIslands2(grid [][]int) int {
	shapes := map[string]struct{}{}
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == 0 {
				continue
			}
			var cells [][2]int
			var walk func(int, int)
			walk = func(r, c int) {
				if r < 0 || c < 0 || r >= len(grid) || c >= len(grid[0]) || grid[r][c] == 0 {
					return
				}
				grid[r][c] = 0
				cells = append(cells, [2]int{r, c})
				walk(r+1, c)
				walk(r-1, c)
				walk(r, c+1)
				walk(r, c-1)
			}
			walk(r, c)
			shapes[canonicalIsland(cells)] = struct{}{}
		}
	}
	return len(shapes)
}

func canonicalIsland(cells [][2]int) string {
	best := ""
	for _, turned := range islandTurns(cells) {
		minR, minC := turned[0][0], turned[0][1]
		for _, cell := range turned[1:] {
			minR = min(minR, cell[0])
			minC = min(minC, cell[1])
		}
		norm := make([][2]int, len(turned))
		for i, cell := range turned {
			norm[i] = [2]int{cell[0] - minR, cell[1] - minC}
		}
		sort.Slice(norm, func(i, j int) bool {
			if norm[i][0] == norm[j][0] {
				return norm[i][1] < norm[j][1]
			}
			return norm[i][0] < norm[j][0]
		})
		var b strings.Builder
		for _, cell := range norm {
			b.WriteString(strconv.Itoa(cell[0]))
			b.WriteByte(',')
			b.WriteString(strconv.Itoa(cell[1]))
			b.WriteByte(';')
		}
		key := b.String()
		if best == "" || key < best {
			best = key
		}
	}
	return best
}

func islandTurns(cells [][2]int) [][][2]int {
	turns := make([][][2]int, 8)
	for t := range turns {
		turns[t] = make([][2]int, len(cells))
	}
	for i, cell := range cells {
		r, c := cell[0], cell[1]
		forms := [][2]int{{r, c}, {r, -c}, {-r, c}, {-r, -c}, {c, r}, {c, -r}, {-c, r}, {-c, -r}}
		for t, form := range forms {
			turns[t][i] = form
		}
	}
	return turns
}
