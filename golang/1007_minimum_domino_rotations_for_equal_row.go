package leetcode

// LeetCode #1007 - Minimum Domino Rotations For Equal Row
//
// The shared face must be one of the two faces of the first domino, and each other domino is rotated onto that face if needed.
func minDominoRotations(tops []int, bottoms []int) int {
	first := rotationsToFace(tops, bottoms, tops[0])
	second := rotationsToFace(tops, bottoms, bottoms[0])
	if first == -1 {
		return second
	}
	if second == -1 {
		return first
	}
	return min(first, second)
}

func rotationsToFace(tops []int, bottoms []int, face int) int {
	rotateTop, rotateBottom := 0, 0
	for i := range tops {
		if tops[i] != face && bottoms[i] != face {
			return -1
		}
		if tops[i] != face {
			rotateTop++
		}
		if bottoms[i] != face {
			rotateBottom++
		}
	}
	return min(rotateTop, rotateBottom)
}
