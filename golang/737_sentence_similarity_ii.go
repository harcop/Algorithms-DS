package leetcode

// LeetCode #737 - Sentence Similarity II
//
// Similar words are joined transitively, and words in the same position must land in the same group.
func areSentencesSimilarTwo(sentence1, sentence2 []string, similarPairs [][]string) bool {
	if len(sentence1) != len(sentence2) {
		return false
	}
	parent := map[string]string{}
	var find func(string) string
	find = func(word string) string {
		if _, ok := parent[word]; !ok {
			parent[word] = word
		}
		if parent[word] != word {
			parent[word] = find(parent[word])
		}
		return parent[word]
	}
	union := func(a, b string) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}
	for _, pair := range similarPairs {
		union(pair[0], pair[1])
	}
	for i := range sentence1 {
		if find(sentence1[i]) != find(sentence2[i]) {
			return false
		}
	}
	return true
}
