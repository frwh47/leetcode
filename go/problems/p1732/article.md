# LeetCode 1732 找到最高海拔
## 题目
有一个自行车手打算进行一场公路骑行，这条路线总共由 n + 1 个不同海拔的点组成。自行车手从海拔为 0 的点 0 开始骑行。

给你一个长度为 n 的整数数组 gain ，其中 gain[i] 是点 i 和点 i + 1 的 净海拔高度差（0 <= i < n）。请你返回 最高点的海拔 。
## 示例
### 示例 1
输入：gain = [-5,1,5,0,-7]
输出：1
解释：海拔高度依次为 [0,-5,-4,1,1,-6] 。最高海拔为 1 。
### 示例 2
输入：gain = [-4,-3,-2,-1,4,3,2]
输出：0
解释：海拔高度依次为 [0,-4,-7,-9,-10,-6,-3,-1] 。最高海拔为 0 。

## 解题思路
gain[i]表示的是i点与前一点的海拔高度差，
即gain[i] = altitude[i] - altitude[i-1]
0点的海拔高度为0 ，我们可以依次算出gain中各个点的海拔高度，记录最大值
## 解法
```go
package p1732

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) largestAltitude(gain []int) int {
  largest, altitue := 0, 0
  for _, g := range gain {
    altitue += g
    largest = max(largest, altitue)
  }
  return largest
}
```
