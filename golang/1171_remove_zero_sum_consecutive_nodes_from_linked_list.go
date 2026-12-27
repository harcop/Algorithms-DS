package leetcode

// LeetCode #1171 - Remove Zero Sum Consecutive Nodes from Linked List
//
// The last node of each prefix sum is kept, and a repeated sum skips the zero-sum stretch in between.
func removeZeroSumSublists(head *ListNode) *ListNode {
	dummy := &ListNode{Next: head}
	prefix := 0
	last := map[int]*ListNode{0: dummy}
	for node := dummy; node != nil; node = node.Next {
		prefix += node.Val
		last[prefix] = node
	}
	prefix = 0
	for node := dummy; node != nil; node = node.Next {
		prefix += node.Val
		node.Next = last[prefix].Next
	}
	return dummy.Next
}
