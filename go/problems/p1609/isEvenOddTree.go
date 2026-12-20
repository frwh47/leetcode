package p1609

import "leetcode/golang/problems/common"

type (
	TreeNode      = common.TreeNode
	isEvenOddTree interface {
		isEvenOddTree(root *TreeNode) bool
	}
)
