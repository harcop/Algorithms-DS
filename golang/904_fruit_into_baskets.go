package leetcode

// LeetCode #904 - Fruit Into Baskets
//
// The window keeps at most two fruit types, dropping from the left once a third appears.
func totalFruit(fruits []int) int {
	count := map[int]int{}
	left, best := 0, 0
	for right, fruit := range fruits {
		count[fruit]++
		for len(count) > 2 {
			count[fruits[left]]--
			if count[fruits[left]] == 0 {
				delete(count, fruits[left])
			}
			left++
		}
		if length := right - left + 1; length > best {
			best = length
		}
	}
	return best
}
