package leetcode

import "testing"

func TestAlphabetBoardPathExamples(t *testing.T) {
	if got := alphabetBoardPath("leet"); !followAlphabetBoard(got, "leet") {
		t.Fatalf("alphabetBoardPath() = %q, want a path that spells leet", got)
	}
	if got := alphabetBoardPath("code"); !followAlphabetBoard(got, "code") {
		t.Fatalf("alphabetBoardPath() = %q, want a path that spells code", got)
	}
	if got := alphabetBoardPath("zdz"); !followAlphabetBoard(got, "zdz") {
		t.Fatalf("alphabetBoardPath() = %q, want a path that spells zdz", got)
	}
}

func followAlphabetBoard(path string, target string) bool {
	if len(path) != alphabetBoardMoves(target) {
		return false
	}
	row, col, next := 0, 0, 0
	built := make([]byte, 0, len(target))
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case 'U':
			row--
		case 'D':
			row++
		case 'L':
			col--
		case 'R':
			col++
		case '!':
			if next >= len(target) || alphabetBoardLetter(row, col) != target[next] {
				return false
			}
			built = append(built, target[next])
			next++
		default:
			return false
		}
		if row < 0 || col < 0 || col > 4 || row > 5 || (row == 5 && col != 0) {
			return false
		}
	}
	return string(built) == target
}

func alphabetBoardLetter(row int, col int) byte {
	if row == 5 {
		return 'z'
	}
	return byte('a' + row*5 + col)
}

func alphabetBoardMoves(target string) int {
	row, col, moves := 0, 0, len(target)
	for i := 0; i < len(target); i++ {
		index := int(target[i] - 'a')
		nextRow, nextCol := index/5, index%5
		down, across := nextRow-row, nextCol-col
		if down < 0 {
			down = -down
		}
		if across < 0 {
			across = -across
		}
		moves += down + across
		row, col = nextRow, nextCol
	}
	return moves
}
