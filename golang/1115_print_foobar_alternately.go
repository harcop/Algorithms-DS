package leetcode

import "sync"

// LeetCode #1115 - Print FooBar Alternately
//
// Foo prints first, then the two calls take turns until both have printed n times.
type FooBar struct {
	n    int
	once sync.Once
	foo  chan struct{}
	bar  chan struct{}
}

func NewFooBar(n int) *FooBar {
	return &FooBar{n: n}
}

func (fb *FooBar) init() {
	fb.once.Do(func() {
		fb.foo = make(chan struct{}, 1)
		fb.bar = make(chan struct{})
		fb.foo <- struct{}{}
	})
}

func (fb *FooBar) Foo(printFoo func()) {
	fb.init()
	for i := 0; i < fb.n; i++ {
		<-fb.foo
		printFoo()
		fb.bar <- struct{}{}
	}
}

func (fb *FooBar) Bar(printBar func()) {
	fb.init()
	for i := 0; i < fb.n; i++ {
		<-fb.bar
		printBar()
		fb.foo <- struct{}{}
	}
}
