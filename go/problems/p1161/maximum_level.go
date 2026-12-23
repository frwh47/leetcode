package p1161

import "leetcode/golang/problems/common"

type (
	TreeNode     = common.TreeNode
	maximumLevel interface {
		maxLevelSum(root *TreeNode) int
	}
)
