package leetcode

import "strings"

// LeetCode #1108 - Defanging an IP Address
//
// Every period in the address is replaced with the bracketed form.
func defangIPaddr(address string) string {
	return strings.ReplaceAll(address, ".", "[.]")
}
