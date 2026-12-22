package p1372

type Solution1 struct{}

// 分别计算每个节点的最长 zigzag 路径长度，重复计算很多
// 时间复杂度 O(N*H) N 为节点数量
// 空间复杂度 O(H) H 为树的高度
func (so *Solution1) longestZigZag(root *TreeNode) int {
	if root == nil {
		return 0
	}
	longest := rootZigZag(root, true)
	longest = max(longest, rootZigZag(root, false))

	longest = max(longest, so.longestZigZag(root.Left))
	longest = max(longest, so.longestZigZag(root.Right))
	return longest
}

func rootZigZag(root *TreeNode, left bool) int {
	if root == nil {
		return 0
	}
	path := 0
	if left && root.Left != nil {
		path += rootZigZag(root.Left, !left) + 1
	}
	if !left && root.Right != nil {
		path += rootZigZag(root.Right, !left) + 1
	}
	return path
}
