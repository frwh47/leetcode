# LeetCode 334 递增的三元子序列

## 题目
给你一个整数数组 nums ，判断这个数组中是否存在长度为 3 的递增子序列。

如果存在这样的三元组下标 (i, j, k) 且满足 i < j < k ，使得 nums[i] < nums[j] < nums[k] ，返回 true ；否则，返回 false 。
## 示例
### 示例 1
输入：nums = [1,2,3,4,5]
输出：true
解释：任何 i < j < k 的三元组都满足题意
### 示例 2
输入：nums = [5,4,3,2,1]
输出：false
解释：不存在满足题意的三元组
### 示例 3
输入：nums = [2,1,5,0,4,6]
输出：true
解释：其中一个满足题意的三元组是 (1, 4, 5)，因为 nums[1] == 1 < nums[4] == 4 < nums[5] == 6

## 解题思路
题目要求找是否有长度为3的递增子序列，我们可以计算出 第i个元素 之前最小的值 和 之后最大的值，如果这三个值依次递增就符合题目要求

## 解法1
```go
// 我们可以计算出 第i个元素 之前最小的值 和 之后最大的值，如果这三个值依次递增就符合题目要求
// 用leftMin数组记录从最左端到当前位置的最小值
// 用rightMax数组记录从最右端到当前位置的最大值
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func increasingTriplet(nums []int) bool {
  size := len(nums)
  leftMin := make([]int, size)
  rightMax := make([]int, size)
  if size > 0 {
    leftMin[0] = nums[0]
    rightMax[size-1] = nums[size-1]
  }
  for i := 1; i < size; i++ {
    leftMin[i] = min(leftMin[i-1], nums[i-1])
  }
  for i := size - 2; i >= 0; i-- {
    rightMax[i] = max(rightMax[i+1], nums[i+1])
  }
  for i := 1; i < size-1; i++ {
    if leftMin[i] < nums[i] && nums[i] < rightMax[i] {
      return true
    }
  }
  return false
}
```

## 解法2
```go

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func increasingTriplet(nums []int) bool {
  // first 截止当前的最小值
  // second 之前至少有一个比 second 更小
  first, second := math.MaxInt, math.MaxInt
  for _, n := range nums {
    if n > second {
      return true
    }
    if n > first {
      second = n
    } else {
      first = n
    }
  }
  return false
}
```
