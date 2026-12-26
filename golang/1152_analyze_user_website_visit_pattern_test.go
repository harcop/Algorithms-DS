package leetcode

import "testing"

func TestMostVisitedPatternExamples(t *testing.T) {
	got := mostVisitedPattern(
		[]string{"joe", "joe", "joe", "james", "james", "james", "james", "mary", "mary", "mary"},
		[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		[]string{"home", "about", "career", "home", "cart", "maps", "home", "home", "about", "career"},
	)
	if !sameOrderedStrings(got, []string{"home", "about", "career"}) {
		t.Fatalf("mostVisitedPattern() = %v, want [home about career]", got)
	}
	got = mostVisitedPattern([]string{"ua", "ua", "ua", "ub", "ub", "ub"}, []int{1, 2, 3, 4, 5, 6}, []string{"a", "b", "a", "a", "b", "c"})
	if !sameOrderedStrings(got, []string{"a", "b", "a"}) {
		t.Fatalf("mostVisitedPattern() = %v, want [a b a]", got)
	}
}
