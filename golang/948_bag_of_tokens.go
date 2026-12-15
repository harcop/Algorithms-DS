package leetcode

import "sort"

// LeetCode #948 - Bag of Tokens
//
// The cheapest token is played face up for a point, and a point buys the most expensive token back when power runs out.
func bagOfTokensScore(tokens []int, power int) int {
	sort.Ints(tokens)
	left, right := 0, len(tokens)-1
	score, best := 0, 0
	for left <= right {
		if power >= tokens[left] {
			power -= tokens[left]
			left++
			score++
			best = max(best, score)
			continue
		}
		if score == 0 || left == right {
			break
		}
		power += tokens[right]
		right--
		score--
	}
	return best
}
