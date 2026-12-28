package leetcode

import "sync"

// LeetCode #1195 - Fizz Buzz Multithreaded
//
// One shared counter walks up to n, and only the caller that matches the current value prints it.
type FizzBuzz struct {
	n       int
	current int
	mu      sync.Mutex
	turn    *sync.Cond
}

func NewFizzBuzz(n int) *FizzBuzz {
	f := &FizzBuzz{n: n, current: 1}
	f.turn = sync.NewCond(&f.mu)
	return f
}

func (f *FizzBuzz) run(matches func(int) bool, print func(int)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for f.current <= f.n {
		if !matches(f.current) {
			f.turn.Wait()
			continue
		}
		print(f.current)
		f.current++
		f.turn.Broadcast()
	}
}

func (f *FizzBuzz) Fizz(printFizz func()) {
	f.run(func(i int) bool { return i%3 == 0 && i%5 != 0 }, func(int) { printFizz() })
}

func (f *FizzBuzz) Buzz(printBuzz func()) {
	f.run(func(i int) bool { return i%5 == 0 && i%3 != 0 }, func(int) { printBuzz() })
}

func (f *FizzBuzz) FizzBuzz(printFizzBuzz func()) {
	f.run(func(i int) bool { return i%15 == 0 }, func(int) { printFizzBuzz() })
}

func (f *FizzBuzz) Number(printNumber func(int)) {
	f.run(func(i int) bool { return i%3 != 0 && i%5 != 0 }, printNumber)
}
