package leetcode

import "sort"

// LeetCode #721 - Accounts Merge
//
// Emails that appear together are joined, and each connected group comes back under one name.
func accountsMerge(accounts [][]string) [][]string {
	parent := map[string]string{}
	owner := map[string]string{}
	var find func(string) string
	find = func(email string) string {
		if parent[email] != email {
			parent[email] = find(parent[email])
		}
		return parent[email]
	}
	union := func(a, b string) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}
	for _, account := range accounts {
		for _, email := range account[1:] {
			if _, ok := parent[email]; !ok {
				parent[email] = email
			}
			owner[email] = account[0]
		}
		for _, email := range account[2:] {
			union(account[1], email)
		}
	}
	groups := map[string][]string{}
	for email := range parent {
		root := find(email)
		groups[root] = append(groups[root], email)
	}
	out := make([][]string, 0, len(groups))
	for root, emails := range groups {
		sort.Strings(emails)
		row := make([]string, 0, len(emails)+1)
		row = append(row, owner[root])
		row = append(row, emails...)
		out = append(out, row)
	}
	return out
}
