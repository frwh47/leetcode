package p0872

type Solution6 struct{}

func (so *Solution6) leafSimilar(root1, root2 *TreeNode) bool {
	if root1 == root2 {
		return true
	}
	if root1 == nil || root2 == nil {
		return false
	}
	leaves1 := make([]int, 0, 100)
	dfs6(root1, &leaves1)
	leaves2 := make([]int, 0, 100)
	dfs6(root2, &leaves2)

	if len(leaves1) != len(leaves2) {
		return false
	}
	for i, length := 0, len(leaves1); i < length; i++ {
		if leaves1[i] != leaves2[i] {
			return false
		}
	}
	return true
}

func dfs6(root *TreeNode, result *[]int) {
	if root == nil {
		return
	}
	if root.Left == nil && root.Right == nil {
		*result = append(*result, root.Val)
	}

	if root.Left != nil {
		dfs6(root.Left, result)
	}
	if root.Right != nil {
		dfs6(root.Right, result)
	}
}
