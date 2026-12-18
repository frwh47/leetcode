package p2095

type ListNode struct {
	Val  int
	Next *ListNode
}

type deleteMiddleNode interface {
	deleteMiddle(head *ListNode) *ListNode
}
