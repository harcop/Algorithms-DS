package leetcode

import "testing"

func TestSmallestSufficientTeamExamples(t *testing.T) {
	skills := []string{"java", "nodejs", "reactjs"}
	people := [][]string{{"java"}, {"nodejs"}, {"nodejs", "reactjs"}}
	if got := smallestSufficientTeam(skills, people); !validSufficientTeam(skills, people, got, 2) {
		t.Fatalf("smallestSufficientTeam() = %v, want a team of size 2", got)
	}
	skills = []string{"algorithms", "math", "java", "reactjs", "csharp", "aws"}
	people = [][]string{{"algorithms", "math", "java"}, {"algorithms", "math", "reactjs"}, {"java", "csharp", "aws"}, {"reactjs", "csharp"}, {"csharp", "math"}, {"aws", "java"}}
	if got := smallestSufficientTeam(skills, people); !validSufficientTeam(skills, people, got, 2) {
		t.Fatalf("smallestSufficientTeam() = %v, want a team of size 2", got)
	}
}

func validSufficientTeam(skills []string, people [][]string, team []int, size int) bool {
	if len(team) != size {
		return false
	}
	have := map[string]bool{}
	used := map[int]bool{}
	for _, person := range team {
		if person < 0 || person >= len(people) || used[person] {
			return false
		}
		used[person] = true
		for _, skill := range people[person] {
			have[skill] = true
		}
	}
	for _, skill := range skills {
		if !have[skill] {
			return false
		}
	}
	return true
}
