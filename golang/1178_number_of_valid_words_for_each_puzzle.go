package leetcode

// LeetCode #1178 - Number of Valid Words for Each Puzzle
//
// Each word is stored by its letter mask, and a puzzle counts the subsets of its letters that also contain the first letter.
func findNumOfValidWords(words []string, puzzles []string) []int {
	frequency := map[int]int{}
	for _, word := range words {
		frequency[letterMask(word)]++
	}
	answer := make([]int, len(puzzles))
	for i, puzzle := range puzzles {
		first := 1 << (puzzle[0] - 'a')
		mask := letterMask(puzzle)
		subset := mask
		for subset > 0 {
			if subset&first != 0 {
				answer[i] += frequency[subset]
			}
			subset = (subset - 1) & mask
		}
	}
	return answer
}

func letterMask(word string) int {
	mask := 0
	for i := 0; i < len(word); i++ {
		mask |= 1 << (word[i] - 'a')
	}
	return mask
}
