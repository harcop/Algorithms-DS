package leetcode

// LeetCode #1227 - Airplane Seat Assignment Probability
//
// The last passenger finds either their own seat or the first passenger's seat, so the chance is one half after n = 1.
func nthPersonGetsNthSeat(n int) float64 {
	if n == 1 {
		return 1
	}
	return 0.5
}
