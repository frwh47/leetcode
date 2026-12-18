# LeetCode 605 种花问题
## 题目
假设有一个很长的花坛，一部分地块种植了花，另一部分却没有。可是，花不能种植在相邻的地块上，它们会争夺水源，两者都会死去。

给你一个整数数组 flowerbed 表示花坛，由若干 0 和 1 组成，其中 0 表示没种植花，1 表示种植了花。另有一个数 n ，能否在不打破种植规则的情况下种入 n 朵花？能则返回 true ，不能则返回 false 。

## 示例
### 示例 1
输入：flowerbed = [1,0,0,0,1], n = 1
输出：true
### 示例 2
输入：flowerbed = [1,0,0,0,1], n = 2
输出：false

## 解题思路
根据题意，按左边界，右边界，中间三种情况分别判断此处能否种花，能中就中。到达右边界或者把n朵花都种完，就知道能不能种入n朵花了

## 解法1
```go
// 按左边界，右边界，中间三种情况分别判断，直接修改输入参数数组
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func canPlaceFlowers(flowerbed []int, n int) bool {
  size := len(flowerbed)
  for i := 0; i < size && n > 0; i++ {
    if flowerbed[i] == 1 {
      continue
    }

    if i == 0 {
      // 左边界
      // 到达右边界了 或者 右边有空地
      if i+1 == size || flowerbed[i+1] == 0 {
        flowerbed[i] = 1
        n--
      }
    } else if i+1 == size {
      // 右边界
      // 左边有空地
      if flowerbed[i-1] == 0 {
        flowerbed[i] = 1
        n--
      }
    } else {
      // 中间
      // 左边和右边都有空地
      if flowerbed[i-1] == 0 && flowerbed[i+1] == 0 {
        flowerbed[i] = 1
        n--
      }
    }
  }
  return n <= 0
}
```
## 解法2
解法1修改了入参flowerbed，可能会有副作用。判断此处能否种花只需看左边，此地，右边三处即可，增加一个变量记录左边情况，及时更新，不修改入参也可以判断
```go
// 按左边界，右边界，中间三种情况分别判断，及时记录左边的情况，不修改入参flowerbed
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func canPlaceFlowers(flowerbed []int, n int) bool {
  size := len(flowerbed)
  left := 0
  for i := 0; i < size && n > 0; i++ {
    if flowerbed[i] == 1 {
      left = 1
      continue
    }
    if i == 0 {
      // 左边界
      // 到达右边界了 或者 右边是空地
      if i+1 == size || flowerbed[i+1] == 0 {
        // 种花，left置为1，下次遇到就知道左边有花
        n--
        left = 1
      } else {
        left = 0
      }
    } else if i+1 == size {
      // 右边界
      // 左边是空地
      if left == 0 {
        n--
        left = 1
      } else {
        left = 0
      }
    } else {
      // 中间
      // 左边和右边都是空地
      if left == 0 && flowerbed[i+1] == 0 {
        n--
        left = 1
      } else {
        left = 0
      }
    }
  }
  return n <= 0
}

```
## 解法3
按左边界、右边界、中间 三种情况分别判断，逻辑比较复杂。如果给flowerbed左右各加一块空地，那么整个flowerbed都可以按照中间情况来判断能否种花。用空间换时间，简化判断

```go
// 首尾各加一个空地0作为哨兵，其余之处都按中间情况处理，简化判断
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func canPlaceFlowers(flowerbed []int, n int) bool {
  size := len(flowerbed)
  bed := make([]int, size+2)
  copy(bed[1:size+1], flowerbed)

  for i := 1; i <= size && n > 0; i++ {
    if bed[i-1] == 0 && bed[i] == 0 && bed[i+1] == 0 {
      bed[i] = 1
      n--
    }
  }
  return n <= 0
}
```
