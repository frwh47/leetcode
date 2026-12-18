# LeetCode 11 盛最多水的容器
## 题目
给定一个长度为 n 的整数数组 height 。有 n 条垂线，第 i 条线的两个端点是 (i, 0) 和 (i, height[i]) 。

找出其中的两条线，使得它们与 x 轴共同构成的容器可以容纳最多的水。

返回容器可以储存的最大水量。

## 示例
输入：[1,8,6,2,5,4,8,3,7]
输出：49
解释：height[1]=8和height[8]=7 形成的容器存水最多，(8-1)*7=49

## 解题思路
根据题意，两个高度之间可以容纳的水等于它们对应的面积。面积=高x宽=min(左边高度，右边高度)x(右边下标-左边下标)。
双重循环可以算出所有两两组合的面积，从而找到最大值，但是O(N*N)时间复杂度不够好

两个高度变量不容易求面积最大值，那么每次只动一个，向可能使面积更大的方向动，不断更新最大面积
初始选定左右两边，这时宽度最大，要使面积更大，无论怎么动都是宽度变小，那么只能是让高度变大，动高度小的更加有可能使面积更大
## 解法1
```go
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func maxArea(height []int) int {
  maximum := 0

  for left, right := 0, len(height)-1; left < right; {
    area := (right - left) * min(height[left], height[right])
    maximum = max(maximum, area)

    if height[left] > height[right] {
      right--
    } else {
      left++
    }
  }
  return maximum
}
```
