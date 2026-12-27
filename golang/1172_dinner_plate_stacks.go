package leetcode

import "container/heap"

// LeetCode #1172 - Dinner Plate Stacks
//
// A heap of open stacks gives the leftmost free slot, and pop walks back from the last live stack.
type DinnerPlates struct {
	capacity int
	stacks   [][]int
	open     plateIndexHeap
}

func NewDinnerPlates(capacity int) *DinnerPlates {
	return &DinnerPlates{capacity: capacity}
}

func (d *DinnerPlates) Push(val int) {
	for d.open.Len() > 0 && d.open[0] >= len(d.stacks) {
		heap.Pop(&d.open)
	}
	if d.open.Len() == 0 {
		d.stacks = append(d.stacks, []int{val})
		if d.capacity > 1 {
			heap.Push(&d.open, len(d.stacks)-1)
		}
		return
	}
	index := d.open[0]
	d.stacks[index] = append(d.stacks[index], val)
	if len(d.stacks[index]) == d.capacity {
		heap.Pop(&d.open)
	}
}

func (d *DinnerPlates) Pop() int {
	for len(d.stacks) > 0 && len(d.stacks[len(d.stacks)-1]) == 0 {
		d.stacks = d.stacks[:len(d.stacks)-1]
	}
	if len(d.stacks) == 0 {
		return -1
	}
	return d.PopAtStack(len(d.stacks) - 1)
}

func (d *DinnerPlates) PopAtStack(index int) int {
	if index < 0 || index >= len(d.stacks) || len(d.stacks[index]) == 0 {
		return -1
	}
	stack := d.stacks[index]
	value := stack[len(stack)-1]
	d.stacks[index] = stack[:len(stack)-1]
	if len(d.stacks[index]) == d.capacity-1 {
		heap.Push(&d.open, index)
	}
	return value
}

type plateIndexHeap []int

func (h plateIndexHeap) Len() int           { return len(h) }
func (h plateIndexHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h plateIndexHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *plateIndexHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *plateIndexHeap) Pop() any {
	old := *h
	value := old[len(old)-1]
	*h = old[:len(old)-1]
	return value
}
