package p0199

import "leetcode/golang/problems/common"

type (
	TreeNode      = common.TreeNode
	rightSideView interface {
		rightSideView(root *TreeNode) []int
	}
)
