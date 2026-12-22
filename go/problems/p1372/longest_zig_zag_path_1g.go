package p1372

type Solution1g struct{}

// 分别计算每个节点的最长 zigzag 路径长度，带缓存
// 时间复杂度 O(N) N 为节点数量
// 空间复杂度 O(N)
func (so *Solution1g) longestZigZag(root *TreeNode) int {
	if root == nil {
		return 0
	}
	var memo = make(map[*TreeNode]int)
	longest := nodeZigZag(root, true, memo)
	longest = max(longest, nodeZigZag(root, false, memo))

	longest = max(longest, so.longestZigZag(root.Left))
	longest = max(longest, so.longestZigZag(root.Right))
	return longest
}
func nodeZigZag(root *TreeNode, left bool, memo map[*TreeNode]int) int {
	if root == nil {
		return 0
	}
	path := 0
	if left && root.Left != nil {
		if v, ok := memo[root.Left]; ok {
			path = v
		} else {
			path = nodeZigZag(root.Left, !left, memo)
			memo[root.Left] = path
		}
		path += 1
	}
	if !left && root.Right != nil {
		if v, ok := memo[root.Right]; ok {
			path = v
		} else {
			path = nodeZigZag(root.Right, !left, memo)
			memo[root.Right] = path
		}
		path += 1
	}
	return path
}
