package leetcode

// ImmutableListNode is an immutable linked-list node.
type ImmutableListNode interface {
	GetNext() ImmutableListNode
	PrintValue()
}

// LeetCode #1265 - Print Immutable Linked List in Reverse
//
// The rest of the list is printed first, and the current node is printed after that recursive walk returns.
func printLinkedListInReverse(head ImmutableListNode) {
	if head == nil {
		return
	}
	printLinkedListInReverse(head.GetNext())
	head.PrintValue()
}
