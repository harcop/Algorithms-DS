package leetcode

import "testing"

func TestQueryStringExamples(t *testing.T) {
	if !queryString("0110", 3) {
		t.Fatal("queryString() = false, want true")
	}
	if queryString("0110", 4) {
		t.Fatal("queryString() = true, want false")
	}
}
