package leetcode

// LeetCode #887 - Super Egg Drop
//
// Each added drop covers one more floor plus every floor the remaining eggs could cover with one fewer drop.
func superEggDrop(k int, n int) int {
	covered := make([]int, k+1)
	drops := 0
	for covered[k] < n {
		drops++
		for eggs := k; eggs >= 1; eggs-- {
			covered[eggs] += covered[eggs-1] + 1
		}
	}
	return drops
}
