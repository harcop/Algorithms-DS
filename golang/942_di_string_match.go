package leetcode

// LeetCode #942 - DI String Match
//
// I takes the next lowest unused value and D takes the next highest, so the last value fills the gap.
func diStringMatch(s string) []int {
	low, high := 0, len(s)
	perm := make([]int, 0, len(s)+1)
	for i := 0; i < len(s); i++ {
		if s[i] == 'I' {
			perm = append(perm, low)
			low++
			continue
		}
		perm = append(perm, high)
		high--
	}
	return append(perm, low)
}
