package leetcode

// LeetCode #1089 - Duplicate Zeros
//
// Extra zeros extend a virtual write index, and values are copied backward so each zero can be written twice in place.
func duplicateZeros(arr []int) {
	zeros := 0
	for _, value := range arr {
		if value == 0 {
			zeros++
		}
	}
	read, write := len(arr)-1, len(arr)+zeros-1
	for read >= 0 {
		if write < len(arr) {
			arr[write] = arr[read]
		}
		if arr[read] == 0 {
			write--
			if write < len(arr) {
				arr[write] = 0
			}
		}
		read--
		write--
	}
}
