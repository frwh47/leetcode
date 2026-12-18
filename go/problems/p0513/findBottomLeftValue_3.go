package p0513

import "leetcode/golang/problems/common"

type Solution3 struct {
}

func (s *Solution3) findBottomLeftValue(root *common.TreeNode) int {
	if root == nil {
		return 0
	}

	var bottomLeftNode *common.TreeNode = nil
	queue := []*common.TreeNode{}
	queue = append(queue, root)

	for len(queue) > 0 {
		for i, n := 0, len(queue); i < n; i++ {
			node := queue[0]
			queue = queue[1:]

			if i == 0 {
				bottomLeftNode = node
			}
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}
	return bottomLeftNode.Val
}
