package p0199

type Solution2g struct{}

// 深度优先遍历树，先根节点，先右子树再左子树
// 每一个高度遇到的第一个节点就是右视图节点
// 用闭包实现dfs，避免名字冲突
// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(H) 树的高度
func (so *Solution2g) rightSideView(root *TreeNode) []int {
	answer := make([]int, 0, 64)

	var dfs func(node *TreeNode, height int)
	dfs = func(node *TreeNode, height int) {
		if node == nil {
			return
		}
		n := len(answer)
		if n < height {
			// 第一个遇到的节点就是最右侧的节点
			answer = append(answer, node.Val)
		}
		// 需要右视图，所以先访问右子树
		dfs(node.Right, height+1)
		dfs(node.Left, height+1)
	}

	dfs(root, 1)
	return answer
}
