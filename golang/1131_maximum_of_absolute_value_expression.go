package leetcode

// LeetCode #1131 - Maximum of Absolute Value Expression
//
// Expanding the absolute values leaves four signed combinations of the two arrays plus the index, and the answer is the largest range among them.
func maxAbsValExpr(arr1 []int, arr2 []int) int {
	signs := [5]int{1, -1, -1, 1, 1}
	best := 0
	for k := 0; k < 4; k++ {
		high, low := -1<<30, 1<<30
		for i, x := range arr1 {
			value := signs[k]*x + signs[k+1]*arr2[i] + i
			if value > high {
				high = value
			}
			if value < low {
				low = value
			}
			if high-low > best {
				best = high - low
			}
		}
	}
	return best
}
