package leetcode

import "sort"

// LeetCode #950 - Reveal Cards In Increasing Order
//
// The reveal order of the indexes is simulated, then the sorted deck is placed into those indexes.
func deckRevealedIncreasing(deck []int) []int {
	sort.Ints(deck)
	queue := make([]int, len(deck))
	for i := range queue {
		queue[i] = i
	}
	order := make([]int, 0, len(deck))
	for len(queue) > 0 {
		order = append(order, queue[0])
		queue = queue[1:]
		if len(queue) > 0 {
			queue = append(queue[1:], queue[0])
		}
	}
	result := make([]int, len(deck))
	for i, index := range order {
		result[index] = deck[i]
	}
	return result
}
