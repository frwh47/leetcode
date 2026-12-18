# LeetCode 2352 相等行列对
## 题目
给你一个下标从 0 开始、大小为 n x n 的整数矩阵 grid ，返回满足 Ri 行和 Cj 列相等的行列对 (Ri, Cj) 的数目。

如果行和列以相同的顺序包含相同的元素（即相等的数组），则认为二者是相等的。
## 示例
### 示例 1
输入：grid = [[3,2,1],[1,7,6],[2,7,7]]
输出：1
解释：存在一对相等行列对：
- (第 2 行，第 1 列)：[2,7,7]
### 示例 2
输入：grid = [[3,1,2,2],[1,4,4,5],[2,4,2,2],[2,4,2,2]]
输出：3
解释：存在三对相等行列对：
- (第 0 行，第 0 列)：[3,1,2,2]
- (第 2 行, 第 2 列)：[2,4,2,2]
- (第 3 行, 第 2 列)：[2,4,2,2]
## 解题思路
本题有多种解法，具体思路请看每种解法注释说明
解法1 解法2 解法3 性能越来越好，解法3存在极低的hash碰撞导致错误的风险
## 解法1
```go
package p2352

type Solution4 struct{}

// 依据题意，用每一行与每一列去比较
// 时间复杂度 O(N*N*N)
// 空间复杂度 O(1)
func (s *Solution4) equalPairs(grid [][]int) int {
  n := len(grid)
  if n < 1 || n != len(grid[0]) {
    return 0
  }

  count := 0
  for r := 0; r < n; r++ {
    for c := 0; c < n; c++ {
      equal := 1
      for k := 0; k < n; k++ {
        if grid[r][k] != grid[k][c] {
          equal = 0
          break
        }
      }
      count += equal
    }
  }
  return count
}

```
## 解法2
```go
package p2352

import (
  "strconv"
  "strings"
)

type Solution1 struct{}

// 把每一行拼成string，用rowCount map存储次数
// 把每一列拼成string，用colCount map存储次数
// 比较两个map，算出相同的行列数
// 时间复杂度 O(N*N)
// 空间复杂度 O(N*N)
func (s *Solution1) equalPairs(grid [][]int) int {
  n := len(grid)
  if n < 1 || len(grid[0]) != n {
    return 0
  }

  // 把每一行转为string
  rowCount := make(map[string]int, n)
  for r := 0; r < n; r++ {
    row := toKey(grid[r])
    rowCount[row]++
  }

  // 把每一列转为string
  colCount := make(map[string]int, n)
  cols := make([]int, n)
  for c := 0; c < n; c++ {
    for r := 0; r < n; r++ {
      cols[r] = grid[r][c]
    }
    col := toKey(cols)
    colCount[col]++
  }

  count := 0
  for k, v := range rowCount {
    count += colCount[k] * v
  }
  return count
}

// 把数组拼成字符串，元素之间用分隔符分隔
func toKey(arr []int) string {
  const sep = '|'
  var sb strings.Builder
  sb.Grow(len(arr) * 4)
  for _, v := range arr {
    sb.WriteString(strconv.Itoa(v))
    sb.WriteByte(sep)
  }
  return sb.String()
}

```
## 解法3
```go
package p2352

type Solution2 struct{}

// 用每一行每一列分别计算出一个hash值，存入map，再比较两个map
// 有极低的概率会发生hash碰撞，即两个不相等的行列计算出的hash值相等
// 时间复杂度 O(N*N)
// 空间复杂度 O(N)
func (s *Solution2) equalPairs(grid [][]int) int {
  n := len(grid)
  if n < 1 || len(grid[0]) != n {
    return 0
  }

  const prime int = 137
  rowCount := make(map[int]int, n)
  colCount := make(map[int]int, n)

  for r := 0; r < n; r++ {
    rowHash, colHash := 0, 0
    for c := 0; c < n; c++ {
      // 用一个质数与乘法计算hash
      rowHash = rowHash*prime + grid[r][c]
      colHash = colHash*prime + grid[c][r]
    }
    rowCount[rowHash]++
    colCount[colHash]++
  }

  count := 0
  for k, v := range rowCount {
    count += v * colCount[k]
  }
  return count
}

```
