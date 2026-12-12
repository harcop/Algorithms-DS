package leetcode

// LeetCode #920 - Number of Music Playlists
//
// A playlist of length i with j songs either introduces a new song or repeats one that already has k others beside it.
func numMusicPlaylists(n int, goal int, k int) int {
	const mod = 1_000_000_007
	ways := make([][]int, goal+1)
	for length := range ways {
		ways[length] = make([]int, n+1)
	}
	ways[0][0] = 1
	for length := 1; length <= goal; length++ {
		for songs := 1; songs <= n; songs++ {
			ways[length][songs] = ways[length-1][songs-1] * (n - songs + 1) % mod
			if songs > k {
				ways[length][songs] = (ways[length][songs] + ways[length-1][songs]*(songs-k)) % mod
			}
		}
	}
	return ways[goal][n]
}
