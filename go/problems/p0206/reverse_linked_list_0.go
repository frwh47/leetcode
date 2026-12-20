package p0206

type Solution0 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution0) reverseList(head *ListNode) *ListNode {
	var newHead *ListNode

	for p := head; p != nil; {
		// 先保存下一个节点，因为接下来要修改p.Next
		next := p.Next
		// 从头部插入，即逆序
		p.Next = newHead
		newHead = p
		// 继续下一个节点
		p = next
	}

	return newHead
}
