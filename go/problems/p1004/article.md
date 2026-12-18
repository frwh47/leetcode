# LeetCode 1004 最大连续1的个数 III
## 题目
给定一个二进制数组 nums 和一个整数 k，假设最多可以翻转 k 个 0 ，则返回执行操作后 数组中连续 1 的最大个数 。

## 示例
### 示例 1
输入：nums = [1,1,1,0,0,0,1,1,1,1,0], K = 2
输出：6
解释：[1,1,1,0,0,1,1,1,1,1,1]
数字从 0 翻转到 1，最长的子数组长度为 6。

### 示例 2
输入：nums = [0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1], K = 3
输出：10
解释：[0,0,1,1,1,1,1,1,1,1,1,1,0,0,0,1,1,1,1]
数字从 0 翻转到 1，最长的子数组长度为 10。

## 解题思路
最多可以翻转k个0后的连续1最大个数，即为最多包含k个0的最长连续子串长度
用滑动窗口记录子串长度，维持不超过k个0

## 解法1
```go
package p1004

type Solution0 struct{}

// 把题目转化为 求包含不超过k个0的最长子串，用滑动窗口记录子串长度，维持不超过k个0
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution0) longestOnes(nums []int, k int) int {
  longest := 0
  left, count0 := 0, 0
  for right, n := range nums {
    if n == 0 {
      // 右边有0进入窗口
      count0++
    }
    if count0 > k {
      // 从左边排除一个0，保持窗口内不超过k个0
      for nums[left] == 1 {
        left++
      }
      count0--
      left++
    }
    longest = max(longest, right-left+1)
  }

  return longest
}

```
