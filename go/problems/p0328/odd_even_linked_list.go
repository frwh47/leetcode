package p0328

import "leetcode/golang/problems/common"

type ListNode = common.ListNode

type oddEvenList interface {
	oddEvenList(head *ListNode) *ListNode
}
