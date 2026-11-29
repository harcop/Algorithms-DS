package leetcode

import "testing"

func TestRangeModuleExample(t *testing.T) {
	rm := NewRangeModule()
	rm.AddRange(10, 20)
	rm.RemoveRange(14, 16)
	if !rm.QueryRange(10, 14) {
		t.Fatal("QueryRange(10, 14) = false, want true")
	}
	if rm.QueryRange(13, 15) {
		t.Fatal("QueryRange(13, 15) = true, want false")
	}
	if !rm.QueryRange(16, 17) {
		t.Fatal("QueryRange(16, 17) = false, want true")
	}
}
