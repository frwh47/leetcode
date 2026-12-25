# LeetCode 872 叶子相似的树
## 题目
请考虑一棵二叉树上所有的叶子，这些叶子的值按从左到右的顺序排列形成一个 叶值序列 。
如果有两棵二叉树的叶值序列是相同，那么我们就认为它们是 叶相似 的。
如果给定的两个根结点分别为 root1 和 root2 的树是叶相似的，则返回 true；否则返回 false 。
给定的两棵树结点数在 [1, 200] 范围内
给定的两棵树上的值在 [0, 200] 范围内
## 示例
### 示例 1
输入：root1 = [3,5,1,6,2,9,8,null,null,7,4],
root2 = [3,5,1,6,7,4,2,null,null,null,null,null,null,9,8]
输出：true
### 示例 2
输入：root1 = [1,2,3], root2 = [1,3,2]
输出：false
## 解题思路
用前序遍历的方式访问树，先根再左右，依次记录遇到的叶子节点

## 解法1
```go
package p0872

import "slices"

type Solution1 struct{}

// 递归DFS
// 时间复杂度 O(N1+N2) 节点数
// 空间复杂度 O(N1+N2)  O(L+H) L叶子结点数 H树的高度 最坏情况 O(N)
func (so *Solution1) leafSimilar(root1, root2 *TreeNode) bool {
  if root1 == root2 {
    // 同一棵树
    return true
  }

  return slices.Equal(dfs(root1, nil), dfs(root2, nil))
}

func dfs(root *TreeNode, result []int) []int {
  if root == nil {
    return result
  }
  if root.Left == nil && root.Right == nil {
    return append(result, root.Val)
  }
  result = dfs(root.Left, result)
  result = dfs(root.Right, result)
  return result
}
```
## 解法2
解法1如果遇到树特别高，可能会栈溢出。用栈迭代DFS，几乎不会栈溢出
```go

package p0872

type Solution0 struct{}

// 时间复杂度 O(N1+N2) 节点数
// 空间复杂度 O(H1+H2) 树的高度 最坏情况 O(N1+N2)
func (so *Solution0) leafSimilar(root1, root2 *TreeNode) bool {
  stack1 := make([]*TreeNode, 0, 16)
  stack2 := make([]*TreeNode, 0, 16)
  if root1 != nil {
    stack1 = append(stack1, root1)
  }
  if root2 != nil {
    stack2 = append(stack2, root2)
  }

  for len(stack1) > 0 && len(stack2) > 0 {
    if nextLeaf(&stack1) != nextLeaf(&stack2) {
      return false
    }
  }
  return len(stack1) == 0 && len(stack2) == 0
}

func nextLeaf(stack *[]*TreeNode) int {
  for len(*stack) > 0 {
    // 出栈
    node := (*stack)[len(*stack)-1]
    *stack = (*stack)[:len(*stack)-1]

    if node.Left == nil && node.Right == nil {
      // 找到叶子节点
      return node.Val
    }

    // 先序遍历，parent->left->right，入栈时先右后左，出栈才是先左后右
    if node.Right != nil {
      *stack = append(*stack, node.Right)
    }
    if node.Left != nil {
      *stack = append(*stack, node.Left)
    }
  }
  return -1
}
```
