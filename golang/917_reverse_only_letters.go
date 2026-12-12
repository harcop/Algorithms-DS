package leetcode

// LeetCode #917 - Reverse Only Letters
//
// Letters are swapped from the outside inward, and every other character stays where it is.
func reverseOnlyLetters(s string) string {
	letters := []byte(s)
	i, j := 0, len(letters)-1
	for i < j {
		for i < j && !isLetter(letters[i]) {
			i++
		}
		for i < j && !isLetter(letters[j]) {
			j--
		}
		letters[i], letters[j] = letters[j], letters[i]
		i++
		j--
	}
	return string(letters)
}
