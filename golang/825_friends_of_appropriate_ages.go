package leetcode

// LeetCode #825 - Friends Of Appropriate Ages
//
// A person sends a request only to someone no older than they are and older than half their age plus seven.
func numFriendRequests(ages []int) int {
	var count [121]int
	for _, age := range ages {
		count[age]++
	}
	total := 0
	for ageA := 1; ageA <= 120; ageA++ {
		if count[ageA] == 0 {
			continue
		}
		for ageB := 1; ageB <= ageA; ageB++ {
			if count[ageB] == 0 || ageB <= ageA/2+7 {
				continue
			}
			if ageB > 100 && ageA < 100 {
				continue
			}
			total += count[ageA] * count[ageB]
			if ageA == ageB {
				total -= count[ageA]
			}
		}
	}
	return total
}
