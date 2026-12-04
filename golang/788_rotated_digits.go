package leetcode

// LeetCode #788 - Rotated Digits
//
// A number is good when rotation changes it and no digit becomes invalid.
func rotatedDigits(n int) int {
	total := 0
	for x := 1; x <= n; x++ {
		if goodRotation(x) {
			total++
		}
	}
	return total
}

func goodRotation(x int) bool {
	changed := false
	for x > 0 {
		switch x % 10 {
		case 3, 4, 7:
			return false
		case 2, 5, 6, 9:
			changed = true
		}
		x /= 10
	}
	return changed
}
