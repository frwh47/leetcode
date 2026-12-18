package p2095

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) deleteMiddle(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	prev, slow, fast := head, head, head
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		prev = slow
		slow = slow.Next
	}
	prev.Next = slow.Next
	return head
}
