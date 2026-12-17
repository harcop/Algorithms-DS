package leetcode

// LeetCode #991 - Broken Calculator
//
// Working backward, an even target is halved and an odd target is increased until it is no larger than the start.
func brokenCalc(startValue int, target int) int {
	operations := 0
	for target > startValue {
		if target%2 == 0 {
			target /= 2
		} else {
			target++
		}
		operations++
	}
	return operations + startValue - target
}
