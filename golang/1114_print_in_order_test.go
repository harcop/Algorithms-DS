package leetcode

import (
	"sync"
	"testing"
)

func TestFooPrintInOrder(t *testing.T) {
	foo := &Foo{}
	var mu sync.Mutex
	output := []string{}
	appendWord := func(word string) {
		mu.Lock()
		output = append(output, word)
		mu.Unlock()
	}
	var wait sync.WaitGroup
	wait.Add(3)
	go func() {
		defer wait.Done()
		foo.Third(func() { appendWord("third") })
	}()
	go func() {
		defer wait.Done()
		foo.Second(func() { appendWord("second") })
	}()
	go func() {
		defer wait.Done()
		foo.First(func() { appendWord("first") })
	}()
	wait.Wait()
	if !sameOrderedStrings(output, []string{"first", "second", "third"}) {
		t.Fatalf("Foo printed %v, want [first second third]", output)
	}
}
