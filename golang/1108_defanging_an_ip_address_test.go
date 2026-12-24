package leetcode

import "testing"

func TestDefangIPaddrExamples(t *testing.T) {
	if got := defangIPaddr("1.1.1.1"); got != "1[.]1[.]1[.]1" {
		t.Fatalf("defangIPaddr() = %q, want 1[.]1[.]1[.]1", got)
	}
	if got := defangIPaddr("255.100.50.0"); got != "255[.]100[.]50[.]0" {
		t.Fatalf("defangIPaddr() = %q, want 255[.]100[.]50[.]0", got)
	}
}
