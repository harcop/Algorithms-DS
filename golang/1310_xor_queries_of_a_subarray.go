package leetcode

// LeetCode #1310 - XOR Queries of a Subarray
//
// Prefix xors cancel the values before each query, leaving the xor of the requested range.
func xorQueries(arr []int, queries [][]int) []int {
	prefix := make([]int, len(arr)+1)
	for i, value := range arr {
		prefix[i+1] = prefix[i] ^ value
	}
	answer := make([]int, len(queries))
	for i, query := range queries {
		answer[i] = prefix[query[1]+1] ^ prefix[query[0]]
	}
	return answer
}
