package leetcode

import "testing"

func TestGroupThePeopleExamples(t *testing.T) {
	sizes := []int{3, 3, 3, 3, 3, 1, 3}
	if got := groupThePeople(sizes); !validPeopleGroups(sizes, got) {
		t.Fatalf("groupThePeople() = %v, want a valid grouping", got)
	}
	sizes = []int{2, 1, 3, 3, 3, 2}
	if got := groupThePeople(sizes); !validPeopleGroups(sizes, got) {
		t.Fatalf("groupThePeople() = %v, want a valid grouping", got)
	}
}

func validPeopleGroups(groupSizes []int, groups [][]int) bool {
	seen := make([]bool, len(groupSizes))
	for _, group := range groups {
		if len(group) == 0 {
			return false
		}
		size := groupSizes[group[0]]
		if len(group) != size {
			return false
		}
		for _, person := range group {
			if person < 0 || person >= len(groupSizes) || seen[person] || groupSizes[person] != size {
				return false
			}
			seen[person] = true
		}
	}
	for _, used := range seen {
		if !used {
			return false
		}
	}
	return true
}
