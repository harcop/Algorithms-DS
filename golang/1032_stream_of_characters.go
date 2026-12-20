package leetcode

// LeetCode #1032 - Stream of Characters
//
// Words are stored backward, and each new letter walks that trie from the newest letter toward the older ones.
type streamTrieNode struct {
	next [26]*streamTrieNode
	end  bool
}

type StreamChecker struct {
	root   *streamTrieNode
	stream []byte
	limit  int
}

func NewStreamChecker(words []string) StreamChecker {
	root := &streamTrieNode{}
	limit := 0
	for _, word := range words {
		if len(word) > limit {
			limit = len(word)
		}
		node := root
		for i := len(word) - 1; i >= 0; i-- {
			index := word[i] - 'a'
			if node.next[index] == nil {
				node.next[index] = &streamTrieNode{}
			}
			node = node.next[index]
		}
		node.end = true
	}
	return StreamChecker{root: root, limit: limit}
}

func (checker *StreamChecker) Query(letter byte) bool {
	checker.stream = append(checker.stream, letter)
	if len(checker.stream) > checker.limit {
		checker.stream = checker.stream[len(checker.stream)-checker.limit:]
	}
	node := checker.root
	for i := len(checker.stream) - 1; i >= 0; i-- {
		index := checker.stream[i] - 'a'
		if node.next[index] == nil {
			return false
		}
		node = node.next[index]
		if node.end {
			return true
		}
	}
	return false
}
