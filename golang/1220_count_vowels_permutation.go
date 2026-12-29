package leetcode

// LeetCode #1220 - Count Vowels Permutation
//
// Each length counts strings ending in every vowel by adding the counts of the vowels allowed before it.
func countVowelPermutation(n int) int {
	const mod = 1_000_000_007
	a, e, i, o, u := 1, 1, 1, 1, 1
	for length := 2; length <= n; length++ {
		a, e, i, o, u = (e+i+u)%mod, (a+i)%mod, (e+o)%mod, i, (i+o)%mod
	}
	return (a + e + i + o + u) % mod
}
