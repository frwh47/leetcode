package p1609

import (
	"leetcode/golang/problems/common"
)

type Solution2 struct{}

func (s *Solution2) isEvenOddTree(root *common.TreeNode) bool {
	if root == nil {
		return false
	}
	queue := &[]*common.TreeNode{}
	*queue = append(*queue, root)

	level := 0
	for len(*queue) > 0 {
		level++

		if !visitByLevel(queue, level, processLevel) {
			return false
		}
	}

	return true
}

func visitByLevel(queue *[]*common.TreeNode, level int, processLevel func(p1, p2 *common.TreeNode, level int) bool) bool {
	if len(*queue) == 0 {
		return true
	}

	var prev *common.TreeNode = nil
	for i, size := 0, len(*queue); i < size; i++ {
		node := (*queue)[0]
		*queue = (*queue)[1:]

		valid := processLevel(prev, node, level)
		if !valid {
			return false
		}
		prev = node

		if node.Left != nil {
			*queue = append(*queue, node.Left)
		}
		if node.Right != nil {
			*queue = append(*queue, node.Right)
		}
	}
	return true
}

func processLevel(p1, p2 *common.TreeNode, level int) bool {
	if level%2 == 0 {
		// even row
		if p1 != nil && p1.Val%2 == 1 {
			return false
		}
		if p2 != nil && p2.Val%2 == 1 {
			return false
		}
		if p1 != nil && p2 != nil {
			return p1.Val > p2.Val
		}

	} else {
		// odd row
		if p1 != nil && p1.Val%2 == 0 {
			return false
		}
		if p2 != nil && p2.Val%2 == 0 {
			return false
		}
		if p1 != nil && p2 != nil {
			return p1.Val < p2.Val
		}
	}
	return true
}
