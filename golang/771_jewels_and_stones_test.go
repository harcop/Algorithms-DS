package leetcode

import "testing"

func TestNumJewelsInStonesExamples(t *testing.T) {
	if got := numJewelsInStones("aA", "aAAbbbb"); got != 3 {
		t.Fatalf("numJewelsInStones() = %d, want 3", got)
	}
	if got := numJewelsInStones("z", "ZZ"); got != 0 {
		t.Fatalf("numJewelsInStones() = %d, want 0", got)
	}
}
