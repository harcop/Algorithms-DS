package leetcode

// LeetCode #997 - Find the Town Judge
//
// The judge is trusted by everyone else and trusts nobody, so that person's score is n - 1.
func findJudge(n int, trust [][]int) int {
	score := make([]int, n+1)
	for _, pair := range trust {
		score[pair[0]]--
		score[pair[1]]++
	}
	for person := 1; person <= n; person++ {
		if score[person] == n-1 {
			return person
		}
	}
	return -1
}
