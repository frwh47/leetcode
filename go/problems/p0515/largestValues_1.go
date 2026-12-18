package p0515

import "leetcode/golang/problems/common"

type Solution1 struct {
}

func (s *Solution1) largestValues(root *common.TreeNode) []int {
	largestInEachRow := []int{}
	if root == nil {
		return largestInEachRow
	}

	queue := []*common.TreeNode{}
	queue = append(queue, root)

	for len(queue) > 0 {
		maxVal := queue[0].Val

		for i, n := 0, len(queue); i < n; i++ {
			node := queue[0]
			queue = queue[1:]
			if node.Val > maxVal {
				maxVal = node.Val
			}

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		largestInEachRow = append(largestInEachRow, maxVal)
	}

	return largestInEachRow
}
