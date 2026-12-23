package leetcode

// MountainArray is the read-only view used by Find in Mountain Array.
type MountainArray struct {
	values []int
}

func (m *MountainArray) get(index int) int {
	return m.values[index]
}

func (m *MountainArray) length() int {
	return len(m.values)
}

// LeetCode #1095 - Find in Mountain Array
//
// The peak is found first, then the rising side is searched and the falling side is searched only if the target is still missing.
func findInMountainArray(target int, mountainArr *MountainArray) int {
	left, right := 0, mountainArr.length()-1
	for left < right {
		mid := (left + right) / 2
		if mountainArr.get(mid) < mountainArr.get(mid+1) {
			left = mid + 1
			continue
		}
		right = mid
	}
	peak := left
	index := searchMountain(mountainArr, target, 0, peak, true)
	if index != -1 {
		return index
	}
	return searchMountain(mountainArr, target, peak+1, mountainArr.length()-1, false)
}

func searchMountain(mountainArr *MountainArray, target int, left int, right int, ascending bool) int {
	for left <= right {
		mid := (left + right) / 2
		value := mountainArr.get(mid)
		if value == target {
			return mid
		}
		goRight := value < target
		if !ascending {
			goRight = value > target
		}
		if goRight {
			left = mid + 1
			continue
		}
		right = mid - 1
	}
	return -1
}
