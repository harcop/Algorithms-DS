package leetcode

import "testing"

func TestMaxRepOpt1Examples(t *testing.T) {
	if got := maxRepOpt1("ababa"); got != 3 {
		t.Fatalf("maxRepOpt1() = %d, want 3", got)
	}
	if got := maxRepOpt1("aaabaaa"); got != 6 {
		t.Fatalf("maxRepOpt1() = %d, want 6", got)
	}
	if got := maxRepOpt1("aaaaa"); got != 5 {
		t.Fatalf("maxRepOpt1() = %d, want 5", got)
	}
}
