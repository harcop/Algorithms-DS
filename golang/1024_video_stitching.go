package leetcode

import "sort"

// LeetCode #1024 - Video Stitching
//
// From the stretch already covered, the next clip is the one that reaches farthest, and the cover fails when nothing extends it.
func videoStitching(clips [][]int, time int) int {
	sort.Slice(clips, func(i, j int) bool {
		return clips[i][0] < clips[j][0]
	})
	used, covered, index := 0, 0, 0
	for covered < time {
		farthest := covered
		for index < len(clips) && clips[index][0] <= covered {
			farthest = max(farthest, clips[index][1])
			index++
		}
		if farthest == covered {
			return -1
		}
		used++
		covered = farthest
	}
	return used
}
