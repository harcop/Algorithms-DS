package leetcode

import "sort"

// LeetCode #975 - Odd Even Jumps
//
// From the right, an odd jump takes the next higher-or-equal value and an even jump takes the next lower-or-equal value.
func oddEvenJumps(arr []int) int {
	n := len(arr)
	odd := make([]bool, n)
	even := make([]bool, n)
	odd[n-1], even[n-1] = true, true
	values := []int{arr[n-1]}
	indexOf := map[int]int{arr[n-1]: n - 1}
	for i := n - 2; i >= 0; i-- {
		higher := sort.SearchInts(values, arr[i])
		if higher < len(values) {
			odd[i] = even[indexOf[values[higher]]]
		}
		lower := sort.Search(len(values), func(j int) bool { return values[j] > arr[i] }) - 1
		if lower >= 0 {
			even[i] = odd[indexOf[values[lower]]]
		}
		at := sort.SearchInts(values, arr[i])
		if at == len(values) || values[at] != arr[i] {
			values = append(values, 0)
			copy(values[at+1:], values[at:])
			values[at] = arr[i]
		}
		indexOf[arr[i]] = i
	}
	starts := 0
	for _, reachable := range odd {
		if reachable {
			starts++
		}
	}
	return starts
}
