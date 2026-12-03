package leetcode

// LeetCode #765 - Couples Holding Hands
//
// Each pair of seats takes the partner of the person on the left when that partner is missing.
func minSwapsCouples(row []int) int {
	seats := append([]int(nil), row...)
	pos := make([]int, len(seats))
	for i, person := range seats {
		pos[person] = i
	}
	swaps := 0
	for i := 0; i < len(seats); i += 2 {
		partner := seats[i] ^ 1
		if seats[i+1] == partner {
			continue
		}
		j := pos[partner]
		other := seats[i+1]
		seats[i+1] = partner
		seats[j] = other
		pos[partner] = i + 1
		pos[other] = j
		swaps++
	}
	return swaps
}
