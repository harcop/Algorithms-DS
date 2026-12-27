package leetcode

import "sort"

// LeetCode #1170 - Compare Strings by Frequency of the Smallest Character
//
// Each word score is the count of its smallest letter, and a query counts the words whose score is larger.
func numSmallerByFrequency(queries []string, words []string) []int {
	scores := make([]int, len(words))
	for i, word := range words {
		scores[i] = smallestLetterFrequency(word)
	}
	sort.Ints(scores)
	answer := make([]int, len(queries))
	for i, query := range queries {
		need := smallestLetterFrequency(query)
		left, right := 0, len(scores)
		for left < right {
			mid := (left + right) / 2
			if scores[mid] > need {
				right = mid
				continue
			}
			left = mid + 1
		}
		answer[i] = len(scores) - left
	}
	return answer
}

func smallestLetterFrequency(word string) int {
	count := [26]int{}
	for i := 0; i < len(word); i++ {
		count[word[i]-'a']++
	}
	for _, value := range count {
		if value > 0 {
			return value
		}
	}
	return 0
}
