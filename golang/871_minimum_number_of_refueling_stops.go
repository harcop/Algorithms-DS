package leetcode

import "container/heap"

// LeetCode #871 - Minimum Number of Refueling Stops
//
// The drive continues on the current fuel, and the largest station already passed is used when the tank runs dry.
func minRefuelStops(target int, startFuel int, stations [][]int) int {
	stops := append([][]int{}, stations...)
	stops = append(stops, []int{target, 0})
	fuel, prev, used := startFuel, 0, 0
	tank := &refuelHeap{}
	for _, station := range stops {
		fuel -= station[0] - prev
		for fuel < 0 && tank.Len() > 0 {
			fuel += heap.Pop(tank).(int)
			used++
		}
		if fuel < 0 {
			return -1
		}
		heap.Push(tank, station[1])
		prev = station[0]
	}
	return used
}

type refuelHeap []int

func (h refuelHeap) Len() int           { return len(h) }
func (h refuelHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h refuelHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *refuelHeap) Push(v any)        { *h = append(*h, v.(int)) }
func (h *refuelHeap) Pop() any {
	old := *h
	v := old[len(old)-1]
	*h = old[:len(old)-1]
	return v
}
