package p2130

import "leetcode/golang/problems/common"

type (
	ListNode = common.ListNode

	maximumTwinSum interface {
		pairSum(head *ListNode) int
	}
)
