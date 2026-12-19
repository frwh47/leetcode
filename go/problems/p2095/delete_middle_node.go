package p2095

import "leetcode/golang/problems/common"

type (
	ListNode         = common.ListNode
	deleteMiddleNode interface {
		deleteMiddle(head *ListNode) *ListNode
	}
)
