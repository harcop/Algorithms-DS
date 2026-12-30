package leetcode

import (
	"sync"
	"testing"
)

func TestDiningPhilosophersExample(t *testing.T) {
	table := NewDiningPhilosophers()
	var mu sync.Mutex
	eaten := [5]int{}
	held := [5]int{}
	badMeal := false
	var wait sync.WaitGroup
	for philosopher := 0; philosopher < 5; philosopher++ {
		wait.Add(1)
		go func(id int) {
			defer wait.Done()
			for meal := 0; meal < 3; meal++ {
				table.WantsToEat(
					id,
					func() {
						mu.Lock()
						held[id]++
						mu.Unlock()
					},
					func() {
						mu.Lock()
						held[id]++
						mu.Unlock()
					},
					func() {
						mu.Lock()
						if held[id] != 2 {
							badMeal = true
						}
						eaten[id]++
						mu.Unlock()
					},
					func() {
						mu.Lock()
						held[id]--
						mu.Unlock()
					},
					func() {
						mu.Lock()
						held[id]--
						mu.Unlock()
					},
				)
			}
		}(philosopher)
	}
	wait.Wait()
	if badMeal {
		t.Fatal("a philosopher ate without both forks")
	}
	for id, count := range eaten {
		if count != 3 {
			t.Fatalf("philosopher %d ate %d times, want 3", id, count)
		}
	}
}
