package p0206

import "leetcode/golang/problems/common"

type (
	ListNode    = common.ListNode
	reverseList interface {
		reverseList(head *ListNode) *ListNode
	}
)
