package leetcode

// LeetCode #810 - Chalkboard XOR Game
//
// Alice wins when the numbers already xor to zero, or when an even count leaves her a safe reply.
func xorGame(nums []int) bool {
	if len(nums)%2 == 0 {
		return true
	}
	xor := 0
	for _, value := range nums {
		xor ^= value
	}
	return xor == 0
}
