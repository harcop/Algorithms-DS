package leetcode

import "sort"

// LeetCode #911 - Online Election
//
// The leader is stored after every vote, and a query takes the latest time that has already passed.
type TopVotedCandidate struct {
	times []int
	lead  []int
}

func NewTopVotedCandidate(persons []int, times []int) TopVotedCandidate {
	votes := map[int]int{}
	lead := make([]int, len(persons))
	bestPerson, bestVotes := -1, 0
	for i, person := range persons {
		votes[person]++
		if votes[person] >= bestVotes {
			bestVotes = votes[person]
			bestPerson = person
		}
		lead[i] = bestPerson
	}
	return TopVotedCandidate{times: times, lead: lead}
}

func (c *TopVotedCandidate) Q(t int) int {
	index := sort.Search(len(c.times), func(i int) bool { return c.times[i] > t }) - 1
	return c.lead[index]
}
