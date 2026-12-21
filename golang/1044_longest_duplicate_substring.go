package leetcode

// LeetCode #1044 - Longest Duplicate Substring
//
// The length is binary searched, and a rolling hash finds a repeated window of that length.
func longestDupSubstring(s string) string {
	best := ""
	low, high := 1, len(s)-1
	for low <= high {
		mid := (low + high) / 2
		if found := duplicateOfLength(s, mid); found != "" {
			best = found
			low = mid + 1
			continue
		}
		high = mid - 1
	}
	return best
}

func duplicateOfLength(s string, length int) string {
	const (
		base1 = uint64(26)
		mod1  = uint64(1_000_000_007)
		base2 = uint64(31)
		mod2  = uint64(1_000_000_009)
	)
	pow1, pow2 := uint64(1), uint64(1)
	for i := 1; i < length; i++ {
		pow1 = pow1 * base1 % mod1
		pow2 = pow2 * base2 % mod2
	}
	hash1, hash2 := uint64(0), uint64(0)
	for i := 0; i < length; i++ {
		hash1 = (hash1*base1 + uint64(s[i]-'a'+1)) % mod1
		hash2 = (hash2*base2 + uint64(s[i]-'a'+1)) % mod2
	}
	seen := map[[2]uint64]int{{hash1, hash2}: 0}
	for i := length; i < len(s); i++ {
		left := uint64(s[i-length] - 'a' + 1)
		hash1 = (hash1 + mod1 - left*pow1%mod1) % mod1
		hash1 = (hash1*base1 + uint64(s[i]-'a'+1)) % mod1
		hash2 = (hash2 + mod2 - left*pow2%mod2) % mod2
		hash2 = (hash2*base2 + uint64(s[i]-'a'+1)) % mod2
		start := i - length + 1
		key := [2]uint64{hash1, hash2}
		earlier, found := seen[key]
		if found && s[earlier:earlier+length] == s[start:start+length] {
			return s[start : start+length]
		}
		if !found {
			seen[key] = start
		}
	}
	return ""
}
