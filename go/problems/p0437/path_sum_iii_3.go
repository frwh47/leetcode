package p0437

type Solution3 struct{}

// 递归穷举法
// 时间复杂度 O(N*N)
// 空间复杂度 O(H)
func (so *Solution3) pathSum(root *TreeNode, target int) int {
	if root == nil {
		return 0
	}
	// 从根节点开始计算路径和
	count := rootSum(root, target)
	// 递归从左孩子，右孩子开始计算路径和
	count += so.pathSum(root.Left, target)
	count += so.pathSum(root.Right, target)
	return count
}

func rootSum(root *TreeNode, target int) int {
	if root == nil {
		return 0
	}
	count := 0
	if root.Val == target {
		count++
	}
	count += rootSum(root.Left, target-root.Val)
	count += rootSum(root.Right, target-root.Val)
	return count
}
