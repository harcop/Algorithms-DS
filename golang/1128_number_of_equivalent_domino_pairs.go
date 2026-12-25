package leetcode

// LeetCode #1128 - Number of Equivalent Domino Pairs
//
// Each tile is packed as the smaller face then the larger face, and it pairs with every earlier tile of the same key.
func numEquivDominoPairs(dominoes [][]int) int {
	count := [100]int{}
	pairs := 0
	for _, domino := range dominoes {
		low, high := domino[0], domino[1]
		if low > high {
			low, high = high, low
		}
		key := low*10 + high
		pairs += count[key]
		count[key]++
	}
	return pairs
}
