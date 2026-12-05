package leetcode

import "strconv"
import "strings"

// LeetCode #811 - Subdomain Visit Count
//
// Each visit is added to the full domain and to every shorter domain inside it.
func subdomainVisits(cpdomains []string) []string {
	count := map[string]int{}
	for _, item := range cpdomains {
		space := strings.IndexByte(item, ' ')
		visits, _ := strconv.Atoi(item[:space])
		domain := item[space+1:]
		for {
			count[domain] += visits
			dot := strings.IndexByte(domain, '.')
			if dot < 0 {
				break
			}
			domain = domain[dot+1:]
		}
	}
	out := make([]string, 0, len(count))
	for domain, visits := range count {
		out = append(out, strconv.Itoa(visits)+" "+domain)
	}
	return out
}
