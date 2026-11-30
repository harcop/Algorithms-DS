package leetcode

// LeetCode #752 - Open the Lock
//
// Each wheel turns one slot, and a breadth-first search avoids every deadend.
func openLock(deadends []string, target string) int {
	blocked := map[string]bool{}
	for _, code := range deadends {
		blocked[code] = true
	}
	if blocked["0000"] {
		return -1
	}
	if target == "0000" {
		return 0
	}
	type step struct {
		code string
		dist int
	}
	queue := []step{{"0000", 0}}
	seen := map[string]bool{"0000": true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		wheels := []byte(cur.code)
		for i := 0; i < 4; i++ {
			original := wheels[i]
			for _, turn := range []int{-1, 1} {
				wheels[i] = byte('0' + (int(original-'0')+turn+10)%10)
				next := string(wheels)
				if seen[next] || blocked[next] {
					continue
				}
				if next == target {
					return cur.dist + 1
				}
				seen[next] = true
				queue = append(queue, step{next, cur.dist + 1})
			}
			wheels[i] = original
		}
	}
	return -1
}
