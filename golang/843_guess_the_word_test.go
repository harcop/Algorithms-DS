package leetcode

import "testing"

func TestFindSecretWordExamples(t *testing.T) {
	words := []string{"acckzz", "ccbazz", "eiowzz", "abcczz"}
	master := &secretDictionary{secret: "acckzz"}
	findSecretWord(words, master)
	if !master.found || master.guesses > 10 {
		t.Fatalf("findSecretWord() guesses = %d, found %v", master.guesses, master.found)
	}
	words = []string{"hamada", "khaled"}
	master = &secretDictionary{secret: "hamada"}
	findSecretWord(words, master)
	if !master.found || master.guesses > 10 {
		t.Fatalf("findSecretWord() guesses = %d, found %v", master.guesses, master.found)
	}
}

type secretDictionary struct {
	secret  string
	guesses int
	found   bool
}

func (d *secretDictionary) Guess(word string) int {
	d.guesses++
	matches := secretMatches(word, d.secret)
	if matches == len(d.secret) {
		d.found = true
	}
	return matches
}
