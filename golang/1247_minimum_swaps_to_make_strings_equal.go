package leetcode

// LeetCode #1247 - Minimum Swaps to Make Strings Equal
//
// Mismatched xy and yx pairs cancel in twos, and two leftover mixed pairs need one extra swap.
func minimumSwap(s1 string, s2 string) int {
	xy, yx := 0, 0
	for i := 0; i < len(s1); i++ {
		if s1[i] == s2[i] {
			continue
		}
		if s1[i] == 'x' {
			xy++
			continue
		}
		yx++
	}
	if (xy+yx)%2 == 1 {
		return -1
	}
	return xy/2 + yx/2 + (xy%2)*2
}
