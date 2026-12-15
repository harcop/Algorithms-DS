package leetcode

import "strings"

// LeetCode #943 - Find the Shortest Superstring
//
// Words already inside another are dropped, then the path that reuses the most suffix-prefix overlap is the shortest cover.
func shortestSuperstring(words []string) string {
	kept := make([]string, 0, len(words))
	for i, word := range words {
		inside := false
		for j, other := range words {
			if i != j && strings.Contains(other, word) {
				inside = true
				break
			}
		}
		if !inside {
			kept = append(kept, word)
		}
	}
	words = kept
	n := len(words)
	overlap := make([][]int, n)
	for i := 0; i < n; i++ {
		overlap[i] = make([]int, n)
		for j := 0; j < n; j++ {
			if i != j {
				overlap[i][j] = suffixPrefixOverlap(words[i], words[j])
			}
		}
	}
	full := 1 << n
	saved := make([][]int, full)
	parent := make([][]int, full)
	for mask := 0; mask < full; mask++ {
		saved[mask] = make([]int, n)
		parent[mask] = make([]int, n)
		for i := 0; i < n; i++ {
			saved[mask][i] = -1
			parent[mask][i] = -1
		}
	}
	for i := 0; i < n; i++ {
		saved[1<<i][i] = 0
	}
	for mask := 0; mask < full; mask++ {
		for last := 0; last < n; last++ {
			if saved[mask][last] < 0 {
				continue
			}
			for next := 0; next < n; next++ {
				if mask&(1<<next) != 0 {
					continue
				}
				nextMask := mask | (1 << next)
				gain := saved[mask][last] + overlap[last][next]
				if gain > saved[nextMask][next] {
					saved[nextMask][next] = gain
					parent[nextMask][next] = last
				}
			}
		}
	}
	best, end := -1, 0
	all := full - 1
	for i := 0; i < n; i++ {
		if saved[all][i] > best {
			best = saved[all][i]
			end = i
		}
	}
	order := make([]int, 0, n)
	for mask := all; end != -1; {
		order = append(order, end)
		prev := parent[mask][end]
		mask &^= 1 << end
		end = prev
	}
	for left, right := 0, len(order)-1; left < right; left, right = left+1, right-1 {
		order[left], order[right] = order[right], order[left]
	}
	text := words[order[0]]
	for i := 1; i < n; i++ {
		shared := overlap[order[i-1]][order[i]]
		text += words[order[i]][shared:]
	}
	return text
}

func suffixPrefixOverlap(left, right string) int {
	limit := len(left)
	if len(right) < limit {
		limit = len(right)
	}
	for length := limit; length > 0; length-- {
		if left[len(left)-length:] == right[:length] {
			return length
		}
	}
	return 0
}
