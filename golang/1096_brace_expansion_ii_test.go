package leetcode

import "testing"

func TestBraceExpansionIIExamples(t *testing.T) {
	if got := braceExpansionII("{a,b}{c,{d,e}}"); !sameOrderedStrings(got, []string{"ac", "ad", "ae", "bc", "bd", "be"}) {
		t.Fatalf("braceExpansionII() = %v, want [ac ad ae bc bd be]", got)
	}
	if got := braceExpansionII("{{a,z},a{b,c},{ab,z}}"); !sameOrderedStrings(got, []string{"a", "ab", "ac", "z"}) {
		t.Fatalf("braceExpansionII() = %v, want [a ab ac z]", got)
	}
}
