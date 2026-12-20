package leetcode

// LeetCode #1025 - Divisor Game
//
// An even start can always leave an odd number, and every move from an odd number leaves an even one.
func divisorGame(n int) bool {
	return n%2 == 0
}
