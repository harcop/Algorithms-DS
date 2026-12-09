package leetcode

// LeetCode #876 - Middle of the Linked List
//
// One pointer advances two steps for every single step of the other, so the slower one stops in the middle.
func middleNode(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}
