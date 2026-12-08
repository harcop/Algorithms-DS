package leetcode

// LeetCode #843 - Guess the Word
//
// Each guess keeps the words that share its match count, choosing the guess that splits them most evenly.
type WordGuesser interface {
	Guess(word string) int
}

func findSecretWord(words []string, master WordGuesser) {
	remaining := append([]string(nil), words...)
	for len(remaining) > 0 {
		guess := narrowestGuess(remaining)
		matches := master.Guess(guess)
		if matches == len(guess) {
			return
		}
		filtered := remaining[:0]
		for _, word := range remaining {
			if secretMatches(guess, word) == matches {
				filtered = append(filtered, word)
			}
		}
		remaining = filtered
	}
}

func narrowestGuess(words []string) string {
	best := words[0]
	bestWorst := len(words) + 1
	for _, candidate := range words {
		var groups [7]int
		for _, other := range words {
			groups[secretMatches(candidate, other)]++
		}
		worst := 0
		for _, size := range groups {
			worst = max(worst, size)
		}
		if worst < bestWorst {
			bestWorst = worst
			best = candidate
		}
	}
	return best
}

func secretMatches(a, b string) int {
	matches := 0
	for i := range a {
		if a[i] == b[i] {
			matches++
		}
	}
	return matches
}
