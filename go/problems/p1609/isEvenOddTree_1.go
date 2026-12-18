package p1609

import "leetcode/golang/problems/common"

type Solution1 struct{}

func (s *Solution1) isEvenOddTree(root *common.TreeNode) bool {
	if root == nil {
		return false
	}
	queue := []*common.TreeNode{}
	queue = append(queue, root)

	for len(queue) > 0 {
		min := 0
		size := len(queue)
		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]

			if node.Val%2 != 1 {
				return false
			}
			if i > 0 && node.Val <= min {
				return false
			}
			min = node.Val

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		if len(queue) == 0 {
			break
		}

		max := queue[0].Val
		size = len(queue)
		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]

			if node.Val%2 != 0 {
				return false
			}

			if i > 0 && node.Val >= max {
				return false
			}
			max = node.Val

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}

	return true
}
