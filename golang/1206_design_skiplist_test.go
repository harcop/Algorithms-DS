package leetcode

import "testing"

func TestSkiplistExample(t *testing.T) {
	skiplist := NewSkiplist()
	skiplist.Add(1)
	skiplist.Add(2)
	skiplist.Add(3)
	if skiplist.Search(0) {
		t.Fatal("Search(0) = true, want false")
	}
	skiplist.Add(4)
	if !skiplist.Search(1) {
		t.Fatal("Search(1) = false, want true")
	}
	if skiplist.Erase(0) {
		t.Fatal("Erase(0) = true, want false")
	}
	if !skiplist.Erase(1) {
		t.Fatal("Erase(1) = false, want true")
	}
	if skiplist.Search(1) {
		t.Fatal("Search(1) = true, want false")
	}
}

func TestSkiplistDuplicates(t *testing.T) {
	skiplist := NewSkiplist()
	for i := 0; i < 5000; i++ {
		skiplist.Add(i * 7 % 1000)
	}
	for value := 0; value < 1000; value++ {
		if !skiplist.Search(value) {
			t.Fatalf("Search(%d) = false, want true", value)
		}
	}
	for i := 0; i < 5; i++ {
		if !skiplist.Erase(42) {
			t.Fatalf("Erase(42) #%d = false, want true", i+1)
		}
	}
	if skiplist.Search(42) {
		t.Fatal("Search(42) = true after all copies were erased")
	}
}
