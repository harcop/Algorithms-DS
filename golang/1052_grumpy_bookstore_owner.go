package leetcode

// LeetCode #1052 - Grumpy Bookstore Owner
//
// Customers already served on calm minutes stay, and the best extra window is the grumpy stretch that can be silenced.
func maxSatisfied(customers []int, grumpy []int, minutes int) int {
	calm := 0
	for i := range customers {
		if grumpy[i] == 0 {
			calm += customers[i]
		}
	}
	extra, window := 0, 0
	for i := range customers {
		if grumpy[i] == 1 {
			window += customers[i]
		}
		if i >= minutes && grumpy[i-minutes] == 1 {
			window -= customers[i-minutes]
		}
		extra = max(extra, window)
	}
	return calm + extra
}
