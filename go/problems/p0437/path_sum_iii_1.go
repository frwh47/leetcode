package p0437

type Solution1 struct{}

// 
// 时间复杂度 O(N*H)
// 空间复杂度 O(H*H)
func (so *Solution1) pathSum(root *TreeNode, target int) int {
	return dfs1(root, target, nil)
}

func dfs1(root *TreeNode, target int, pathSum []int) int {
	if root == nil {
		return 0
	}
	count := 0
	newPathSum := append([]int{0}, pathSum...)
	for i := range newPathSum {
		newPathSum[i] += root.Val
		if newPathSum[i] == target {
			count++
		}
	}
	count += dfs1(root.Left, target, newPathSum)
	count += dfs1(root.Right, target, newPathSum)
	return count
}
