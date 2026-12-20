package p2130

import "math"

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution1) pairSum(head *ListNode) int {
	dummy1 := &ListNode{}
	fast, slow := head, head
	// 题目保证链表是偶数个节点
	// 用快慢指针，循环结束时slow指向后半段的起点
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next

		// 复制并逆序前半段节点
		node := &ListNode{Val: slow.Val, Next: dummy1.Next}
		dummy1.Next = node
		slow = slow.Next
	}

	maxSum := math.MinInt
	for p1, p2 := dummy1.Next, slow; p1 != nil && p2 != nil; p1, p2 = p1.Next, p2.Next {
		maxSum = max(p1.Val+p2.Val, maxSum)
	}
	return maxSum
}
