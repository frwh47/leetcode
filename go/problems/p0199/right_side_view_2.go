package p0199

type Solution2 struct{}

// 深度优先遍历树，先根节点，先右子树再左子树
// 每一个高度遇到的第一个节点就是右视图节点
// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(H) 树的高度
func (so *Solution2) rightSideView(root *TreeNode) []int {
	answer := make([]int, 0, 64)
	dfs(root, 1, &answer)
	return answer
}

func dfs(node *TreeNode, height int, answer *[]int) {
	if node == nil {
		return
	}
	n := len(*answer)
	if n < height {
		*answer = append(*answer, node.Val)
	}
	dfs(node.Right, height+1, answer)
	dfs(node.Left, height+1, answer)
}
