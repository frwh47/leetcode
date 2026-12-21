package p0437

type Solution3 struct{}

func (so *Solution3) pathSum(root *TreeNode, target int) int {
	if root == nil {
		return 0
	}
	count := rootSum(root, target)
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
