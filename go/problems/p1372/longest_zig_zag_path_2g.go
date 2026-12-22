package p1372

type Solution2g struct{}

// 时间复杂度 O(N) N 为节点数量
// 空间复杂度 O(H) H 为树的高度
func (so *Solution2g) longestZigZag(root *TreeNode) int {
	//非并发安全： longest 为闭包捕获的可变状态，勿在多 goroutine 中共享此闭包
	longest := 0

	var preOrder5 func(node *TreeNode, left, right int)
	preOrder5 = func(node *TreeNode, left, right int) {
		if node == nil {
			return
		}
		longest = max(longest, left, right)
		preOrder5(node.Left, right+1, 0)
		preOrder5(node.Right, 0, left+1)
	}

	preOrder5(root, 0, 0)
	return longest
}
