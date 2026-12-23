package leetcode

import "testing"

func TestExpandExamples(t *testing.T) {
	if got := expand("{a,b}c{d,e}f"); !sameOrderedStrings(got, []string{"acdf", "acef", "bcdf", "bcef"}) {
		t.Fatalf("expand() = %v, want [acdf acef bcdf bcef]", got)
	}
	if got := expand("abcd"); !sameOrderedStrings(got, []string{"abcd"}) {
		t.Fatalf("expand() = %v, want [abcd]", got)
	}
}
