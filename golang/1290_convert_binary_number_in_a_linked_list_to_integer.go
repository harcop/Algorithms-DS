package leetcode

// LeetCode #1290 - Convert Binary Number in a Linked List to Integer
//
// The most significant bit is at the head, so each node shifts the value left and adds the next bit.
func getDecimalValue(head *ListNode) int {
	value := 0
	for head != nil {
		value = value*2 + head.Val
		head = head.Next
	}
	return value
}
