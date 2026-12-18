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
