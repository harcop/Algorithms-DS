package leetcode

import (
	"strconv"
	"strings"
)

// LeetCode #1169 - Invalid Transactions
//
// A transaction is invalid when the amount is over 1000, or the same name appears in another city within 60 minutes.
func invalidTransactions(transactions []string) []string {
	type record struct {
		time  int
		city  string
		index int
	}
	byName := map[string][]record{}
	invalid := map[int]bool{}
	for i, raw := range transactions {
		parts := strings.Split(raw, ",")
		time, _ := strconv.Atoi(parts[1])
		amount, _ := strconv.Atoi(parts[2])
		city := parts[3]
		if amount > 1000 {
			invalid[i] = true
		}
		for _, earlier := range byName[parts[0]] {
			delta := time - earlier.time
			if delta < 0 {
				delta = -delta
			}
			if earlier.city != city && delta <= 60 {
				invalid[i] = true
				invalid[earlier.index] = true
			}
		}
		byName[parts[0]] = append(byName[parts[0]], record{time, city, i})
	}
	answer := []string{}
	for i, raw := range transactions {
		if invalid[i] {
			answer = append(answer, raw)
		}
	}
	return answer
}
