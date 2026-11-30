package leetcode

// LeetCode #725 - Split Linked List in Parts
//
// The extra nodes go to the earlier parts, and each part is cut off from the list that follows it.
func splitListToParts(head *ListNode, k int) []*ListNode {
	length := 0
	for node := head; node != nil; node = node.Next {
		length++
	}
	width, extra := length/k, length%k
	parts := make([]*ListNode, k)
	for i := 0; i < k && head != nil; i++ {
		parts[i] = head
		size := width
		if i < extra {
			size++
		}
		for j := 1; j < size; j++ {
			head = head.Next
		}
		next := head.Next
		head.Next = nil
		head = next
	}
	return parts
}
