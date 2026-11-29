package leetcode

import "testing"

func TestMyHashMapExample(t *testing.T) {
	hm := NewMyHashMap()
	hm.Put(1, 1)
	hm.Put(2, 2)
	if got := hm.Get(1); got != 1 {
		t.Fatalf("Get(1) = %d, want 1", got)
	}
	if got := hm.Get(3); got != -1 {
		t.Fatalf("Get(3) = %d, want -1", got)
	}
	hm.Put(2, 1)
	if got := hm.Get(2); got != 1 {
		t.Fatalf("Get(2) = %d, want 1", got)
	}
	hm.Remove(2)
	if got := hm.Get(2); got != -1 {
		t.Fatalf("Get(2) after Remove = %d, want -1", got)
	}
}
