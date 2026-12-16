package leetcode

import "math/big"

// LeetCode #972 - Equal Rational Numbers
//
// The integer, the fixed decimals, and the repeating block are added as exact fractions.
func isRationalEqual(s string, t string) bool {
	return parseRational(s).Cmp(parseRational(t)) == 0
}

func parseRational(s string) *big.Rat {
	integer := int64(0)
	index := 0
	for index < len(s) && s[index] != '.' {
		integer = integer*10 + int64(s[index]-'0')
		index++
	}
	value := big.NewRat(integer, 1)
	if index == len(s) {
		return value
	}
	index++
	fixed := ""
	repeat := ""
	for index < len(s) && s[index] != '(' {
		fixed += string(s[index])
		index++
	}
	if index < len(s) && s[index] == '(' {
		index++
		for s[index] != ')' {
			repeat += string(s[index])
			index++
		}
	}
	if fixed != "" {
		numerator, _ := new(big.Int).SetString(fixed, 10)
		denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(fixed))), nil)
		value.Add(value, new(big.Rat).SetFrac(numerator, denominator))
	}
	if repeat != "" {
		numerator, _ := new(big.Int).SetString(repeat, 10)
		scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(repeat))), nil)
		scale.Sub(scale, big.NewInt(1))
		if fixed != "" {
			shift := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(fixed))), nil)
			scale.Mul(scale, shift)
		}
		value.Add(value, new(big.Rat).SetFrac(numerator, scale))
	}
	return value
}
