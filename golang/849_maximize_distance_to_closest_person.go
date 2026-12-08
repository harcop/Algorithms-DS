package leetcode

// LeetCode #849 - Maximize Distance to Closest Person
//
// The best empty seat is halfway across the widest interior gap, or at the farther end.
func maxDistToClosest(seats []int) int {
	best, last := 0, -1
	for i, seat := range seats {
		if seat != 1 {
			continue
		}
		if last < 0 {
			best = i
		} else {
			best = max(best, (i-last)/2)
		}
		last = i
	}
	return max(best, len(seats)-1-last)
}
