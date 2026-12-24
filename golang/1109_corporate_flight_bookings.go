package leetcode

// LeetCode #1109 - Corporate Flight Bookings
//
// Each booking adds seats at its first flight and removes them after its last flight, and a running total fills the answer.
func corpFlightBookings(bookings [][]int, n int) []int {
	change := make([]int, n+1)
	for _, booking := range bookings {
		change[booking[0]-1] += booking[2]
		change[booking[1]] -= booking[2]
	}
	answer := make([]int, n)
	seats := 0
	for i := 0; i < n; i++ {
		seats += change[i]
		answer[i] = seats
	}
	return answer
}
