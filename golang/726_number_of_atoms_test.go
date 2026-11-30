package leetcode

import "testing"

func TestCountOfAtomsExamples(t *testing.T) {
	if got := countOfAtoms("H2O"); got != "H2O" {
		t.Fatalf("countOfAtoms(H2O) = %q, want H2O", got)
	}
	if got := countOfAtoms("Mg(OH)2"); got != "H2MgO2" {
		t.Fatalf("countOfAtoms(Mg(OH)2) = %q, want H2MgO2", got)
	}
	if got := countOfAtoms("K4(ON(SO3)2)2"); got != "K4N2O14S4" {
		t.Fatalf("countOfAtoms() = %q, want K4N2O14S4", got)
	}
}
