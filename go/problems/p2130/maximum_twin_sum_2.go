package p2130

import "math"

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution2) pairSum(head *ListNode) int {
	dummy1 := &ListNode{}
	fast, slow := head, head
	// 题目保证链表是偶数个节点
	// 用快慢指针，循环结束时slow指向后半段的起点
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next

		// 逆序前半段节点
		next := slow.Next
		slow.Next = dummy1.Next
		dummy1.Next = slow
		slow = next
	}

	maxSum := math.MinInt
	for p1, p2 := dummy1.Next, slow; p1 != nil && p2 != nil; p1, p2 = p1.Next, p2.Next {
		maxSum = max(p1.Val+p2.Val, maxSum)
	}

	// 恢复链表
	// 逆序前半段，tail1逆序后的尾节点
	p, tail1 := dummy1.Next, dummy1.Next
	dummy1.Next = nil
	for p != nil {
		next := p.Next

		p.Next = dummy1.Next
		dummy1.Next = p
		p = next
	}
	// 前半段 + 后半段
	if tail1 != nil {
		tail1.Next = slow
	}
	return maxSum
}
