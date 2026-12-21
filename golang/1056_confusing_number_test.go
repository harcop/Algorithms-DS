package leetcode

import "testing"

func TestConfusingNumberExamples(t *testing.T) {
	if !confusingNumber(6) {
		t.Fatal("confusingNumber(6) = false, want true")
	}
	if !confusingNumber(89) {
		t.Fatal("confusingNumber(89) = false, want true")
	}
	if confusingNumber(11) {
		t.Fatal("confusingNumber(11) = true, want false")
	}
	if confusingNumber(25) {
		t.Fatal("confusingNumber(25) = true, want false")
	}
}
