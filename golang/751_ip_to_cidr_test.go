package leetcode

import "testing"

func TestIPToCIDRExample(t *testing.T) {
	got := ipToCIDR("255.0.0.7", 10)
	want := []string{"255.0.0.7/32", "255.0.0.8/29", "255.0.0.16/32"}
	if len(got) != len(want) {
		t.Fatalf("ipToCIDR() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ipToCIDR() = %v, want %v", got, want)
		}
	}
}
