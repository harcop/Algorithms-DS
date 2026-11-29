package leetcode

import "container/heap"

// LeetCode #703 - Kth Largest Element in a Stream
//
// A min-heap of size k keeps the k largest values seen so far, and its top is the kth.
type KthLargest struct {
	k    int
	heap *kthMinHeap
}

func NewKthLargest(k int, nums []int) *KthLargest {
	kl := &KthLargest{k: k, heap: &kthMinHeap{}}
	heap.Init(kl.heap)
	for _, num := range nums {
		kl.Add(num)
	}
	return kl
}

func (kl *KthLargest) Add(val int) int {
	heap.Push(kl.heap, val)
	if kl.heap.Len() > kl.k {
		heap.Pop(kl.heap)
	}
	return (*kl.heap)[0]
}

type kthMinHeap []int

func (h kthMinHeap) Len() int           { return len(h) }
func (h kthMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h kthMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *kthMinHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *kthMinHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
