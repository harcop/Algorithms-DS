package leetcode

// LeetCode #1298 - Maximum Candies You Can Get from Boxes
//
// A box is opened once it is both held and unlocked, and opening it can reveal more boxes, keys, and candies.
func maxCandies(status []int, candies []int, keys [][]int, containedBoxes [][]int, initialBoxes []int) int {
	n := len(status)
	haveBox := make([]bool, n)
	unlocked := make([]bool, n)
	opened := make([]bool, n)
	for i, state := range status {
		unlocked[i] = state == 1
	}
	queue := []int{}
	for _, box := range initialBoxes {
		haveBox[box] = true
		if unlocked[box] {
			queue = append(queue, box)
		}
	}
	total := 0
	for len(queue) > 0 {
		box := queue[0]
		queue = queue[1:]
		if opened[box] {
			continue
		}
		opened[box] = true
		total += candies[box]
		for _, key := range keys[box] {
			unlocked[key] = true
			if haveBox[key] && !opened[key] {
				queue = append(queue, key)
			}
		}
		for _, next := range containedBoxes[box] {
			haveBox[next] = true
			if unlocked[next] && !opened[next] {
				queue = append(queue, next)
			}
		}
	}
	return total
}
