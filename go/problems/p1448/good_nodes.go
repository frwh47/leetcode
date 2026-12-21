package p1448

import "leetcode/golang/problems/common"

type (
	TreeNode  = common.TreeNode
	goodNodes interface {
		goodNodes(root *TreeNode) int
	}
)
