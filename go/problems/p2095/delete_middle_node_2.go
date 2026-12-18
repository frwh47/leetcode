package p2095

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution2) deleteMiddle(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	slow, fast := head, head.Next.Next
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
	}
	slow.Next = slow.Next.Next
	return head
}
