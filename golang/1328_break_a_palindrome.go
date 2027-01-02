package leetcode

// LeetCode #1328 - Break a Palindrome
//
// The first non-a character in the left half becomes a, and an all-a string changes its last letter to b.
func breakPalindrome(palindrome string) string {
	if len(palindrome) == 1 {
		return ""
	}
	letters := []byte(palindrome)
	for i := 0; i < len(letters)/2; i++ {
		if letters[i] != 'a' {
			letters[i] = 'a'
			return string(letters)
		}
	}
	letters[len(letters)-1] = 'b'
	return string(letters)
}
