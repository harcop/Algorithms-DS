package leetcode

import "testing"

func TestSplitIntoFibonacciExamples(t *testing.T) {
	got := splitIntoFibonacci("123456579")
	want := []int{123, 456, 579}
	if !sameInts(got, want) {
		t.Fatalf("splitIntoFibonacci() = %v, want %v", got, want)
	}
	got = splitIntoFibonacci("11235813")
	want = []int{1, 1, 2, 3, 5, 8, 13}
	if !sameInts(got, want) {
		t.Fatalf("splitIntoFibonacci() = %v, want %v", got, want)
	}
	if got := splitIntoFibonacci("112358130"); len(got) != 0 {
		t.Fatalf("splitIntoFibonacci() = %v, want none", got)
	}
}
