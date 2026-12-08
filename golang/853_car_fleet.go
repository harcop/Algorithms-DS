package leetcode

import "sort"

// LeetCode #853 - Car Fleet
//
// Cars are considered from the one closest to the target, and a slower car ahead starts a new fleet.
func carFleet(target int, position []int, speed []int) int {
	cars := make([]carState, len(position))
	for i := range position {
		cars[i] = carState{position[i], speed[i]}
	}
	sort.Slice(cars, func(i, j int) bool { return cars[i].position > cars[j].position })
	fleets := 0
	lead := 0.0
	for _, car := range cars {
		time := float64(target-car.position) / float64(car.speed)
		if time > lead {
			fleets++
			lead = time
		}
	}
	return fleets
}

type carState struct {
	position, speed int
}
