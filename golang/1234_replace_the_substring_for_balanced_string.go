package leetcode

// LeetCode #1234 - Replace the Substring for Balanced String
//
// A window is the part that can be rewritten, and it shrinks while every letter outside it already fits the balanced count.
func balancedString(s string) int {
	need := len(s) / 4
	count := map[byte]int{}
	for i := 0; i < len(s); i++ {
		count[s[i]]++
	}
	if count['Q'] == need && count['W'] == need && count['E'] == need && count['R'] == need {
		return 0
	}
	answer, left := len(s), 0
	fits := func() bool {
		return count['Q'] <= need && count['W'] <= need && count['E'] <= need && count['R'] <= need
	}
	for right := 0; right < len(s); right++ {
		count[s[right]]--
		for left <= right && fits() {
			answer = min(answer, right-left+1)
			count[s[left]]++
			left++
		}
	}
	return answer
}
