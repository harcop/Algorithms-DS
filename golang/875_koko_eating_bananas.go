package leetcode

// LeetCode #875 - Koko Eating Bananas
//
// The slowest eating speed that finishes within the hour limit is found by binary search.
func minEatingSpeed(piles []int, h int) int {
	low, high := 1, 0
	for _, pile := range piles {
		high = max(high, pile)
	}
	for low < high {
		speed := (low + high) / 2
		if hoursAtSpeed(piles, speed) <= h {
			high = speed
		} else {
			low = speed + 1
		}
	}
	return low
}

func hoursAtSpeed(piles []int, speed int) int {
	hours := 0
	for _, pile := range piles {
		hours += (pile + speed - 1) / speed
	}
	return hours
}
