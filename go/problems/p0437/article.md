# LeetCode 437 路径总和 III
## 题目
给定一个二叉树的根节点 root ，和一个整数 targetSum ，求该二叉树里节点值之和等于 targetSum 的 路径 的数目。

路径 不一定从根节点开始，也不一定在叶子节点结束，但是路径方向必须是向下的（只能从父节点到子节点）。
## 示例
### 示例 1
输入：root = [10,5,-3,3,2,null,11,3,-2,null,1], targetSum = 8
输出：3
解释：和等于 8 的路径有 3 条，如图所示。
### 示例 2
输入：root = [5,4,8,11,null,13,4,7,2,null,null,5,1], targetSum = 22
输出：3
## 解题思路
最容易想到的方法是暴力求解，从根节点开始计算路径和，然后递归从左孩子节点开始计算路径和，递归从右孩子节点开始计算路径和。计算路径和本身也是递归

## 解法1
```go
package p0437

type Solution3 struct{}

// 递归穷举法
// 时间复杂度 O(N*N)
// 空间复杂度 O(H)
func (so *Solution3) pathSum(root *TreeNode, target int) int {
  if root == nil {
    return 0
  }
  //从根节点开始计算路径和
  count := rootSum(root, target)
  //递归从左孩子，右孩子开始计算路径和
  count += so.pathSum(root.Left, target)
  count += so.pathSum(root.Right, target)
  return count
}

func rootSum(root *TreeNode, target int) int {
  if root == nil {
    return 0
  }
  count := 0
  if root.Val == target {
    count++
  }
  count += rootSum(root.Left, target-root.Val)
  count += rootSum(root.Right, target-root.Val)
  return count
}
```
## 解法2 最佳解法
求路径和更好的方案是求前缀和，同一路径上，两个前缀和之差就是路径和
```go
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
```
