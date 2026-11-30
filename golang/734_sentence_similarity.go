package leetcode

// LeetCode #734 - Sentence Similarity
//
// Words in the same position must be equal or listed as a similar pair.
func areSentencesSimilar(sentence1, sentence2 []string, similarPairs [][]string) bool {
	if len(sentence1) != len(sentence2) {
		return false
	}
	similar := map[string]map[string]bool{}
	for _, pair := range similarPairs {
		if similar[pair[0]] == nil {
			similar[pair[0]] = map[string]bool{}
		}
		if similar[pair[1]] == nil {
			similar[pair[1]] = map[string]bool{}
		}
		similar[pair[0]][pair[1]] = true
		similar[pair[1]][pair[0]] = true
	}
	for i := range sentence1 {
		if sentence1[i] == sentence2[i] {
			continue
		}
		if !similar[sentence1[i]][sentence2[i]] {
			return false
		}
	}
	return true
}
