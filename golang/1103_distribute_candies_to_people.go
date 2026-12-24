package leetcode

// LeetCode #1103 - Distribute Candies to People
//
// Gifts grow by one candy each turn and wrap around the row until the remaining candies run out.
func distributeCandiesToPeople(candies int, numPeople int) []int {
	answer := make([]int, numPeople)
	give := 1
	for candies > 0 {
		person := (give - 1) % numPeople
		amount := give
		if amount > candies {
			amount = candies
		}
		answer[person] += amount
		candies -= amount
		give++
	}
	return answer
}
