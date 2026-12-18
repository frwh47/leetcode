package p0513

import "leetcode/golang/problems/common"

type Solution2 struct {
}

func (s *Solution2) findBottomLeftValue(root *common.TreeNode) int {
	if root == nil {
		return 0
	}

	var bottomLeftNode *common.TreeNode = nil
	queue := []*common.TreeNode{}
	queue = append(queue, root)

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node.Right != nil {
			queue = append(queue, node.Right)
		}
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		bottomLeftNode = node
	}
	return bottomLeftNode.Val
}
