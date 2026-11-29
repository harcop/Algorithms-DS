package leetcode

import "testing"

func TestBlacklistPickerExample(t *testing.T) {
	picker := NewBlacklistPicker(7, []int{2, 3, 5})
	allowed := map[int]struct{}{0: {}, 1: {}, 4: {}, 6: {}}
	seen := map[int]struct{}{}
	for i := 0; i < 200; i++ {
		got := picker.Pick()
		if _, ok := allowed[got]; !ok {
			t.Fatalf("Pick() = %d, which is blacklisted or out of range", got)
		}
		seen[got] = struct{}{}
	}
	if len(seen) != len(allowed) {
		t.Fatalf("Pick() saw %v, want every allowed value", seen)
	}
}
