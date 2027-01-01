package leetcode

// LeetCode #1282 - Group the People Given the Group Size They Belong To
//
// People with the same group size wait together, and a group is closed as soon as it is full.
func groupThePeople(groupSizes []int) [][]int {
	waiting := map[int][]int{}
	groups := [][]int{}
	for person, size := range groupSizes {
		waiting[size] = append(waiting[size], person)
		if len(waiting[size]) == size {
			groups = append(groups, waiting[size])
			waiting[size] = nil
		}
	}
	return groups
}
