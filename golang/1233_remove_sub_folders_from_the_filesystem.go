package leetcode

import "sort"

// LeetCode #1233 - Remove Sub-Folders from the Filesystem
//
// Sorted paths keep a folder only when it does not sit under the last folder that was kept.
func removeSubfolders(folder []string) []string {
	sort.Strings(folder)
	answer := []string{folder[0]}
	for _, path := range folder[1:] {
		parent := answer[len(answer)-1]
		if len(path) > len(parent) && path[:len(parent)] == parent && path[len(parent)] == '/' {
			continue
		}
		answer = append(answer, path)
	}
	return answer
}
