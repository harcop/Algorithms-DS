package leetcode

import "container/heap"

// LeetCode #1199 - Minimum Time to Build Blocks
//
// The two cheapest blocks are merged backward into one worker that pays the split cost and the longer of the two.
func minBuildTime(blocks []int, split int) int {
	times := blockMinHeap(append([]int(nil), blocks...))
	heap.Init(&times)
	for times.Len() > 1 {
		heap.Pop(&times)
		longer := heap.Pop(&times).(int)
		heap.Push(&times, longer+split)
	}
	return times[0]
}

type blockMinHeap []int

func (h blockMinHeap) Len() int           { return len(h) }
func (h blockMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h blockMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *blockMinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *blockMinHeap) Pop() any {
	old := *h
	value := old[len(old)-1]
	*h = old[:len(old)-1]
	return value
}
