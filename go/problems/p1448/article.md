# LeetCode 1448 统计二叉树中好节点的数目
## 题目
给你一棵根为 root 的二叉树，请你返回二叉树中好节点的数目。
「好节点」X 定义为：从根到该节点 X 所经过的节点中，没有任何节点的值大于 X 的值。
## 示例
### 示例 1
输入：root = [3,1,4,3,null,1,5]
输出：4
解释：图中蓝色节点为好节点。
根节点 (3) 永远是个好节点。
节点 4 -> (3,4) 是路径中的最大值。
节点 5 -> (3,4,5) 是路径中的最大值。
节点 3 -> (3,1,3) 是路径中的最大值。
## 示例 2
输入：root = [3,3,null,4,2]
输出：3
解释：节点 2 -> (3, 3, 2) 不是好节点，因为 "3" 比它大。
## 示例 3
输入：root = [1]
输出：1
解释：根节点是好节点。

## 解题思路
用dfs深度优先 前序遍历，每个节点如果直到从根到此节点父节点的路径上的最大值，就可以判断出是不是好节点
路径上的最大值从根节点开始，层层传递下去，好节点的个数用返回值返回

## 解法1
```go
package p1448

import "math"

type Solution1 struct{}

// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(h) 树的高度
func (so *Solution1) goodNodes(root *TreeNode) int {
  var dfs func(root *TreeNode, currentMax int) int
  dfs = func(root *TreeNode, currentMax int) int {
    if root == nil {
      return 0
    }
    count := 0
    if root.Val >= currentMax {
      count++
    }
    newMax := max(currentMax, root.Val)
    count += dfs(root.Left, newMax)
    count += dfs(root.Right, newMax)
    return count
  }
  return dfs(root, math.MinInt)
}
```
