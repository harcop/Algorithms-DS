package leetcode

// LeetCode #1300 - Sum of Mutated Array Closest to Target
//
// Caps are searched until the mutated sum first reaches the target, and the nearer of that cap and the previous one is kept.
func findBestValue(arr []int, target int) int {
	low, high := 0, 0
	for _, value := range arr {
		if value > high {
			high = value
		}
	}
	for low < high {
		mid := (low + high) / 2
		if mutatedArraySum(arr, mid) < target {
			low = mid + 1
			continue
		}
		high = mid
	}
	if low == 0 {
		return 0
	}
	if absInt(mutatedArraySum(arr, low-1)-target) <= absInt(mutatedArraySum(arr, low)-target) {
		return low - 1
	}
	return low
}

func mutatedArraySum(arr []int, value int) int {
	sum := 0
	for _, item := range arr {
		if item > value {
			sum += value
			continue
		}
		sum += item
	}
	return sum
}
