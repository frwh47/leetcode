package p0328

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution2) oddEvenList(head *ListNode) *ListNode {
	// 空表或只有一个节点直接返回head
	if head == nil || head.Next == nil {
		return head
	}
	oddTail := head
	evenHead, evenTail := head.Next, head.Next

	// 从第三个节点开始拆分链表，分别接入奇数链表，偶数链表
	for p := head.Next.Next; p != nil; {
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
	oddTail.Next = evenHead
	return head
}
