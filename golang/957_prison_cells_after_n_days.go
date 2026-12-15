package leetcode

// LeetCode #957 - Prison Cells After N Days
//
// Both ends stay empty after the first day, so the remaining states cycle and n jumps ahead by that period.
func prisonAfterNDays(cells []int, n int) []int {
	state := append([]int(nil), cells...)
	seen := map[int]int{}
	order := make([][]int, 0)
	for day := 0; day < n; day++ {
		key := cellMask(state)
		if prev, ok := seen[key]; ok {
			cycle := day - prev
			return order[prev+(n-prev)%cycle]
		}
		seen[key] = len(order)
		order = append(order, append([]int(nil), state...))
		next := make([]int, 8)
		for i := 1; i < 7; i++ {
			if state[i-1] == state[i+1] {
				next[i] = 1
			}
		}
		state = next
	}
	return state
}

func cellMask(cells []int) int {
	mask := 0
	for _, cell := range cells {
		mask = mask<<1 | cell
	}
	return mask
}
