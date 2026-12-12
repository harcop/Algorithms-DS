package leetcode

import "testing"

func TestTopVotedCandidateExample(t *testing.T) {
	election := NewTopVotedCandidate([]int{0, 1, 1, 0, 0, 1, 0}, []int{0, 5, 10, 15, 20, 25, 30})
	got := []int{election.Q(3), election.Q(12), election.Q(25), election.Q(15), election.Q(24), election.Q(8)}
	want := []int{0, 1, 1, 0, 0, 1}
	if !sameInts(got, want) {
		t.Fatalf("TopVotedCandidate = %v, want %v", got, want)
	}
}
