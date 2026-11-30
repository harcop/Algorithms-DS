package leetcode

// LeetCode #760 - Find Anagram Mappings
//
// Each value in the first array takes an unused index of that same value in the second.
func anagramMappings(a, b []int) []int {
	places := map[int][]int{}
	for i, value := range b {
		places[value] = append(places[value], i)
	}
	mapping := make([]int, len(a))
	for i, value := range a {
		spots := places[value]
		mapping[i] = spots[len(spots)-1]
		places[value] = spots[:len(spots)-1]
	}
	return mapping
}
