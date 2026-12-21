package p0437

type Solution2 struct{}

func (so *Solution2) pathSum(root *TreeNode, target int) int {
	return dfs1(root, target, nil)
}

func dfs2(root *TreeNode, target int, path []int) int {
	if root == nil {
		return 0
	}
	count := 0
	newPath := append([]int{target}, path...)
	for i, n := range newPath {
		if n == root.Val {
			count++
		}
		newPath[i] -= root.Val
	}
	count += dfs2(root.Left, target, newPath)
	count += dfs2(root.Right, target, newPath)
	return count
}
