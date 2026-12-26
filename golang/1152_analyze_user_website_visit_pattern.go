package leetcode

import "sort"

// LeetCode #1152 - Analyze User Website Visit Pattern
//
// Each user's visits are ordered by time, every distinct triple is counted once per user, and the most common triple wins ties by name.
func mostVisitedPattern(username []string, timestamp []int, website []string) []string {
	type visit struct {
		time int
		site string
	}
	byUser := map[string][]visit{}
	for i, user := range username {
		byUser[user] = append(byUser[user], visit{timestamp[i], website[i]})
	}
	score := map[[3]string]int{}
	for _, visits := range byUser {
		sort.Slice(visits, func(i, j int) bool {
			return visits[i].time < visits[j].time
		})
		seen := map[[3]string]bool{}
		for i := 0; i < len(visits); i++ {
			for j := i + 1; j < len(visits); j++ {
				for k := j + 1; k < len(visits); k++ {
					pattern := [3]string{visits[i].site, visits[j].site, visits[k].site}
					if seen[pattern] {
						continue
					}
					seen[pattern] = true
					score[pattern]++
				}
			}
		}
	}
	best := [3]string{}
	bestScore := 0
	for pattern, count := range score {
		if count > bestScore || (count == bestScore && lessPattern(pattern, best)) {
			best = pattern
			bestScore = count
		}
	}
	return []string{best[0], best[1], best[2]}
}

func lessPattern(left, right [3]string) bool {
	for i := 0; i < 3; i++ {
		if left[i] == right[i] {
			continue
		}
		return left[i] < right[i]
	}
	return false
}
