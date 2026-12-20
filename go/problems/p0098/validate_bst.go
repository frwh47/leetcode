package p0098

import "leetcode/golang/problems/common"

type (
	TreeNode    = common.TreeNode
	validateBST interface {
		isValidBST(root *TreeNode) bool
	}
)
