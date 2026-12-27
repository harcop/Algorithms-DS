package leetcode

// LeetCode #1177 - Can Make Palindrome from Substring
//
// A range is a palindrome after k replacements when at most 2k of its letters appear an odd number of times.
func canMakePaliQueries(s string, queries [][]int) []bool {
	prefix := make([][26]int, len(s)+1)
	for i := 0; i < len(s); i++ {
		prefix[i+1] = prefix[i]
		prefix[i+1][s[i]-'a']++
	}
	answer := make([]bool, len(queries))
	for i, query := range queries {
		left, right, replacements := query[0], query[1], query[2]
		odd := 0
		for letter := 0; letter < 26; letter++ {
			if (prefix[right+1][letter]-prefix[left][letter])%2 == 1 {
				odd++
			}
		}
		answer[i] = odd/2 <= replacements
	}
	return answer
}
