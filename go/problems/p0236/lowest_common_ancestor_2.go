package p0236

type Solution2 struct{}

// 时间复杂度 O(N) N树的节点个数
// 空间复杂度 O(N)
func (so *Solution2) lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || p == nil || q == nil {
		return nil
	}
	if root == p || root == q {
		return root
	}
	// 建立 child -> parent 的关系
	parent := map[*TreeNode]*TreeNode{root: nil}
	buildParent(root, p, q, parent)

	// 记录 p 的祖先
	visited := make(map[*TreeNode]struct{}, 64)
	for cur := p; cur != nil; {
		visited[cur] = struct{}{}
		cur = parent[cur]
	}

	// 寻找q 的祖先，遇到的第一个p的祖先 就是最低公共祖先
	for cur := q; cur != nil; {
		if _, ok := visited[cur]; ok {
			return cur
		}
		cur = parent[cur]
	}
	return nil
}

// 建立child->parent的关系
func buildParent(root, p, q *TreeNode, parent map[*TreeNode]*TreeNode) {
	if root == nil {
		return
	}
	if root.Left != nil {
		parent[root.Left] = root
	}
	if root.Right != nil {
		parent[root.Right] = root
	}
	buildParent(root.Left, p, q, parent)
	buildParent(root.Right, p, q, parent)
}
