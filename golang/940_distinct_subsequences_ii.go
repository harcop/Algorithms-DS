package leetcode

// LeetCode #940 - Distinct Subsequences II
//
// Adding a letter copies every subsequence so far, except the copies that already ended on that letter.
func distinctSubseqII(s string) int {
	const mod = 1_000_000_007
	var ending [26]int
	total := 0
	for i := 0; i < len(s); i++ {
		letter := s[i] - 'a'
		added := (total - ending[letter] + 1) % mod
		if added < 0 {
			added += mod
		}
		ending[letter] = (ending[letter] + added) % mod
		total = (total + added) % mod
	}
	return total
}
