package leetcode

import "sync"

// LeetCode #1188 - Design Bounded Blocking Queue
//
// A locked ring buffer holds the values, and callers wait on a condition while the buffer is full or empty.
type BoundedBlockingQueue struct {
	mu      sync.Mutex
	changed *sync.Cond
	buffer  []int
	head    int
	count   int
}

func NewBoundedBlockingQueue(capacity int) *BoundedBlockingQueue {
	q := &BoundedBlockingQueue{buffer: make([]int, capacity)}
	q.changed = sync.NewCond(&q.mu)
	return q
}

func (q *BoundedBlockingQueue) Enqueue(element int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.count == len(q.buffer) {
		q.changed.Wait()
	}
	q.buffer[(q.head+q.count)%len(q.buffer)] = element
	q.count++
	q.changed.Broadcast()
}

func (q *BoundedBlockingQueue) Dequeue() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.count == 0 {
		q.changed.Wait()
	}
	value := q.buffer[q.head]
	q.head = (q.head + 1) % len(q.buffer)
	q.count--
	q.changed.Broadcast()
	return value
}

func (q *BoundedBlockingQueue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.count
}
