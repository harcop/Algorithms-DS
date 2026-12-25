package leetcode

// LeetCode #1125 - Smallest Sufficient Team
//
// Each skill set is a bitmask, and the smallest team for every mask is built by adding one person at a time.
func smallestSufficientTeam(reqSkills []string, people [][]string) []int {
	skillIndex := map[string]int{}
	for i, skill := range reqSkills {
		skillIndex[skill] = i
	}
	masks := make([]int, len(people))
	for i, skills := range people {
		for _, skill := range skills {
			masks[i] |= 1 << skillIndex[skill]
		}
	}
	full := 1 << len(reqSkills)
	best := make([]int, full)
	lastPerson := make([]int, full)
	previous := make([]int, full)
	for mask := range best {
		best[mask] = len(people) + 1
	}
	best[0] = 0
	for mask := 0; mask < full; mask++ {
		if best[mask] > len(people) {
			continue
		}
		for person, personMask := range masks {
			next := mask | personMask
			if best[mask]+1 < best[next] {
				best[next] = best[mask] + 1
				lastPerson[next] = person
				previous[next] = mask
			}
		}
	}
	team := []int{}
	for mask := full - 1; mask != 0; mask = previous[mask] {
		team = append(team, lastPerson[mask])
	}
	return team
}
