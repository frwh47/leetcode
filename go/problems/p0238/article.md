# LeetCode 238 除了自身以外数组的乘积
## 题目
给你一个整数数组 nums，返回 数组 answer ，其中 answer[i] 等于 nums 中除了 nums[i] 之外其余各元素的乘积 。

题目数据 保证 数组 nums之中任意元素的全部前缀元素和后缀的乘积都在  32 位 整数范围内。

请 不要使用除法，且在 O(n) 时间复杂度内完成此题。

## 示例
### 示例 1
输入: nums = [1,2,3,4]
输出: [24,12,8,6]
### 示例 2
输入: nums = [-1,1,0,-3,3]
输出: [0,0,9,0,0]

## 思路分析
使用双重循环可以解决此题，但是不符合题目时间复杂度O(n)要求

如果先把所有数乘起来得到一个乘积，再分别除以nums[i]似乎就是答案
但是题目要求不能用除法，另外如果nums中有一个零那么乘积会是零，
如果nums中有两个或多个零，那么answer数组应该都是零
这个方案会使问题更复杂

## 解题思路
根据题意，answer[i]等于nums中i左边的所有数相乘 再乘以i右边的所有数
先从左到右分别计算左边的乘积
再从右到左分别计算右边的乘积
最后左边的乘积乘以右边的右乘，得到结果

## 解法1

```go
// 先逐步计算左乘，再计算右乘，最后左乘乘右乘
// 时间复杂度 O(N)   循环三遍，左乘，右乘，结果
// 空间复杂度 O(N)   使用了三个数组保存左乘、右乘、最终结果
func productExceptSelf(nums []int) []int {
  length := len(nums)
  answer := make([]int, length)
  if length == 0 {
    return answer
  }

  // 左乘的左边界置为1
  leftProduct := make([]int, length)
  leftProduct[0] = 1
  for i := 1; i < length; i++ {
    leftProduct[i] = leftProduct[i-1] * nums[i-1]
  }

  // 右乘的右边界置为1
  rightProduct := make([]int, length)
  rightProduct[length-1] = 1
  for i := length - 2; i >= 0; i-- {
    rightProduct[i] = rightProduct[i+1] * nums[i+1]
  }

  for i := 0; i < length; i++ {
    answer[i] = leftProduct[i] * rightProduct[i]
  }
  return answer
}

```
## 解法2
优化存储，使用answer保存左乘，用一个变量记录当前右乘结果，从而省去了解法1中的左乘数组和右乘数组
```go
// 先逐步计算左乘，再计算右乘，最后左乘乘右乘
// 时间复杂度 O(N)   循环两遍，一遍左乘，一遍右乘和结果
// 空间复杂度 O(N)   使用一个数组保存最终结果
func productExceptSelf(nums []int) []int {
  length := len(nums)
  answer := make([]int, length)
  if length == 0 {
    return answer
  }

  answer[0] = 1
  for i := 1; i < length; i++ {
    answer[i] = answer[i-1] * nums[i-1]
  }

  rightProduct := 1
  for i := length - 2; i >= 0; i-- {
    rightProduct *= nums[i+1]
    answer[i] = answer[i] * rightProduct
  }
  return answer
}
```
