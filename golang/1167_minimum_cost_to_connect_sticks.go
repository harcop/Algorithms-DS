package leetcode

import "container/heap"

// LeetCode #1167 - Minimum Cost to Connect Sticks
//
// The two shortest sticks are joined first, and the new stick goes back until one stick remains.
func connectSticks(sticks []int) int {
	values := stickMinHeap(append([]int(nil), sticks...))
	heap.Init(&values)
	cost := 0
	for values.Len() > 1 {
		first := heap.Pop(&values).(int)
		second := heap.Pop(&values).(int)
		cost += first + second
		heap.Push(&values, first+second)
	}
	return cost
}

type stickMinHeap []int

func (h stickMinHeap) Len() int           { return len(h) }
func (h stickMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h stickMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *stickMinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *stickMinHeap) Pop() any {
	old := *h
	value := old[len(old)-1]
	*h = old[:len(old)-1]
	return value
}
