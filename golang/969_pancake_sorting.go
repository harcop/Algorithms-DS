package leetcode

// LeetCode #969 - Pancake Sorting
//
// The next largest pancake is flipped to the front, then flipped into its final place.
func pancakeSort(arr []int) []int {
	flip := func(count int) {
		for left, right := 0, count-1; left < right; left, right = left+1, right-1 {
			arr[left], arr[right] = arr[right], arr[left]
		}
	}
	flips := make([]int, 0)
	for size := len(arr); size > 1; size-- {
		index := 0
		for i := 1; i < size; i++ {
			if arr[i] == size {
				index = i
				break
			}
		}
		if index == size-1 {
			continue
		}
		if index > 0 {
			flip(index + 1)
			flips = append(flips, index+1)
		}
		flip(size)
		flips = append(flips, size)
	}
	return flips
}
