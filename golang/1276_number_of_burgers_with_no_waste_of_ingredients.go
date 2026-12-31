package leetcode

// LeetCode #1276 - Number of Burgers with No Waste of Ingredients
//
// Each jumbo burger uses two extra tomato slices, so the leftover tomatoes after two per cheese determine the jumbo count.
func numOfBurgers(tomatoSlices int, cheeseSlices int) []int {
	if tomatoSlices%2 == 1 {
		return []int{}
	}
	jumbo := tomatoSlices/2 - cheeseSlices
	small := cheeseSlices - jumbo
	if jumbo < 0 || small < 0 {
		return []int{}
	}
	return []int{jumbo, small}
}
