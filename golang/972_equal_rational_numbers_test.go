package leetcode

import "testing"

func TestIsRationalEqualExamples(t *testing.T) {
	if !isRationalEqual("0.(52)", "0.5(25)") {
		t.Fatal(`isRationalEqual("0.(52)", "0.5(25)") = false, want true`)
	}
	if !isRationalEqual("0.1666(6)", "0.166(66)") {
		t.Fatal(`isRationalEqual("0.1666(6)", "0.166(66)") = false, want true`)
	}
	if !isRationalEqual("0.9(9)", "1.") {
		t.Fatal(`isRationalEqual("0.9(9)", "1.") = false, want true`)
	}
	if isRationalEqual("0.9(9)", "0.8(9)") {
		t.Fatal(`isRationalEqual("0.9(9)", "0.8(9)") = true, want false`)
	}
}
