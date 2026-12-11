package leetcode

// LeetCode #898 - Bitwise ORs of Subarrays
//
// Each position keeps the distinct ORs of the subarrays that end there, and a new value only adds bits.
func subarrayBitwiseORs(arr []int) int {
	seen := map[int]bool{}
	current := map[int]bool{}
	for _, value := range arr {
		next := map[int]bool{value: true}
		for prefix := range current {
			next[prefix|value] = true
		}
		current = next
		for result := range current {
			seen[result] = true
		}
	}
	return len(seen)
}
