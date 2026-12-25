package leetcode

// LeetCode #1138 - Alphabet Board Path
//
// Each letter is reached by moving left and up before right and down, so the walk never leaves the board at z.
func alphabetBoardPath(target string) string {
	row, col := 0, 0
	path := make([]byte, 0, len(target)*6)
	for i := 0; i < len(target); i++ {
		index := int(target[i] - 'a')
		nextRow, nextCol := index/5, index%5
		for col > nextCol {
			col--
			path = append(path, 'L')
		}
		for row > nextRow {
			row--
			path = append(path, 'U')
		}
		for col < nextCol {
			col++
			path = append(path, 'R')
		}
		for row < nextRow {
			row++
			path = append(path, 'D')
		}
		path = append(path, '!')
	}
	return string(path)
}
