# LeetCode 1207 独一无二的出现次数
## 题目
给你一个整数数组 arr，如果每个数的出现次数都是独一无二的，就返回 true；否则返回 false。

## 示例
### 示例 1
输入：arr = [1,2,2,1,1,3]
输出：true
解释：在该数组中，1 出现了 3 次，2 出现了 2 次，3 只出现了 1 次。没有两个数的出现次数相同。
### 示例 2
输入：arr = [1,2]
输出：false
### 示例 3
输入：arr = [-3,0,1,-3,1,1,1,-3,10,0]
输出：true

## 解题思路
先计算出每个数字出现的次数，保存在numberFrequency map里
把出现的次数存到set里，
如果map的长度和set的长度相等，说明每个数字出现的次数都是唯一的

## 解法1
```go
package problems

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) uniqueOccurrences(arr []int) bool {
  numberFrequency := map[int]int{}
  for _, n := range arr {
    numberFrequency[n]++
  }

  occurrencies := map[int]struct{}{}
  for _, v := range numberFrequency {
    occurrencies[v] = struct{}{}
  }

  return len(numberFrequency) == len(occurrencies)
}

```
