package leetcode

import (
	"container/heap"
	"sort"
)

// LeetCode #857 - Minimum Cost to Hire K Workers
//
// Workers are taken in wage-per-quality order, keeping the k smallest qualities seen so far.
func mincostToHireWorkers(quality []int, wage []int, k int) float64 {
	workers := make([]hireRatio, len(quality))
	for i := range quality {
		workers[i] = hireRatio{quality[i], float64(wage[i]) / float64(quality[i])}
	}
	sort.Slice(workers, func(i, j int) bool { return workers[i].ratio < workers[j].ratio })
	selected := &hireQuality{}
	total, best := 0, 0.0
	for i, worker := range workers {
		heap.Push(selected, worker.quality)
		total += worker.quality
		if selected.Len() > k {
			total -= heap.Pop(selected).(int)
		}
		cost := float64(total) * worker.ratio
		if selected.Len() == k && (i == k-1 || cost < best) {
			best = cost
		}
	}
	return best
}

type hireRatio struct {
	quality int
	ratio   float64
}

type hireQuality []int

func (h hireQuality) Len() int           { return len(h) }
func (h hireQuality) Less(i, j int) bool { return h[i] > h[j] }
func (h hireQuality) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hireQuality) Push(v any)        { *h = append(*h, v.(int)) }
func (h *hireQuality) Pop() any {
	old := *h
	v := old[len(old)-1]
	*h = old[:len(old)-1]
	return v
}
