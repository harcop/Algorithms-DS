package leetcode

// LeetCode #927 - Three Equal Parts
//
// The ones split into three equal groups, and each group must copy the third part including its trailing zeros.
func threeEqualParts(arr []int) []int {
	ones := make([]int, 0)
	for i, bit := range arr {
		if bit == 1 {
			ones = append(ones, i)
		}
	}
	if len(ones) == 0 {
		return []int{0, len(arr) - 1}
	}
	if len(ones)%3 != 0 {
		return []int{-1, -1}
	}
	group := len(ones) / 3
	first, second, third := ones[0], ones[group], ones[2*group]
	width := len(arr) - third
	if first+width > second || second+width > third {
		return []int{-1, -1}
	}
	for offset := 0; offset < width; offset++ {
		bit := arr[third+offset]
		if arr[first+offset] != bit || arr[second+offset] != bit {
			return []int{-1, -1}
		}
	}
	return []int{first + width - 1, second + width}
}
