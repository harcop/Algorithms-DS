package leetcode

// LeetCode #1257 - Smallest Common Region
//
// Every region records its parent, and the first shared ancestor of the two regions is the smallest common container.
func findSmallestRegion(regions [][]string, region1 string, region2 string) string {
	parent := map[string]string{}
	for _, group := range regions {
		for _, child := range group[1:] {
			parent[child] = group[0]
		}
	}
	seen := map[string]bool{region1: true}
	for region1 != "" {
		region1 = parent[region1]
		if region1 != "" {
			seen[region1] = true
		}
	}
	for !seen[region2] {
		region2 = parent[region2]
	}
	return region2
}
