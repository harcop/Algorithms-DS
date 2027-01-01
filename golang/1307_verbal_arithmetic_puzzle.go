package leetcode

// LeetCode #1307 - Verbal Arithmetic Puzzle
//
// Each letter takes a unused digit, leading letters skip zero, and a full assignment is kept when the words sum to the result.
func isSolvable(words []string, result string) bool {
	letters := []byte{}
	seen := [26]bool{}
	leading := [26]bool{}
	collect := func(word string) {
		if len(word) > 1 {
			leading[word[0]-'A'] = true
		}
		for i := 0; i < len(word); i++ {
			index := word[i] - 'A'
			if seen[index] {
				continue
			}
			seen[index] = true
			letters = append(letters, word[i])
		}
	}
	for _, word := range words {
		if len(word) > len(result) {
			return false
		}
		collect(word)
	}
	collect(result)
	if len(letters) > 10 {
		return false
	}
	assign := [26]int{}
	for i := range assign {
		assign[i] = -1
	}
	used := [10]bool{}
	valueOf := func(word string) int {
		value := 0
		for i := 0; i < len(word); i++ {
			value = value*10 + assign[word[i]-'A']
		}
		return value
	}
	var search func(int) bool
	search = func(index int) bool {
		if index == len(letters) {
			sum := 0
			for _, word := range words {
				sum += valueOf(word)
			}
			return sum == valueOf(result)
		}
		letter := letters[index] - 'A'
		for digit := 0; digit <= 9; digit++ {
			if used[digit] || (digit == 0 && leading[letter]) {
				continue
			}
			used[digit] = true
			assign[letter] = digit
			if search(index + 1) {
				return true
			}
			used[digit] = false
			assign[letter] = -1
		}
		return false
	}
	return search(0)
}
