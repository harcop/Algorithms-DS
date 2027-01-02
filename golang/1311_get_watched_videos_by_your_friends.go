package leetcode

import "sort"

// LeetCode #1311 - Get Watched Videos by Your Friends
//
// Breadth-first search finds the people at the requested friendship level, and their videos are ordered by frequency and name.
func watchedVideosByFriends(watchedVideos [][]string, friends [][]int, id int, level int) []string {
	seen := make([]bool, len(friends))
	seen[id] = true
	queue := []int{id}
	for level > 0 && len(queue) > 0 {
		level--
		next := []int{}
		for _, person := range queue {
			for _, friend := range friends[person] {
				if seen[friend] {
					continue
				}
				seen[friend] = true
				next = append(next, friend)
			}
		}
		queue = next
	}
	freq := map[string]int{}
	for _, person := range queue {
		for _, video := range watchedVideos[person] {
			freq[video]++
		}
	}
	answer := make([]string, 0, len(freq))
	for video := range freq {
		answer = append(answer, video)
	}
	sort.Slice(answer, func(i, j int) bool {
		if freq[answer[i]] != freq[answer[j]] {
			return freq[answer[i]] < freq[answer[j]]
		}
		return answer[i] < answer[j]
	})
	return answer
}
