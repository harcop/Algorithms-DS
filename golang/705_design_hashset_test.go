package leetcode

import "testing"

func TestMyHashSetExample(t *testing.T) {
	set := NewMyHashSet()
	set.Add(1)
	set.Add(2)
	if !set.Contains(1) || set.Contains(3) {
		t.Fatal("Contains did not match the keys that were added")
	}
	set.Add(2)
	if !set.Contains(2) {
		t.Fatal("Contains(2) = false, want true")
	}
	set.Remove(2)
	if set.Contains(2) {
		t.Fatal("Contains(2) = true after Remove, want false")
	}
}
