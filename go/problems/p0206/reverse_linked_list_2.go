package p0206

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution2) reverseList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		// 空链表或者只有一个节点，翻转前和翻转后一致，直接返回
		return head
	}
	newHead := so.reverseList(head.Next)

	// head.Next 原来的第二个节点，现在是最后一个节点，把head接到 head.Next后面
	head.Next.Next = head
	// head 后面没有节点了，置为nil
	head.Next = nil
	return newHead
}
