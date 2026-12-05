package leetcode

// LeetCode #817 - Linked List Components
//
// A component ends at each chosen value whose next node is missing or not chosen.
func numComponents(head *ListNode, nums []int) int {
	chosen := map[int]bool{}
	for _, value := range nums {
		chosen[value] = true
	}
	count := 0
	for head != nil {
		if chosen[head.Val] && (head.Next == nil || !chosen[head.Next.Val]) {
			count++
		}
		head = head.Next
	}
	return count
}
