package leetcode

import "testing"

func TestDistributeCandiesToPeopleExamples(t *testing.T) {
	if got := distributeCandiesToPeople(7, 4); !sameInts(got, []int{1, 2, 3, 1}) {
		t.Fatalf("distributeCandiesToPeople() = %v, want [1 2 3 1]", got)
	}
	if got := distributeCandiesToPeople(10, 3); !sameInts(got, []int{5, 2, 3}) {
		t.Fatalf("distributeCandiesToPeople() = %v, want [5 2 3]", got)
	}
}
