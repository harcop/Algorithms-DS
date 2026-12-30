package leetcode

import "math/bits"

// LeetCode #1239 - Maximum Length of a Concatenated String with Unique Characters
//
// Each unique string is a letter mask, and every earlier mask that does not overlap can grow by that string.
func maxLength(arr []string) int {
	masks := []int{0}
	answer := 0
	for _, word := range arr {
		mask, unique := 0, true
		for i := 0; i < len(word); i++ {
			bit := 1 << (word[i] - 'a')
			if mask&bit != 0 {
				unique = false
				break
			}
			mask |= bit
		}
		if !unique {
			continue
		}
		for i := len(masks) - 1; i >= 0; i-- {
			if masks[i]&mask != 0 {
				continue
			}
			next := masks[i] | mask
			masks = append(masks, next)
			answer = max(answer, bits.OnesCount(uint(next)))
		}
	}
	return answer
}
