package leetcode

// LeetCode #1118 - Number of Days in a Month
//
// Month lengths are fixed except February, which has 29 days in a leap year.
func numberOfDays(year int, month int) int {
	days := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	leap := year%400 == 0 || (year%4 == 0 && year%100 != 0)
	if month == 2 && leap {
		return 29
	}
	return days[month]
}
