# LeetCode 104 二叉树的最大深度
## 题目
给定一个二叉树 root ，返回其最大深度。
二叉树的 最大深度 是指从根节点到最远叶子节点的最长路径上的节点数。
## 示例
### 示例 1
输入：root = [3,9,20,null,null,15,7]
输出：3
### 示例 2
输入：root = [1,null,2]
输出：2
## 解题思路
DFS，递归计算左子树，右子树深度，取最大值再加1
## 解法1
```go
package p0104

type Solution1 struct{}

// 递归，DFS
// 时间复杂度 O(N)
// 空间复杂度 O(h)  递归栈深度 h = 树的高度。
// 最坏 O(N) 退化成链表， 平均 O(logN) 平衡树
func (so *Solution1) maxDepth(root *TreeNode) int {
  if root == nil {
    return 0
  }
  return max(so.maxDepth(root.Left), so.maxDepth(root.Right)) + 1
}
```
## 解法2
BFS, 按层遍历树，计算深度
```go 
package p0104

type Solution3 struct{}

// BFS, Slice 2，遍历一层后试图释放元素
// 时间复杂度 O(N)
// 空间复杂度 O(N)  树的最大宽度w = 节点最多一层的节点数。
// 最坏情况，满二叉树w=N/2；最佳情况，退化成链表w=1
// 切片底层是数组，append会自动伸缩，通常不能准确的分配 w 空间，还是 O(N)
func (so *Solution3) maxDepth(root *TreeNode) int {
  if root == nil {
    return 0
  }
  queue := make([]*TreeNode, 0, 100)
  queue = append(queue, root)

  depth := 0
  for len(queue) > 0 {
    qn := len(queue)
    for i := 0; i < qn; i++ {
      node := queue[0]
      if node.Left != nil {
        queue = append(queue, node.Left)
      }
      if node.Right != nil {
        queue = append(queue, node.Right)
      }
    }
    queue = queue[qn:]
    depth++
  }
  return depth
}

```
