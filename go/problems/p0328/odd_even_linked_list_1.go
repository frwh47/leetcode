package p0328

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) oddEvenList(head *ListNode) *ListNode {
	oddDummy := &ListNode{}
	evenDummy := &ListNode{}
	oddTail, evenTail := oddDummy, evenDummy

	for p := head; p != nil; {
		oddTail.Next = p
		oddTail = p
		p = p.Next

		if p != nil {
			evenTail.Next = p
			evenTail = p
			p = p.Next
		}
	}
	// 如果链表长度为奇数，此时evenTail.Next还指向原链表中后续奇数节点，断开
	// 如果链表长度为偶数，此时evenTail.Next就是nil，再赋值为nil是幂等的空操作
	evenTail.Next = nil
	// 偶数节点链表接到奇数节点链表尾部
	oddTail.Next = evenDummy.Next
	return oddDummy.Next
}
