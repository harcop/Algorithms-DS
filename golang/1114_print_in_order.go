package leetcode

import "sync"

// LeetCode #1114 - Print in Order
//
// The second call waits for the first, and the third call waits for the second.
type Foo struct {
	once   sync.Once
	second chan struct{}
	third  chan struct{}
}

func (f *Foo) init() {
	f.once.Do(func() {
		f.second = make(chan struct{})
		f.third = make(chan struct{})
	})
}

func (f *Foo) First(printFirst func()) {
	f.init()
	printFirst()
	close(f.second)
}

func (f *Foo) Second(printSecond func()) {
	f.init()
	<-f.second
	printSecond()
	close(f.third)
}

func (f *Foo) Third(printThird func()) {
	f.init()
	<-f.third
	printThird()
}
