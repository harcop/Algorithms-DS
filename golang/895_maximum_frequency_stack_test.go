package leetcode

import "testing"

func TestFreqStackExample(t *testing.T) {
	stack := NewFreqStack()
	for _, value := range []int{5, 7, 5, 7, 4, 5} {
		stack.Push(value)
	}
	got := []int{stack.Pop(), stack.Pop(), stack.Pop(), stack.Pop()}
	want := []int{5, 7, 5, 4}
	if !sameInts(got, want) {
		t.Fatalf("FreqStack pops = %v, want %v", got, want)
	}
}
