package p0437

type Solution4 struct{}

// 前缀和 + 哈希， 最佳方案
// 时间复杂度 O(N)
// 空间复杂度 O(H)
func (s *Solution4) pathSum(root *TreeNode, target int) int {
	prefixSum := map[int]int{0: 1}
	var dfs func(node *TreeNode, curSum int) int
	dfs = func(node *TreeNode, curSum int) int {
		if node == nil {
			return 0
		}
		// 从根到当前节点的前缀和
		curSum += node.Val
		// 到当前节点，路径和等于target的有多少
		count := prefixSum[curSum-target]
		// 添加本节点前缀和
		prefixSum[curSum]++

		// 递归本节点的左右子树
		count += dfs(node.Left, curSum)
		count += dfs(node.Right, curSum)

		// 回溯，保证兄弟分支看不到这个前缀和
		prefixSum[curSum]--

		if prefixSum[curSum] == 0 {
			delete(prefixSum, curSum)
		}
		return count
	}

	return dfs(root, 0)
}
