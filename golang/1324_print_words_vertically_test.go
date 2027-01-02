package leetcode

import "testing"

func TestPrintVerticallyExamples(t *testing.T) {
	if got := printVertically("HOW ARE YOU"); !sameOrderedStrings(got, []string{"HAY", "ORO", "WEU"}) {
		t.Fatalf("printVertically() = %v, want [HAY ORO WEU]", got)
	}
	if got := printVertically("TO BE OR NOT TO BE"); !sameOrderedStrings(got, []string{"TBONTB", "OEROOE", "   T"}) {
		t.Fatalf("printVertically() = %v, want [TBONTB OEROOE    T]", got)
	}
	if got := printVertically("CONTEST IS COMING"); !sameOrderedStrings(got, []string{"CIC", "OSO", "N M", "T I", "E N", "S G", "T"}) {
		t.Fatalf("printVertically() = %v", got)
	}
}
