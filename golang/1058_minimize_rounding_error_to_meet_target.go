package leetcode

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// LeetCode #1058 - Minimize Rounding Error to Meet Target
//
// Prices with the largest fractional parts are rounded up until the target is met, and that choice keeps the total error smallest.
func minimizeError(prices []string, target int) string {
	floorSum := 0
	fractions := []int{}
	for _, price := range prices {
		whole, fraction := splitPrice(price)
		floorSum += whole
		if fraction > 0 {
			fractions = append(fractions, fraction)
		}
	}
	needUp := target - floorSum
	if needUp < 0 || needUp > len(fractions) {
		return "-1"
	}
	sort.Sort(sort.Reverse(sort.IntSlice(fractions)))
	errorMillis := 0
	for i, fraction := range fractions {
		if i < needUp {
			errorMillis += 1000 - fraction
			continue
		}
		errorMillis += fraction
	}
	return fmt.Sprintf("%d.%03d", errorMillis/1000, errorMillis%1000)
}

func splitPrice(price string) (int, int) {
	parts := strings.Split(price, ".")
	whole, _ := strconv.Atoi(parts[0])
	fraction, _ := strconv.Atoi(parts[1])
	return whole, fraction
}
