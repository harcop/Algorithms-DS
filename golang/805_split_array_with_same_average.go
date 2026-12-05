package leetcode

// LeetCode #805 - Split Array With Same Average
//
// A subset has the array's average when its size and sum meet the same ratio, found from the two halves.
func splitArraySameAverage(nums []int) bool {
	n := len(nums)
	if n < 2 {
		return false
	}
	total := 0
	for _, value := range nums {
		total += value
	}
	mid := n / 2
	left := sumsBySize(nums[:mid])
	right := sumsBySize(nums[mid:])
	for size := 1; size < n; size++ {
		if total*size%n != 0 {
			continue
		}
		target := total * size / n
		for leftSize := 0; leftSize <= size && leftSize <= mid; leftSize++ {
			rightSize := size - leftSize
			if rightSize > n-mid {
				continue
			}
			need := map[int]bool{}
			for _, sum := range right[rightSize] {
				need[target-sum] = true
			}
			for _, sum := range left[leftSize] {
				if need[sum] {
					return true
				}
			}
		}
	}
	return false
}

func sumsBySize(nums []int) [][]int {
	sums := make([][]int, len(nums)+1)
	sums[0] = []int{0}
	type state struct{ idx, size, sum int }
	stack := []state{{0, 0, 0}}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.idx == len(nums) {
			if cur.size > 0 {
				sums[cur.size] = append(sums[cur.size], cur.sum)
			}
			continue
		}
		stack = append(stack,
			state{cur.idx + 1, cur.size, cur.sum},
			state{cur.idx + 1, cur.size + 1, cur.sum + nums[cur.idx]},
		)
	}
	return sums
}
