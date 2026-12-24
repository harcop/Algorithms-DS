package leetcode

// LeetCode #1104 - Path In Zigzag Labelled Binary Tree
//
// Each label is converted to its ordinary heap index, the parent is found there, and the parent index is converted back to a zigzag label.
func pathInZigZagTree(label int) []int {
	path := []int{}
	for {
		path = append(path, label)
		if label == 1 {
			break
		}
		level := 0
		for 1<<level <= label {
			level++
		}
		index := zigzagIndex(label, level)
		label = zigzagLabel(index/2, level-1)
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path
}

func zigzagIndex(label int, level int) int {
	if level%2 == 1 {
		return label
	}
	low, high := 1<<(level-1), (1<<level)-1
	return low + high - label
}

func zigzagLabel(index int, level int) int {
	if level%2 == 1 {
		return index
	}
	low, high := 1<<(level-1), (1<<level)-1
	return low + high - index
}
