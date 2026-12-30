package leetcode

// LeetCode #1223 - Dice Roll Simulation
//
// Each roll extends sequences by face and current run length, and a face stops once its run would pass rollMax.
func dieSimulator(n int, rollMax []int) int {
	const mod = 1_000_000_007
	dp := make([][][]int, n+1)
	for i := range dp {
		dp[i] = make([][]int, 6)
		for face := range dp[i] {
			dp[i][face] = make([]int, 16)
		}
	}
	for face := 0; face < 6; face++ {
		dp[1][face][1] = 1
	}
	for rolls := 2; rolls <= n; rolls++ {
		for prev := 0; prev < 6; prev++ {
			for run := 1; run <= rollMax[prev]; run++ {
				ways := dp[rolls-1][prev][run]
				if ways == 0 {
					continue
				}
				for next := 0; next < 6; next++ {
					if next == prev {
						if run < rollMax[next] {
							dp[rolls][next][run+1] = (dp[rolls][next][run+1] + ways) % mod
						}
						continue
					}
					dp[rolls][next][1] = (dp[rolls][next][1] + ways) % mod
				}
			}
		}
	}
	answer := 0
	for face := 0; face < 6; face++ {
		for run := 1; run <= rollMax[face]; run++ {
			answer = (answer + dp[n][face][run]) % mod
		}
	}
	return answer
}
