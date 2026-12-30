package leetcode

import "sync"

// LeetCode #1226 - The Dining Philosophers
//
// Each philosopher locks both neighboring forks in a fixed order, then picks, eats, and puts the forks down.
type DiningPhilosophers struct {
	forks [5]sync.Mutex
}

func NewDiningPhilosophers() *DiningPhilosophers {
	return &DiningPhilosophers{}
}

func (d *DiningPhilosophers) WantsToEat(philosopher int, pickLeftFork, pickRightFork, eat, putLeftFork, putRightFork func()) {
	left, right := philosopher, (philosopher+4)%5
	first, second := left, right
	if first > second {
		first, second = second, first
	}
	d.forks[first].Lock()
	d.forks[second].Lock()
	pickLeftFork()
	pickRightFork()
	eat()
	putLeftFork()
	putRightFork()
	d.forks[second].Unlock()
	d.forks[first].Unlock()
}
