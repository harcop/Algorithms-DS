package leetcode

import "strconv"

// LeetCode #1154 - Day of the Year
//
// The day number is the lengths of the earlier months plus the day of the current month.
func dayOfYear(date string) int {
	year, _ := strconv.Atoi(date[:4])
	month, _ := strconv.Atoi(date[5:7])
	day, _ := strconv.Atoi(date[8:])
	days := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if year%400 == 0 || (year%4 == 0 && year%100 != 0) {
		days[1] = 29
	}
	answer := day
	for i := 0; i < month-1; i++ {
		answer += days[i]
	}
	return answer
}
