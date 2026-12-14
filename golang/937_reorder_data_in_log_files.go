package leetcode

import (
	"sort"
	"strings"
)

// LeetCode #937 - Reorder Data in Log Files
//
// Letter logs are ordered by their contents, then by identifier, and digit logs keep their original order behind them.
func reorderLogFiles(logs []string) []string {
	letters := make([]string, 0)
	digits := make([]string, 0)
	for _, log := range logs {
		space := strings.IndexByte(log, ' ')
		if log[space+1] >= '0' && log[space+1] <= '9' {
			digits = append(digits, log)
			continue
		}
		letters = append(letters, log)
	}
	sort.Slice(letters, func(i, j int) bool {
		left := strings.IndexByte(letters[i], ' ')
		right := strings.IndexByte(letters[j], ' ')
		leftBody, rightBody := letters[i][left+1:], letters[j][right+1:]
		if leftBody != rightBody {
			return leftBody < rightBody
		}
		return letters[i][:left] < letters[j][:right]
	})
	return append(letters, digits...)
}
