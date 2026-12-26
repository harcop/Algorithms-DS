package leetcode

// LeetCode #1157 - Online Majority Element In Subarray
//
// Boyer-Moore voting finds the only possible majority in the range, and the stored indices confirm whether it meets the threshold.
type MajorityChecker struct {
	values []int
	places map[int][]int
}

func NewMajorityChecker(arr []int) *MajorityChecker {
	places := map[int][]int{}
	for i, value := range arr {
		places[value] = append(places[value], i)
	}
	return &MajorityChecker{values: arr, places: places}
}

func (m *MajorityChecker) Query(left int, right int, threshold int) int {
	candidate, votes := 0, 0
	for i := left; i <= right; i++ {
		if votes == 0 {
			candidate = m.values[i]
			votes = 1
			continue
		}
		if m.values[i] == candidate {
			votes++
			continue
		}
		votes--
	}
	places := m.places[candidate]
	start := searchIndex(places, left)
	end := searchIndex(places, right+1)
	if end-start >= threshold {
		return candidate
	}
	return -1
}

func searchIndex(places []int, target int) int {
	low, high := 0, len(places)
	for low < high {
		mid := (low + high) / 2
		if places[mid] >= target {
			high = mid
			continue
		}
		low = mid + 1
	}
	return low
}
