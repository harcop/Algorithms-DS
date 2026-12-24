package leetcode

import "sync"

// LeetCode #1116 - Print Zero Even Odd
//
// Zero prints first, then the matching odd or even call prints, and the cycle repeats through n.
type ZeroEvenOdd struct {
	n    int
	once sync.Once
	zero chan struct{}
	odd  chan struct{}
	even chan struct{}
}

func NewZeroEvenOdd(n int) *ZeroEvenOdd {
	return &ZeroEvenOdd{n: n}
}

func (z *ZeroEvenOdd) init() {
	z.once.Do(func() {
		z.zero = make(chan struct{}, 1)
		z.odd = make(chan struct{})
		z.even = make(chan struct{})
		z.zero <- struct{}{}
	})
}

func (z *ZeroEvenOdd) Zero(printNumber func(int)) {
	z.init()
	for i := 1; i <= z.n; i++ {
		<-z.zero
		printNumber(0)
		if i%2 == 1 {
			z.odd <- struct{}{}
			continue
		}
		z.even <- struct{}{}
	}
}

func (z *ZeroEvenOdd) Even(printNumber func(int)) {
	z.init()
	for i := 2; i <= z.n; i += 2 {
		<-z.even
		printNumber(i)
		z.zero <- struct{}{}
	}
}

func (z *ZeroEvenOdd) Odd(printNumber func(int)) {
	z.init()
	for i := 1; i <= z.n; i += 2 {
		<-z.odd
		printNumber(i)
		z.zero <- struct{}{}
	}
}
