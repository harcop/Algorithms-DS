package leetcode

import "sort"

// LeetCode #1333 - Filter Restaurants by Vegan-Friendly, Price and Distance
//
// Restaurants that pass the filters are ordered by rating, then by id, both from highest to lowest.
func filterRestaurants(restaurants [][]int, veganFriendly int, maxPrice int, maxDistance int) []int {
	kept := [][]int{}
	for _, restaurant := range restaurants {
		if veganFriendly == 1 && restaurant[2] == 0 {
			continue
		}
		if restaurant[3] > maxPrice || restaurant[4] > maxDistance {
			continue
		}
		kept = append(kept, restaurant)
	}
	sort.Slice(kept, func(i, j int) bool {
		if kept[i][1] != kept[j][1] {
			return kept[i][1] > kept[j][1]
		}
		return kept[i][0] > kept[j][0]
	})
	answer := make([]int, len(kept))
	for i, restaurant := range kept {
		answer[i] = restaurant[0]
	}
	return answer
}
