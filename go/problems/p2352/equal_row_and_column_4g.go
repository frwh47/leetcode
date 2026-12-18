package p2352

type Solution4g struct{}

// 时间复杂度 O(N*N*N)
// 空间复杂度 O(1)
func (s *Solution4g) equalPairs(grid [][]int) int {
	n := len(grid)
	if n < 1 || n != len(grid[0]) {
		return 0
	}

	rowSum := make([]int, n)
	colSum := make([]int, n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			rowSum[r] += grid[r][c]
			colSum[c] += grid[r][c]
		}
	}

	colSumFreq := map[int][]int{}
	for c := 0; c < n; c++ {
		colSumFreq[colSum[c]] = append(colSumFreq[colSum[c]], c)
	}

	count := 0
	for r := 0; r < n; r++ {
		for _, c := range colSumFreq[rowSum[r]] {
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
