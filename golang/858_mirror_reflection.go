package leetcode

// LeetCode #858 - Mirror Reflection
//
// Shared factors of two cancel, and the remaining parities pick the first corner the ray meets.
func mirrorReflection(p int, q int) int {
	for p%2 == 0 && q%2 == 0 {
		p /= 2
		q /= 2
	}
	if p%2 == 0 {
		return 2
	}
	if q%2 == 0 {
		return 0
	}
	return 1
}
