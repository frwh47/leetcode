package p0437

import "leetcode/golang/problems/common"

type (
	TreeNode = common.TreeNode
	pathSum  interface {
		pathSum(root *TreeNode, targetSum int) int
	}
)
