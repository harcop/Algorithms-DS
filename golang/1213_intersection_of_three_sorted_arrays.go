package leetcode

// LeetCode #1213 - Intersection of Three Sorted Arrays
//
// Three pointers advance together, and a value is kept only when all three arrays currently point at it.
func arraysIntersection(arr1 []int, arr2 []int, arr3 []int) []int {
	answer := []int{}
	i, j, k := 0, 0, 0
	for i < len(arr1) && j < len(arr2) && k < len(arr3) {
		if arr1[i] == arr2[j] && arr2[j] == arr3[k] {
			answer = append(answer, arr1[i])
			i, j, k = i+1, j+1, k+1
			continue
		}
		smallest := min(arr1[i], arr2[j], arr3[k])
		if arr1[i] == smallest {
			i++
		}
		if arr2[j] == smallest {
			j++
		}
		if arr3[k] == smallest {
			k++
		}
	}
	return answer
}
