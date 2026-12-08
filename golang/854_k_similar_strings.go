package leetcode

// LeetCode #854 - K-Similar Strings
//
// The first mismatch is fixed by swapping in a later character that belongs there.
func kSimilarity(s1 string, s2 string) int {
	if s1 == s2 {
		return 0
	}
	type step struct {
		word  string
		moves int
	}
	queue := []step{{s1, 0}}
	seen := map[string]bool{s1: true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		i := 0
		for cur.word[i] == s2[i] {
			i++
		}
		for j := i + 1; j < len(cur.word); j++ {
			if cur.word[j] != s2[i] || cur.word[j] == s2[j] {
				continue
			}
			next := swapChars(cur.word, i, j)
			if next == s2 {
				return cur.moves + 1
			}
			if seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, step{next, cur.moves + 1})
		}
	}
	return -1
}

func swapChars(word string, i, j int) string {
	buf := []byte(word)
	buf[i], buf[j] = buf[j], buf[i]
	return string(buf)
}
