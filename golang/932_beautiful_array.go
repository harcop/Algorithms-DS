package leetcode

// LeetCode #932 - Beautiful Array
//
// Odds and evens are built from a smaller beautiful array, so no value is the average of two others.
func beautifulArray(n int) []int {
	order := []int{1}
	for len(order) < n {
		next := make([]int, 0, len(order)*2)
		for _, value := range order {
			if odd := 2*value - 1; odd <= n {
				next = append(next, odd)
			}
		}
		for _, value := range order {
			if even := 2 * value; even <= n {
				next = append(next, even)
			}
		}
		order = next
	}
	return order
}
