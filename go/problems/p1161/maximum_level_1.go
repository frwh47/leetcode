package p1161

import "math"

type Solution1 struct{}

// BFS 按层遍历
// 时间复杂度 O(N)
// 空间复杂度 O(W) 最坏情况 O(N) 满二叉树最底层节点数 N/2
func (so *Solution1) maxLevelSum(root *TreeNode) int {
	if root == nil {
		return 0
	}
	maxSum, maxLevel, level := math.MinInt, 0, 0
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		level++
		sum := 0
		qn := len(queue)
		for i := 0; i < qn; i++ {
			node := queue[0]
			queue = queue[1:]

			sum += node.Val

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		if sum > maxSum {
			maxSum = sum
			maxLevel = level
		}
	}
	return maxLevel
}
