package leetcode

import "strconv"

// LeetCode #1067 - Digit Count in Range
//
// Occurrences from 1 through high minus those through low-1 give the inclusive range, and digit DP counts each prefix.
func digitsCount(d int, low int, high int) int {
	return countDigitOccurrences(high, d) - countDigitOccurrences(low-1, d)
}

func countDigitOccurrences(n int, d int) int {
	if n <= 0 {
		return 0
	}
	digits := strconv.Itoa(n)
	type state struct {
		pos     int
		count   int
		started bool
		tight   bool
	}
	memo := map[state]int{}
	var walk func(int, int, bool, bool) int
	walk = func(pos int, count int, started bool, tight bool) int {
		if pos == len(digits) {
			return count
		}
		key := state{pos, count, started, tight}
		if cached, ok := memo[key]; ok {
			return cached
		}
		limit := 9
		if tight {
			limit = int(digits[pos] - '0')
		}
		total := 0
		for digit := 0; digit <= limit; digit++ {
			nextStarted := started || digit != 0
			nextCount := count
			if nextStarted && digit == d {
				nextCount++
			}
			total += walk(pos+1, nextCount, nextStarted, tight && digit == limit)
		}
		memo[key] = total
		return total
	}
	return walk(0, 0, false, true)
}
