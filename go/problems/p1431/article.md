## LeetCode 1431 拥有最多糖果的孩子
## 题目

有 n 个有糖果的孩子。给你一个数组 candies，其中 candies[i] 代表第 i 个孩子拥有的糖果数目；再给一个整数 extraCandies 表示你所有的额外糖果的数量。

返回一个长度为 n 的布尔数组 result，如果把所有的 extraCandies 给第 i 个孩子之后，他会拥有所有孩子中 最多 的糖果，那么 result[i] 为 true，否则为 false。

注意，允许有多个孩子同时拥有 最多 的糖果数目。

## 解题思路

根据题意，给第i个孩子 extraCandies个糖果后，如果他的糖果最多那么result[i] 为true，否则为false 。
先求出candies里谁的糖果最多，即最大值
再依次判断每个孩子增加extraCandies个糖果后是否大于等于最大值，如果是记为true，不是记为false

## 解法1
``` golang

func kidsWithCandies(candies []int, extraCandies int) []bool {
  size := len(candies)
  if size == 0 {
    return []bool{}
  }
  maxNum := candies[0]
  for _, candy := range candies {
    maxNum = max(maxNum, candy)
  }
  answer := make([]bool, size)
  threshold := maxNum - extraCandies
  for i, candy := range candies {
    answer[i] = candy >= threshold
  }
  return answer
}
```
## 复杂度分析
```
candies长度为N
时间复杂度 O(N)
空间复杂度 O(N)
```

