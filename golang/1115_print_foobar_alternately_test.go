package leetcode

import (
	"sync"
	"testing"
)

func TestFooBarAlternately(t *testing.T) {
	fooBar := NewFooBar(3)
	var mu sync.Mutex
	output := ""
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		fooBar.Bar(func() {
			mu.Lock()
			output += "bar"
			mu.Unlock()
		})
	}()
	go func() {
		defer wait.Done()
		fooBar.Foo(func() {
			mu.Lock()
			output += "foo"
			mu.Unlock()
		})
	}()
	wait.Wait()
	if output != "foobarfoobarfoobar" {
		t.Fatalf("FooBar printed %q, want foobarfoobarfoobar", output)
	}
}
