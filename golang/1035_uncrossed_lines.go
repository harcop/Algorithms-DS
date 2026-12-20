package leetcode

// LeetCode #1035 - Uncrossed Lines
//
// Equal values can be joined when the earlier prefixes already agree, which is the longest common subsequence.
func maxUncrossedLines(nums1 []int, nums2 []int) int {
	lines := make([][]int, len(nums1)+1)
	for i := range lines {
		lines[i] = make([]int, len(nums2)+1)
	}
	for i := 1; i <= len(nums1); i++ {
		for j := 1; j <= len(nums2); j++ {
			if nums1[i-1] == nums2[j-1] {
				lines[i][j] = lines[i-1][j-1] + 1
				continue
			}
			lines[i][j] = max(lines[i-1][j], lines[i][j-1])
		}
	}
	return lines[len(nums1)][len(nums2)]
}
