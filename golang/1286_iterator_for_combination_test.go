package leetcode

import "testing"

func TestCombinationIteratorExample(t *testing.T) {
	iterator := NewCombinationIterator("abc", 2)
	if got := iterator.Next(); got != "ab" {
		t.Fatalf("Next() = %q, want ab", got)
	}
	if !iterator.HasNext() {
		t.Fatal("HasNext() = false, want true")
	}
	if got := iterator.Next(); got != "ac" {
		t.Fatalf("Next() = %q, want ac", got)
	}
	if !iterator.HasNext() {
		t.Fatal("HasNext() = false, want true")
	}
	if got := iterator.Next(); got != "bc" {
		t.Fatalf("Next() = %q, want bc", got)
	}
	if iterator.HasNext() {
		t.Fatal("HasNext() = true, want false")
	}
}
