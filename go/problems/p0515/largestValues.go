package p0515

import "leetcode/golang/problems/common"

type (
	TreeNode      = common.TreeNode
	largestValues interface {
		largestValues(root *TreeNode) []int
	}
)
