package p0872

import "slices"

type Solution1 struct{}

// 递归DFS
// 时间复杂度 O(N1+N2) 节点数
// 空间复杂度 O(N1+N2)  O(L+H) L叶子结点数 H树的高度 最坏情况 O(N1+N2)
func (so *Solution1) leafSimilar(root1, root2 *TreeNode) bool {
	if root1 == root2 {
		// 同一棵树
		return true
	}

	return slices.Equal(dfs(root1, nil), dfs(root2, nil))
}

func dfs(root *TreeNode, result []int) []int {
	if root == nil {
		return result
	}
	if root.Left == nil && root.Right == nil {
		return append(result, root.Val)
	}
	result = dfs(root.Left, result)
	result = dfs(root.Right, result)
	return result
}
