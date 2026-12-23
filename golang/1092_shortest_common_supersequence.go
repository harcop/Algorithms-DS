package leetcode

// LeetCode #1092 - Shortest Common Supersequence
//
// The longest common subsequence is recovered first, and the leftover letters of both strings are filled around that shared core.
func shortestCommonSupersequence(str1 string, str2 string) string {
	n, m := len(str1), len(str2)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if str1[i] == str2[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
				continue
			}
			lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
		}
	}
	answer := make([]byte, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		if str1[i] == str2[j] {
			answer = append(answer, str1[i])
			i++
			j++
			continue
		}
		if lcs[i+1][j] >= lcs[i][j+1] {
			answer = append(answer, str1[i])
			i++
			continue
		}
		answer = append(answer, str2[j])
		j++
	}
	answer = append(answer, str1[i:]...)
	answer = append(answer, str2[j:]...)
	return string(answer)
}
