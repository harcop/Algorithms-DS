package leetcode

import "fmt"

// LeetCode #949 - Largest Time for Given Digits
//
// Every arrangement of the four digits is checked, and the latest valid clock is kept.
func largestTimeFromDigits(arr []int) string {
	best := -1
	var walk func(int)
	walk = func(index int) {
		if index == len(arr) {
			hour := arr[0]*10 + arr[1]
			minute := arr[2]*10 + arr[3]
			if hour < 24 && minute < 60 {
				best = max(best, hour*60+minute)
			}
			return
		}
		for next := index; next < len(arr); next++ {
			arr[index], arr[next] = arr[next], arr[index]
			walk(index + 1)
			arr[index], arr[next] = arr[next], arr[index]
		}
	}
	walk(0)
	if best < 0 {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", best/60, best%60)
}
