package leetcode

import "testing"

func TestCommonCharsExamples(t *testing.T) {
	got := commonChars([]string{"bella", "label", "roller"})
	if !sameStrings(got, []string{"e", "l", "l"}) {
		t.Fatalf("commonChars() = %v, want [e l l]", got)
	}
	got = commonChars([]string{"cool", "lock", "cook"})
	if !sameStrings(got, []string{"c", "o"}) {
		t.Fatalf("commonChars() = %v, want [c o]", got)
	}
}
