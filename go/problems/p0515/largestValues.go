package p0515

import "leetcode/golang/problems/common"

type largestValues interface {
	largestValues(root *common.TreeNode) []int
}
