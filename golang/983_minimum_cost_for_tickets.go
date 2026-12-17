package leetcode

// LeetCode #983 - Minimum Cost For Tickets
//
// Each travel day takes the cheaper of a 1-day, 7-day, or 30-day pass ending that day.
func mincostTickets(days []int, costs []int) int {
	last := days[len(days)-1]
	travel := make([]bool, last+1)
	for _, day := range days {
		travel[day] = true
	}
	fare := make([]int, last+1)
	for day := 1; day <= last; day++ {
		if !travel[day] {
			fare[day] = fare[day-1]
			continue
		}
		fare[day] = fare[day-1] + costs[0]
		week, month := 0, 0
		if day >= 7 {
			week = fare[day-7]
		}
		if day >= 30 {
			month = fare[day-30]
		}
		fare[day] = min(fare[day], week+costs[1], month+costs[2])
	}
	return fare[last]
}
