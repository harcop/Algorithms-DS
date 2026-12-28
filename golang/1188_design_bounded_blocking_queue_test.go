package leetcode

import (
	"sync"
	"testing"
)

func TestBoundedBlockingQueueExample(t *testing.T) {
	queue := NewBoundedBlockingQueue(2)
	produced := make(chan struct{})
	go func() {
		defer close(produced)
		for _, value := range []int{1, 0, 2, 3, 4} {
			queue.Enqueue(value)
		}
	}()
	got := []int{queue.Dequeue(), queue.Dequeue(), queue.Dequeue()}
	<-produced
	got = append(got, queue.Size())
	if !sameInts(got, []int{1, 0, 2, 2}) {
		t.Fatalf("BoundedBlockingQueue = %v, want [1 0 2 2]", got)
	}
}

func TestBoundedBlockingQueueConcurrent(t *testing.T) {
	queue := NewBoundedBlockingQueue(3)
	var wait sync.WaitGroup
	results := make(chan int, 20)
	for i := 0; i < 20; i++ {
		wait.Add(2)
		go func(value int) {
			defer wait.Done()
			queue.Enqueue(value)
		}(i)
		go func() {
			defer wait.Done()
			results <- queue.Dequeue()
		}()
	}
	wait.Wait()
	close(results)
	seen := map[int]bool{}
	for value := range results {
		seen[value] = true
	}
	if len(seen) != 20 || queue.Size() != 0 {
		t.Fatalf("received %d values with size %d, want 20 and 0", len(seen), queue.Size())
	}
}
