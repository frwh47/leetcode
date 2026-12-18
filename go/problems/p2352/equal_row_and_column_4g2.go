package p2352

type Solution4g2 struct{}

// 时间复杂度O(N*N*N)
// 空间复杂度 O(1)
func (s *Solution4g2) equalPairs(grid [][]int) int {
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

	count := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if rowSum[r] != colSum[c] {
				continue
			}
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
