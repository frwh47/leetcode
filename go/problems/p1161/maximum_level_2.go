package p1161

import (
	"math"
)

type Solution2 struct{}

// DFS
// 时间复杂度 O(N)
// 空间复杂度 O(H) 最坏情况 O(N) 树退化成链表
func (so *Solution2) maxLevelSum(root *TreeNode) int {
	if root == nil {
		return 0
	}
	var dfs func(node *TreeNode, level int, levelSum map[int]int)
	dfs = func(node *TreeNode, level int, levelSum map[int]int) {
		levelSum[level] += node.Val

		if node.Left != nil {
			dfs(node.Left, level+1, levelSum)
		}
		if node.Right != nil {
			dfs(node.Right, level+1, levelSum)
		}
	}

	levelSum := map[int]int{}
	dfs(root, 1, levelSum)

	maxLevel, maxSum := 0, math.MinInt
	for lev := 1; lev <= len(levelSum); lev++ {
		sum := levelSum[lev]
		if sum > maxSum {
			maxSum = sum
			maxLevel = lev
		}
	}
	return maxLevel
}
