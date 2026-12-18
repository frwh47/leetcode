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
