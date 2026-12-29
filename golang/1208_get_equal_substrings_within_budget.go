package leetcode

// LeetCode #1208 - Get Equal Substrings Within Budget
//
// A window grows to the right and shrinks from the left whenever its total change cost passes the budget.
func equalSubstring(s string, t string, maxCost int) int {
	left, cost, best := 0, 0, 0
	for right := 0; right < len(s); right++ {
		cost += absInt(int(s[right]) - int(t[right]))
		for cost > maxCost {
			cost -= absInt(int(s[left]) - int(t[left]))
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
