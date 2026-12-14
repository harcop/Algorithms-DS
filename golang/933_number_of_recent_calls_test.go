package leetcode

import "testing"

func TestRecentCounterExample(t *testing.T) {
	counter := NewRecentCounter()
	got := []int{counter.Ping(1), counter.Ping(100), counter.Ping(3001), counter.Ping(3002)}
	want := []int{1, 2, 3, 3}
	if !sameInts(got, want) {
		t.Fatalf("RecentCounter = %v, want %v", got, want)
	}
}
