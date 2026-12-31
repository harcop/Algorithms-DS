package leetcode

import (
	"sort"
	"strings"
)

// LeetCode #1258 - Synonymous Sentences
//
// Synonyms are grouped together, and every choice of a group word is expanded into a sorted sentence.
func generateSentences(synonyms [][]string, text string) []string {
	parent := map[string]string{}
	var find func(string) string
	find = func(word string) string {
		if parent[word] == "" {
			parent[word] = word
		}
		if parent[word] != word {
			parent[word] = find(parent[word])
		}
		return parent[word]
	}
	for _, pair := range synonyms {
		parent[find(pair[0])] = find(pair[1])
	}
	groups := map[string][]string{}
	for word := range parent {
		root := find(word)
		groups[root] = append(groups[root], word)
	}
	for root := range groups {
		sort.Strings(groups[root])
	}
	words := strings.Split(text, " ")
	answer := []string{}
	var build func(int, []string)
	build = func(index int, current []string) {
		if index == len(words) {
			answer = append(answer, strings.Join(current, " "))
			return
		}
		choices := []string{words[index]}
		if root, ok := parent[words[index]]; ok {
			choices = groups[find(root)]
		}
		for _, choice := range choices {
			build(index+1, append(current, choice))
		}
	}
	build(0, nil)
	sort.Strings(answer)
	return answer
}
