package leetcode

// LeetCode #1184 - Distance Between Bus Stops
//
// The direct stretch between the two stops is compared with the rest of the circle.
func distanceBetweenBusStops(distance []int, start int, destination int) int {
	if start > destination {
		start, destination = destination, start
	}
	total, between := 0, 0
	for i, length := range distance {
		total += length
		if i >= start && i < destination {
			between += length
		}
	}
	return min(between, total-between)
}
